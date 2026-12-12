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
	"strings"
)

// UsesAny 判断生成映射是否引用指定 needle
func UsesAny(convertors []ConvertorFunc, needles ...string) bool {
	for _, convertor := range convertors {
		for _, needle := range needles {
			if strings.Contains(convertor.Body, needle) {
				return true
			}
		}
		for _, mapping := range convertor.Mappings {
			for _, needle := range needles {
				if strings.Contains(mapping.Conversion, needle) {
					return true
				}
			}
		}
	}
	return false
}

// UsesTimeHelpers 判断转换是否引用 formatTime/parseTime 族
func UsesTimeHelpers(convertors []ConvertorFunc) bool {
	return UsesAny(convertors, "formatTime", "parseTime")
}

// UsesJSONHelpers 判断转换是否引用 JSON map/string helper
func UsesJSONHelpers(convertors []ConvertorFunc) bool {
	return UsesAny(convertors, "jsonMapToString", "jsonString")
}

// BuildExtraCode 输出被转换引用的私有 helper 函数
func BuildExtraCode(convertors []ConvertorFunc) string {
	var out strings.Builder
	if UsesTimeHelpers(convertors) {
		out.WriteString(`
func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format("` + TimeLayout + `")
}

func formatTimeToPtr(value time.Time) *string {
	if value.IsZero() {
		return nil
	}
	result := formatTime(value)
	return &result
}

func formatTimePtr(value *time.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	result := formatTime(*value)
	return &result
}

func formatTimePtrValue(value *time.Time) string {
	if value == nil {
		return ""
	}
	return formatTime(*value)
}

func parseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	layouts := []string{
		"` + TimeLayout + `",
		time.RFC3339,
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

func parseTimeToPtr(value string) *time.Time {
	parsed := parseTime(value)
	if parsed.IsZero() {
		return nil
	}
	return &parsed
}

func parseTimePtr(value *string) *time.Time {
	if value == nil {
		return nil
	}
	return parseTimeToPtr(*value)
}

func parseTimePtrValue(value *string) time.Time {
	if value == nil {
		return time.Time{}
	}
	return parseTime(*value)
}
`)
	}
	if UsesJSONHelpers(convertors) {
		out.WriteString(`
func jsonMapToString(value map[string]any) *string {
	if len(value) == 0 {
		return nil
	}
	bytes, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	result := string(bytes)
	return &result
}

func jsonMapToStringValue(value map[string]any) string {
	result := jsonMapToString(value)
	if result == nil {
		return ""
	}
	return *result
}

func jsonStringToMap(value *string) map[string]any {
	if value == nil || *value == "" {
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(*value), &result); err != nil {
		return map[string]any{"raw": *value}
	}
	return result
}

func jsonStringValueToMap(value string) map[string]any {
	return jsonStringToMap(&value)
}
`)
	}
	if UsesAny(convertors, "enumPtrToString", "enumToStringPtr") {
		out.WriteString(`
func enumPtrToString[T ~string](value *T) *string {
	if value == nil {
		return nil
	}
	result := string(*value)
	return &result
}

func enumPtrToStringValue[T ~string](value *T) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func enumToStringPtr[T ~string](value T) *string {
	result := string(value)
	return &result
}
`)
	}
	return out.String()
}
