package strutil

import (
	"slices"
	"strings"
)

// ContainsFold 判断 value 是否命中 list（忽略大小写）。
//
// 参数:
//   - value: 待判断的值
//   - list: 候选名单
//
// 返回:
//   - bool: 命中返回 true
//
// 示例:
//
//	strutil.ContainsFold("Create_Time", []string{"create_time"})  // true
func ContainsFold(value string, list []string) bool {
	return slices.ContainsFunc(list, func(item string) bool {
		return strings.EqualFold(value, item)
	})
}

// HasAnySuffixFold 判断 value 是否以 suffixes 中任一后缀结尾（忽略大小写）。
//
// 参数:
//   - value: 待判断的值
//   - suffixes: 后缀名单
//
// 返回:
//   - bool: 命中返回 true
func HasAnySuffixFold(value string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(strings.ToLower(value), strings.ToLower(suffix)) {
			return true
		}
	}
	return false
}

// HasAnyPrefixFold 判断 value 是否以 prefixes 中任一前缀开头（忽略大小写）。
//
// 参数:
//   - value: 待判断的值
//   - prefixes: 前缀名单
//
// 返回:
//   - bool: 命中返回 true
func HasAnyPrefixFold(value string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(strings.ToLower(value), strings.ToLower(prefix)) {
			return true
		}
	}
	return false
}

// TrimAnyPrefixFold 去除 value 命中的首个前缀（忽略大小写，按名单顺序匹配）。
//
// 参数:
//   - value: 待处理的值
//   - prefixes: 前缀名单
//
// 返回:
//   - string: 去除前缀后的值，未命中则原样返回
func TrimAnyPrefixFold(value string, prefixes []string) string {
	for _, prefix := range prefixes {
		if prefix == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(value), strings.ToLower(prefix)) {
			return value[len(prefix):]
		}
	}
	return value
}
