package strutil

import (
	"strings"
	"unicode"
)

// ToPascalCase 将下划线/连字符命名转换为大驼峰。
//
// 参数:
//   - value: 原始命名串
//
// 返回:
//   - string: 大驼峰结果
//
// 示例:
//
//	strutil.ToPascalCase("sys_user")   // "SysUser"
//	strutil.ToPascalCase("dict_type")  // "DictType"
func ToPascalCase(value string) string {
	var builder strings.Builder
	upperNext := true
	for _, char := range value {
		switch {
		case char == '_' || char == '-' || char == ' ':
			upperNext = true
		case upperNext:
			builder.WriteRune(unicode.ToUpper(char))
			upperNext = false
		default:
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

// ToLowerCamel 将下划线/连字符命名转换为小驼峰。
//
// 参数:
//   - value: 原始命名串
//
// 返回:
//   - string: 小驼峰结果
//
// 示例:
//
//	strutil.ToLowerCamel("sys_user")  // "sysUser"
func ToLowerCamel(value string) string {
	pascal := ToPascalCase(value)
	if pascal == "" {
		return ""
	}
	runes := []rune(pascal)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

// ToSnake 将大驼峰命名转换为 snake_case（生成文件名用）。
//
// 参数:
//   - value: 大驼峰命名串
//
// 返回:
//   - string: snake_case 结果
//
// 示例:
//
//	strutil.ToSnake("LoginInfor")  // "login_infor"
func ToSnake(value string) string {
	var builder strings.Builder
	for index, char := range value {
		if char >= 'A' && char <= 'Z' {
			if index > 0 {
				builder.WriteByte('_')
			}
			builder.WriteRune(char - 'A' + 'a')
			continue
		}
		builder.WriteRune(char)
	}
	return builder.String()
}
