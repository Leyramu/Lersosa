package boolutil

import "strings"

// FromString 将前端/协议层常见的布尔字符串转换为 bool。
func FromString(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}

// ToString 将 bool 转换为协议层沿用的字符串布尔值。
func ToString(value bool) string {
	if value {
		return "1"
	}
	return "0"
}
