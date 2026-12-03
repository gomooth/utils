package idgen

import (
	"sync"
	"sync/atomic"
	"testing"
)

func mustNew(t *testing.T, workerID int64) *Snowflake {
	t.Helper()
	g, err := NewSnowflake(workerID)
	if err != nil {
		t.Fatalf("NewSnowflake(%d) failed: %v", workerID, err)
	}
	return g
}

func TestNewSnowflakeWorkerIDBounds(t *testing.T) {
	if _, err := NewSnowflake(-1); err == nil {
		t.Fatal("worker id -1 should be rejected")
	}
	if _, err := NewSnowflake(1024); err == nil {
		t.Fatal("worker id 1024 should be rejected")
	}
	if _, err := NewSnowflake(0); err != nil {
		t.Fatalf("worker id 0 should be accepted: %v", err)
	}
	if _, err := NewSnowflake(1023); err != nil {
		t.Fatalf("worker id 1023 should be accepted: %v", err)
	}
}

func TestNextUniqueness(t *testing.T) {
	g := mustNew(t, 7)

	const workers = 100
	const perWorker = 1000

	ids := make(chan int64, workers*perWorker)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				ids <- g.Next()
			}
		}()
	}
	wg.Wait()
	close(ids)

	seen := make(map[int64]struct{}, workers*perWorker)
	for id := range ids {
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id %d", id)
		}
		seen[id] = struct{}{}
	}
	if len(seen) != workers*perWorker {
		t.Fatalf("expected %d unique ids, got %d", workers*perWorker, len(seen))
	}
}

func TestNextMonotonic(t *testing.T) {
	g := mustNew(t, 3)

	prev := g.Next()
	for i := 0; i < 1000; i++ {
		next := g.Next()
		if next < prev {
			t.Fatalf("id went backwards: %d then %d", prev, next)
		}
		prev = next
	}
}

func TestNextClockBackwardsBorrows(t *testing.T) {
	g := mustNew(t, 1)

	var now int64 = epochMillis + 10_000
	g.now = func() int64 { return atomic.LoadInt64(&now) }

	first := g.Next()

	// 时钟倒退 100ms：借上次时间戳续发，ID 仍单调递增
	atomic.StoreInt64(&now, epochMillis+9_900)
	second := g.Next()
	if second <= first {
		t.Fatalf("borrowed id %d should exceed previous %d", second, first)
	}
	if second>>shiftBits != first>>shiftBits {
		t.Fatalf("borrowed id should stay in last millisecond: %d vs %d", second, first)
	}

	// 时钟恢复（追平后前进）：回到真实毫秒
	atomic.StoreInt64(&now, epochMillis+10_100)
	third := g.Next()
	if third <= second {
		t.Fatalf("recovered id %d should exceed borrowed %d", third, second)
	}
}

func TestNextSequenceRollover(t *testing.T) {
	g := mustNew(t, 1)

	const base = 5000 // 毫秒偏移（相对纪元）
	var calls int64
	g.now = func() int64 {
		if atomic.AddInt64(&calls, 1) <= 5000 {
			return epochMillis + base
		}
		return epochMillis + base + 1
	}

	seen := make(map[int64]struct{}, 4097)
	var lastID int64
	for i := 0; i < 4097; i++ {
		id := g.Next()
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id %d at call %d", id, i+1)
		}
		seen[id] = struct{}{}
		lastID = id
	}

	// 第 4097 次：序列耗尽自旋进位到下一毫秒、新毫秒序列归零
	if lastID>>shiftBits != base+1 {
		t.Fatalf("expected rolled-over millisecond %d, got %d", base+1, lastID>>shiftBits)
	}
	if lastID&seqMask != 0 {
		t.Fatalf("expected fresh sequence 0 in rolled-over millisecond, got %d", lastID&seqMask)
	}
}

func TestNextBeforeEpochClamps(t *testing.T) {
	g := mustNew(t, 1)

	pre := int64(946684800000) // 2000-01-01（早于 2026 纪元）
	var now int64 = pre
	g.now = func() int64 { return atomic.LoadInt64(&now) }

	id := g.Next()
	if id <= 0 {
		t.Fatalf("pre-epoch clock must not produce negative id, got %d", id)
	}
	if id>>shiftBits != 0 {
		t.Fatalf("clamped id should sit at epoch millisecond 0, got ms %d", id>>shiftBits)
	}

	// 钳制下连续生成不重复
	seen := map[int64]struct{}{id: {}}
	for i := 0; i < 100; i++ {
		next := g.Next()
		if _, dup := seen[next]; dup {
			t.Fatalf("duplicate id %d under clamped clock", next)
		}
		seen[next] = struct{}{}
	}

	// 时钟追过纪元：毫段回归真实
	atomic.StoreInt64(&now, epochMillis+7)
	after := g.Next()
	if after <= 0 {
		t.Fatalf("post-epoch id must be positive, got %d", after)
	}
}
