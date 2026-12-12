package strutil

import "strings"

// SplitCSV 将逗号分隔的字符串分割为切片，自动去除空白项和前后空格。
//
// 参数:
//   - value: 逗号分隔的字符串
//
// 返回:
//   - []string: 分割后的字符串切片，如果输入为空则返回 nil
//
// 示例:
//
//	// "a,b,c" -> ["a", "b", "c"]
//	items := strutil.SplitCSV("a,b,c")
//
//	// "a, b , c" -> ["a", "b", "c"] (自动去除空格)
//	items := strutil.SplitCSV("a, b , c")
//
//	// "a,,b" -> ["a", "b"] (自动过滤空项)
//	items := strutil.SplitCSV("a,,b")
//
//	// "" -> nil
//	items := strutil.SplitCSV("")
func SplitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}

// JoinCSV 将字符串切片拼接为逗号分隔的字符串。
//
// 参数:
//   - values: 字符串切片
//
// 返回:
//   - string: 逗号分隔的字符串，如果切片为空则返回空字符串
//
// 示例:
//
//	// ["a", "b", "c"] -> "a,b,c"
//	result := strutil.JoinCSV([]string{"a", "b", "c"})
//
//	// [] -> ""
//	result := strutil.JoinCSV([]string{})
func JoinCSV(values []string) string {
	return strings.Join(values, ",")
}
