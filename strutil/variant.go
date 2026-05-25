package strutil

import (
	"strings"
	"unicode"
)

// Snake 转成蛇形字符串。 XxYy to xx_yy , HTMLElement to html_element
func Snake(s string) string {
	runes := []rune(s)
	var builder strings.Builder
	builder.Grow(len(runes) * 3)

	prevUpper := false
	prevLetter := false

	for i, r := range runes {
		currentUpper := unicode.IsUpper(r)
		currentLetter := unicode.IsLetter(r)

		if i > 0 && currentUpper {
			nextLower := i < len(runes)-1 && unicode.IsLower(runes[i+1])
			// 前一个是小写字母，或前一个是其他字符（非字母如 CJK/数字）且当前是大写字母开头
			// 但如果前一个字符已经是分隔符（如 _），则不重复插入
			prevRune := runes[i-1]
			if prevRune == '_' || prevRune == '-' || prevRune == '.' {
				// 分隔符后不重复插入下划线
			} else if prevLetter && !prevUpper {
				// 小写字母 → 大写字母：插入下划线
				builder.WriteByte('_')
			} else if prevUpper && nextLower {
				// 连续大写且下一个是小写：插入下划线 (HTMLElement → html_element)
				builder.WriteByte('_')
			} else if !prevLetter {
				// 非字母（数字、CJK等）→ 大写字母：插入下划线 (用户ID → 用户_id, 4B → 4_b)
				// 但主流库对数字后大写不插入下划线，这里保持与原有测试一致
				// UserID42 → user_id42，4B → 4b（数字后不插入）
				if unicode.IsNumber(prevRune) {
					// 数字后不插入
				} else {
					builder.WriteByte('_')
				}
			}
		}

		builder.WriteRune(unicode.ToLower(r))
		prevUpper = currentUpper
		prevLetter = currentLetter
	}

	return builder.String()
}

// Camel 转成驼峰字符串。 xx_yy to XxYy
// 每个单词首字母大写，其余字母小写
func Camel(s string) string {
	var builder strings.Builder
	builder.Grow(len(s))

	nextUpper := false
	firstChar := true

	for _, r := range s {
		if r == '_' || r == '-' {
			nextUpper = true
			continue
		}

		if nextUpper || firstChar {
			builder.WriteRune(unicode.ToUpper(r))
			nextUpper = false
			firstChar = false
		} else {
			builder.WriteRune(unicode.ToLower(r))
		}
	}

	return builder.String()
}
