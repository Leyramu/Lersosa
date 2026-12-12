/*
 * Copyright (c) 2026 Leyramu Group. All rights reserved.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 *
 * This project (Lersosa), including its source code, documentation, and any associated materials, is the intellectual property of Leyramu. No part of this software may be reproduced, distributed, or transmitted in any form or by any means, including photocopying, recording, or other electronic or mechanical methods, without the prior written permission of the copyright owner, Miraitowa_zcx, except in the case of brief quotations embodied in critical reviews and certain other noncommercial uses permitted by copyright law.
 *
 * For inquiries related to licensing or usage outside the scope of this notice, please contact the copyright holder at 2038322151@qq.com.
 *
 * The author disclaims all warranties, express or implied, including but not limited to the warranties of merchantability and fitness for a particular purpose. Under no circumstances shall the author be liable for any special, incidental, indirect, or consequential damages arising from the use of this software.
 *
 * By using this project, users acknowledge and agree to abide by these terms and conditions.
 */

package convertor

import (
	"fmt"
	"strings"
)

// TimeLayout time.Time 字段共享字符串格式
const TimeLayout = "2006-01-02 15:04:05"

// NormalizeType 去除指针包装并归一化类型拼写
func NormalizeType(typeStr string) string {
	typeStr = strings.TrimSpace(typeStr)
	typeStr = strings.TrimPrefix(typeStr, "*")
	typeStr = strings.ReplaceAll(typeStr, "interface{}", "any")
	if strings.HasPrefix(typeStr, "&{") && strings.HasSuffix(typeStr, "}") {
		inner := typeStr[2 : len(typeStr)-1]
		parts := strings.Fields(inner)
		if len(parts) == 2 {
			return parts[0] + "." + parts[1]
		}
	}
	return typeStr
}

// IsTimeType 判断归一化后的 time.Time
func IsTimeType(typeStr string) bool { return typeStr == "time.Time" }

// IsJSONMapType 判断归一化后的 map[string]any
func IsJSONMapType(typeStr string) bool { return typeStr == "map[string]any" }

// IsStringLikeType 判断归一化后的 string
func IsStringLikeType(typeStr string) bool { return typeStr == "string" }

// IsEnumLikeType 判断带包名的 string alias
func IsEnumLikeType(typeStr string) bool {
	return strings.Contains(typeStr, ".") && typeStr != "time.Time"
}

// FieldRules 开关共享匹配器的回退名称匹配规则
type FieldRules struct {
	BidirectionalID     bool
	BidirectionalPrefix bool
}

// PolicyOptions 服务对共享匹配策略的填空项
type PolicyOptions struct {
	FieldRules       FieldRules
	StringToTime     bool
	JSONMap          bool
	TimeHelpers      bool
	EnumStringMethod bool
}

// NewPolicy 由声明式填空组装 MatchPolicy
func NewPolicy(opts PolicyOptions) MatchPolicy {
	return MatchPolicy{
		FindField:  func(src Field, dst StructInfo) *Field { return FindField(src, dst, opts.FieldRules) },
		Compatible: func(srcType, dstType string) bool { return Compatible(srcType, dstType, opts) },
		Convert: func(srcField, dstField Field, srcVar string) string {
			return BuildConversion(srcField, dstField, srcVar, opts)
		},
	}
}

// FindField 按声明顺序应用共享回退名称匹配规则
func FindField(srcField Field, dst StructInfo, rules FieldRules) *Field {
	srcName := srcField.Name
	for i := range dst.Fields {
		df := &dst.Fields[i]
		dstName := df.Name

		if srcName == dstName || strings.EqualFold(srcName, dstName) {
			return df
		}

		if srcName == "ID" && (strings.HasSuffix(dstName, "ID") || strings.HasSuffix(dstName, "Code")) {
			return df
		}
		if rules.BidirectionalID && dstName == "ID" && (strings.HasSuffix(srcName, "ID") || strings.HasSuffix(srcName, "Code")) {
			return df
		}

		if hasBusinessSuffix(dstName, srcName) {
			return df
		}
		if rules.BidirectionalPrefix && hasBusinessSuffix(srcName, dstName) {
			return df
		}
	}
	return nil
}

// hasBusinessSuffix 判断 long 是否为大写业务前缀加 short
func hasBusinessSuffix(long, short string) bool {
	if !strings.HasSuffix(long, short) || len(long) == len(short) {
		return false
	}
	prefix := long[:len(long)-len(short)]
	return prefix[0] >= 'A' && prefix[0] <= 'Z'
}

// Compatible 判断两声明类型在 opts 下是否可转换
func Compatible(srcType, dstType string, opts PolicyOptions) bool {
	srcNorm := NormalizeType(srcType)
	dstNorm := NormalizeType(dstType)

	if srcNorm == dstNorm {
		return true
	}
	if IsTimeType(srcNorm) && IsStringLikeType(dstNorm) {
		return true
	}
	if opts.StringToTime && IsStringLikeType(srcNorm) && IsTimeType(dstNorm) {
		return true
	}
	if opts.JSONMap {
		if IsJSONMapType(srcNorm) && IsStringLikeType(dstNorm) {
			return true
		}
		if IsStringLikeType(srcNorm) && IsJSONMapType(dstNorm) {
			return true
		}
	}
	if IsEnumLikeType(srcNorm) && IsStringLikeType(dstNorm) {
		return true
	}
	return false
}

// BuildConversion 返回单个匹配字段的赋值表达式
func BuildConversion(srcField, dstField Field, srcVar string, opts PolicyOptions) string {
	srcType := NormalizeType(srcField.Type)
	dstType := NormalizeType(dstField.Type)
	srcIsPtr := strings.HasPrefix(strings.TrimSpace(srcField.Type), "*")
	dstIsPtr := strings.HasPrefix(strings.TrimSpace(dstField.Type), "*")

	if IsTimeType(srcType) && IsStringLikeType(dstType) {
		if opts.TimeHelpers {
			switch {
			case srcIsPtr && dstIsPtr:
				return fmt.Sprintf("formatTimePtr(%s.%s)", srcVar, srcField.Name)
			case srcIsPtr:
				return fmt.Sprintf("formatTimePtrValue(%s.%s)", srcVar, srcField.Name)
			case dstIsPtr:
				return fmt.Sprintf("formatTimeToPtr(%s.%s)", srcVar, srcField.Name)
			default:
				return fmt.Sprintf("formatTime(%s.%s)", srcVar, srcField.Name)
			}
		}
		if srcIsPtr {
			return fmt.Sprintf("ptrutil.From(%s.%s).Format(%q)", srcVar, srcField.Name, TimeLayout)
		}
		return fmt.Sprintf("%s.%s.Format(%q)", srcVar, srcField.Name, TimeLayout)
	}

	if opts.StringToTime && IsStringLikeType(srcType) && IsTimeType(dstType) {
		switch {
		case srcIsPtr && dstIsPtr:
			return fmt.Sprintf("parseTimePtr(%s.%s)", srcVar, srcField.Name)
		case srcIsPtr:
			return fmt.Sprintf("parseTimePtrValue(%s.%s)", srcVar, srcField.Name)
		case dstIsPtr:
			return fmt.Sprintf("parseTimeToPtr(%s.%s)", srcVar, srcField.Name)
		default:
			return fmt.Sprintf("parseTime(%s.%s)", srcVar, srcField.Name)
		}
	}

	if opts.JSONMap && IsJSONMapType(srcType) && IsStringLikeType(dstType) {
		if dstIsPtr {
			return fmt.Sprintf("jsonMapToString(%s.%s)", srcVar, srcField.Name)
		}
		return fmt.Sprintf("jsonMapToStringValue(%s.%s)", srcVar, srcField.Name)
	}

	if opts.JSONMap && IsStringLikeType(srcType) && IsJSONMapType(dstType) {
		if srcIsPtr {
			return fmt.Sprintf("jsonStringToMap(%s.%s)", srcVar, srcField.Name)
		}
		return fmt.Sprintf("jsonStringValueToMap(%s.%s)", srcVar, srcField.Name)
	}

	if srcType == "[]string" && dstType == "[]string" {
		return fmt.Sprintf("slices.Clone(%s.%s)", srcVar, srcField.Name)
	}
	if srcType == "[]int64" && dstType == "[]int64" {
		return fmt.Sprintf("slices.Clone(%s.%s)", srcVar, srcField.Name)
	}

	if IsEnumLikeType(srcType) && IsStringLikeType(dstType) {
		if opts.EnumStringMethod {
			return fmt.Sprintf("%s.%s.String()", srcVar, srcField.Name)
		}
		switch {
		case srcIsPtr && dstIsPtr:
			return fmt.Sprintf("enumPtrToString(%s.%s)", srcVar, srcField.Name)
		case srcIsPtr:
			return fmt.Sprintf("enumPtrToStringValue(%s.%s)", srcVar, srcField.Name)
		case dstIsPtr:
			return fmt.Sprintf("enumToStringPtr(%s.%s)", srcVar, srcField.Name)
		default:
			return fmt.Sprintf("string(%s.%s)", srcVar, srcField.Name)
		}
	}

	if srcIsPtr && !dstIsPtr && srcType == dstType {
		return fmt.Sprintf("ptrutil.From(%s.%s)", srcVar, srcField.Name)
	}
	if !srcIsPtr && dstIsPtr && srcType == dstType {
		if srcType == "bool" {
			return fmt.Sprintf("new(%s.%s)", srcVar, srcField.Name)
		}
		return fmt.Sprintf("ptrutil.To(%s.%s)", srcVar, srcField.Name)
	}

	return fmt.Sprintf("%s.%s", srcVar, srcField.Name)
}
