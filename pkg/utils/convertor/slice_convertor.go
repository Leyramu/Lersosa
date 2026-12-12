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

// MapSlice 将源切片中的每个元素通过转换函数映射为目标切片。
//
// 泛型参数:
//   - S: 源元素类型
//   - T: 目标元素类型
//
// 参数:
//   - source: 源切片，可以为 nil
//   - transform: 转换函数，接收源元素返回目标元素
//
// 返回:
//   - 转换后的目标切片，如果源为 nil 则返回 nil
//
// 示例:
//
//	// MessageDo → MessageE
//	messages := convertor.MapSlice(messageDos, func(do *MessageDo) *MessageE {
//	    return ToMessageE(do)
//	})
//
//	// Entity → View
//	views := convertor.MapSlice(entities, func(e *Entity) *View {
//	    return ToView(e)
//	})
func MapSlice[S, T any](source []S, transform func(S) T) []T {
	if source == nil {
		return nil
	}

	result := make([]T, 0, len(source))
	for _, item := range source {
		result = append(result, transform(item))
	}
	return result
}

// MapSliceWithFilter 将源切片中的每个元素通过转换函数映射为目标切片，并过滤掉 nil 值。
//
// 泛型参数:
//   - S: 源元素类型（指针类型）
//   - T: 目标元素类型（指针类型）
//
// 参数:
//   - source: 源切片，可以为 nil
//   - transform: 转换函数，接收源元素返回目标元素（可能为 nil）
//
// 返回:
//   - 转换后的目标切片（不含 nil 值），如果源为 nil 则返回 nil
//
// 示例:
//
//	// 转换并过滤无效数据
//	validViews := convertor.MapSliceWithFilter(entities, func(e *Entity) *View {
//	    if e.IsValid() {
//	        return ToView(e)
//	    }
//	    return nil
//	})
func MapSliceWithFilter[S, T any](source []*S, transform func(*S) *T) []*T {
	if source == nil {
		return nil
	}

	result := make([]*T, 0, len(source))
	for _, item := range source {
		if converted := transform(item); converted != nil {
			result = append(result, converted)
		}
	}
	return result
}

// MapSliceIndexed 将源切片中的每个元素及其索引通过转换函数映射为目标切片。
//
// 泛型参数:
//   - S: 源元素类型
//   - T: 目标元素类型
//
// 参数:
//   - source: 源切片，可以为 nil
//   - transform: 转换函数，接收源元素和索引，返回目标元素
//
// 返回:
//   - 转换后的目标切片，如果源为 nil 则返回 nil
//
// 示例:
//
//	// 带索引的转换
//	results := convertor.MapSliceIndexed(items, func(item *Item, index int) *Result {
//	    return ToResultWithIndex(item, index)
//	})
func MapSliceIndexed[S, T any](source []S, transform func(S, int) T) []T {
	if source == nil {
		return nil
	}

	result := make([]T, 0, len(source))
	for index, item := range source {
		result = append(result, transform(item, index))
	}
	return result
}

// FlatMapSlice 将源切片中的每个元素通过转换函数映射为零个或多个目标元素，并扁平化为一个切片。
//
// 泛型参数:
//   - S: 源元素类型
//   - T: 目标元素类型
//
// 参数:
//   - source: 源切片，可以为 nil
//   - transform: 转换函数，接收源元素返回目标元素切片
//
// 返回:
//   - 扁平化后的目标切片，如果源为 nil 则返回 nil
//
// 示例:
//
//	// 一对多转换
//	allMessages := convertor.FlatMapSlice(chats, func(chat *Chat) []*Message {
//	    return chat.Messages()
//	})
func FlatMapSlice[S, T any](source []S, transform func(S) []T) []T {
	if source == nil {
		return nil
	}

	var result []T
	for _, item := range source {
		result = append(result, transform(item)...)
	}
	return result
}

// FilterSlice 根据predicate函数过滤切片中的元素。
//
// 泛型参数:
//   - T: 元素类型
//
// 参数:
//   - source: 源切片，可以为 nil
//   - predicate: 判断函数，返回 true 表示保留该元素
//
// 返回:
//   - 过滤后的切片，如果源为 nil 则返回 nil
//
// 示例:
//
//	// 过滤活跃会话
//	activeSessions := convertor.FilterSlice(sessions, func(s *Session) bool {
//	    return s.Status == SessionStatusActive
//	})
func FilterSlice[T any](source []T, predicate func(T) bool) []T {
	if source == nil {
		return nil
	}

	result := make([]T, 0, len(source))
	for _, item := range source {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// TransformAndFilter 组合转换和过滤操作，先转换再过滤 nil 值。
//
// 这是 MapSliceWithFilter 的别名，提供更语义化的名称。
//
// 泛型参数:
//   - S: 源元素类型（指针类型）
//   - T: 目标元素类型（指针类型）
//
// 参数:
//   - source: 源切片，可以为 nil
//   - transform: 转换函数，接收源元素返回目标元素（可能为 nil）
//
// 返回:
//   - 转换并过滤后的目标切片
//
// 示例:
//
//	validResults := convertor.TransformAndFilter(rawData, func(raw *RawData) *Result {
//	    if raw.IsValid() {
//	        return ConvertToResult(raw)
//	    }
//	    return nil
//	})
func TransformAndFilter[S, T any](source []*S, transform func(*S) *T) []*T {
	return MapSliceWithFilter(source, transform)
}

// CompactInt64IDs 将指针Int64切片转换为值Int64切片，过滤空指针和空Int64。
//
// 参数:
//   - values: 指针Int64切片，可以为 nil
//
// 返回:
//   - 过滤后的值Int64切片
//
// 示例:
//
//	// Protobuf 请求 -> 数据库查询
//	userIDs := convertor.CompactInt64IDs(request.UserIds)
//	store.DeleteByUserIDs(ctx, userIDs)
func CompactInt64IDs(values []*int64) []int64 {
	if values == nil {
		return nil
	}

	ids := make([]int64, 0, len(values))
	for _, value := range values {
		if value == nil || *value == 0 {
			continue
		}
		ids = append(ids, *value)
	}
	return ids
}

// DedupInt64IDs 对值 Int64 切片去零并去重，保留首次出现顺序。
//
// 参数:
//   - values: 值 Int64 切片，可以为 nil
//
// 返回:
//   - 去零去重后的值 Int64 切片
//
// 示例:
//
//	// 关系 ID 写库前归一
//	roleIDs := convertor.DedupInt64IDs(cmd.RoleIDs)
func DedupInt64IDs(values []int64) []int64 {
	result := make([]int64, 0, len(values))
	seen := make(map[int64]struct{}, len(values))
	for _, value := range values {
		if value == 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

// Paginate 按页码与页大小对切片做内存分页 pageSize 非正数时返回原切片
func Paginate[T any](values []T, page, pageSize int32) []T {
	limit := int(pageSize)
	if limit <= 0 {
		return values
	}
	offset := (max(int(page), 1) - 1) * limit
	if offset >= len(values) {
		return nil
	}
	end := min(offset+limit, len(values))
	return values[offset:end]
}

// PageWindow 将页码与页大小换算为数据库 offset/limit 边界语义与 Paginate 一致 pageSize 非正数时 limit 为 0 表示不限页
func PageWindow(page, pageSize int32) (int, int) {
	limit := int(pageSize)
	if limit <= 0 {
		return 0, 0
	}
	return (max(int(page), 1) - 1) * limit, limit
}

// ExtractField 从切片中提取指定字段，并过滤空字符串。
//
// 泛型参数:
//   - T: 源元素类型（指针类型）
//
// 参数:
//   - source: 源切片，可以为 nil
//   - extractor: 字段提取函数，返回要提取的字符串字段
//
// 返回:
//   - 提取后的字符串切片（不含空字符串）
//
// 示例:
//
//	roleIDs := convertor.ExtractField(userRoles, func(r *UserRoleDo) string {
//	    return r.RoleID
//	})
//	postIDs := convertor.ExtractField(userPosts, func(p *UserPostDo) string {
//	    return p.PostID
//	})
func ExtractField[T any](source []*T, extractor func(*T) string) []string {
	if source == nil {
		return nil
	}

	result := make([]string, 0, len(source))
	for _, item := range source {
		if item == nil {
			continue
		}
		value := extractor(item)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

// ToPointerSlice 将值切片转换为指针切片，并过滤零值。
//
// 参数:
//   - values: 值字符串切片，可以为 nil
//
// 返回:
//   - 指针字符串切片（不含空字符串的指针）
//
// 示例:
//
//	// DTO -> Domain/Store 层转换
//	userIDs := convertor.ToPointerSlice(cmd.UserIDs)
//	store.DeleteByIDs(ctx, userIDs)
func ToPointerSlice[T comparable](values []T) []*T {
	if values == nil {
		return nil
	}

	var zero T
	result := make([]*T, 0, len(values))
	for _, value := range values {
		if value == zero {
			continue
		}
		result = append(result, new(value))
	}
	return result
}

// ParseEnum 将字符串解析为枚举值，支持自定义映射和默认值。
//
// 泛型参数:
//   - E: 枚举类型（通常是 int32 的别名）
//
// 参数:
//   - value: 待解析的字符串
//   - mapping: 字符串到枚举值的映射表
//   - defaultValue: 解析失败时的默认值
//
// 返回:
//   - 解析后的枚举值，如果映射表中不存在则返回默认值
//
// 示例:
//
//	// 解析 DeviceType 枚举
//	deviceType := convertor.ParseEnum(request.DeviceType, map[string]v1.DeviceType{
//	    "PC":      v1.DeviceType_PC,
//	    "APP":     v1.DeviceType_APP,
//	    "H5":      v1.DeviceType_H5,
//	    "MINIAPP": v1.DeviceType_MINIAPP,
//	    "OTHER":   v1.DeviceType_OTHER,
//	}, v1.DeviceType_PC)
//
//	// 解析 Status 枚举
//	status := convertor.ParseEnum(data.Status, map[string]v1.Status{
//	    "NORMAL":   v1.Status_NORMAL,
//	    "DISABLED": v1.Status_DISABLED,
//	}, v1.Status_NORMAL)
func ParseEnum[E comparable](value string, mapping map[string]E, defaultValue E) E {
	if enum, ok := mapping[value]; ok {
		return enum
	}
	return defaultValue
}

// EnumToString 将 Protobuf 枚举转换为小写字符串（用于数据库存储）。
//
// 泛型参数:
//   - E: 枚举类型，必须具有 String() 方法
//
// 参数:
//   - enum: Protobuf 枚举值
//
// 返回:
//   - 小写的枚举字符串表示（如 "normal"、"disabled"）
//
// 示例:
//
//	// 将 Protobuf 枚举转为数据库需要的小写格式
//	dbStatus := convertor.EnumToString(request.GetStatus())  // "NORMAL" -> "normal"
//	dbType := convertor.EnumToString(request.GetNoticeType()) // "NOTICE" -> "notice"
func EnumToString[E fmt.Stringer](enum E) string {
	return strings.ToLower(enum.String())
}
