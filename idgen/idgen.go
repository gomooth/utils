// Package idgen 提供 64 位雪花算法 ID 生成器。
// 布局：符号位 0｜41bit 毫秒（纪元 2026-01-01T00:00:00Z）｜10bit 机器｜12bit 序列。
//
// 用法：
//
//	g, err := idgen.NewSnowflake(workerID)  // workerID 0-1023，越界报错
//	id := g.Next()                           // 实例方法，并发安全
//
// 生成器无库级全局态：实例归消费者持有（模板经全局组件薄持进程单例）。
// 多实例部署必须各持不同 workerID 的生成器（同 ID 双实例序列独立必撞 ID）。
package idgen

import (
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	// epochMillis 纪元毫秒（2026-01-01T00:00:00Z）：41bit 可用到 2095 年。
	epochMillis = int64(1767225600000)

	workerBits = 10
	seqBits    = 12

	// shiftBits 机器段+序列段总宽（毫秒段左移位数）。
	shiftBits = workerBits + seqBits
	// seqMask 序列掩码（0-4095）。
	seqMask = int64(-1) ^ (int64(-1) << seqBits)
	// maxWorkerID 机器 ID 上限（0-1023）。
	maxWorkerID = int64(-1) ^ (int64(-1) << workerBits)
)

// Snowflake 雪花 ID 生成器（并发安全；进程内应持有唯一实例——同
// workerID 的两个实例序列独立必撞 ID）。
type Snowflake struct {
	mu         sync.Mutex
	workerID   int64
	lastMillis int64
	seq        int64
	// borrowing 处于时钟回拨借时状态（每个回拨事件只告警一次）。
	borrowing bool
	// preEpochWarned 时钟早于纪元的钳制已告警（事件一次性）。
	preEpochWarned bool

	// now 当前毫秒（注入点，测试用；缺省 time.Now）。
	now func() int64
}

// NewSnowflake 构造生成器；workerID 越界（<0 或 >1023）返回错误。
func NewSnowflake(workerID int64) (*Snowflake, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, fmt.Errorf("idgen: worker id %d out of range [0, %d]", workerID, maxWorkerID)
	}
	return &Snowflake{
		workerID: workerID,
		now:      func() int64 { return time.Now().UnixMilli() },
	}, nil
}

// Next 生成下一个 64 位 ID。
// 时钟回拨/早于纪元：借上次时间戳或钳到纪元续发（单调不阻塞，事件告警
// 一次）；同毫秒序列耗尽自旋等下一毫秒。
func (g *Snowflake) Next() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.now()
	if now < epochMillis {
		// 时钟早于纪元（CMOS 重置/NTP 未同步）：钳到纪元续发，防负 ID
		// 与跨重启序列漂移（告警一次性；时钟追过纪元即回归真实毫段）
		if !g.preEpochWarned {
			g.preEpochWarned = true
			slog.Warn("idgen: clock before epoch, clamping to epoch",
				"now", now, "epoch", epochMillis)
		}
		now = epochMillis
	}
	if now < g.lastMillis {
		if !g.borrowing {
			g.borrowing = true
			slog.Warn("idgen: clock moved backwards, borrowing last timestamp",
				"now", now, "last", g.lastMillis)
		}
		now = g.lastMillis
	} else {
		g.borrowing = false
	}

	if now == g.lastMillis {
		g.seq = (g.seq + 1) & seqMask
		if g.seq == 0 {
			// 本毫秒序列耗尽：自旋进位（借用态下时钟未追平时同样自旋）
			for now <= g.lastMillis {
				now = g.now()
			}
		}
	} else {
		g.seq = 0
	}
	g.lastMillis = now

	return ((now - epochMillis) << shiftBits) | (g.workerID << seqBits) | g.seq
}
