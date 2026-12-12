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

import "strings"

// commandPolicy 在占用目标主键前排除外键，避免误匹配阻塞后续真实主键。
func commandPolicy(policy MatchPolicy, primaryID string) MatchPolicy {
	find := policy.FindField
	if find == nil {
		return policy
	}
	policy.FindField = func(source Field, target StructInfo) *Field {
		own := source.Name == "ID" || strings.EqualFold(source.Name, primaryID)
		if own {
			if field, ok := target.FieldMap["ID"]; ok {
				return &field
			}
		}
		field := find(source, target)
		if field != nil && field.Name == "ID" && !own {
			return nil
		}
		return field
	}
	return policy
}

// MatchFields 按覆盖、同名、回退策略依次匹配且目标字段至多赋值一次
func MatchFields(src, dst StructInfo, overrides map[string]string, policy MatchPolicy) []Mapping {
	if policy.FindField == nil || policy.Compatible == nil || policy.Convert == nil {
		return nil
	}
	var mappings []Mapping
	seen := make(map[string]bool)
	for _, srcField := range src.Fields {
		var dstField *Field
		if mappedName, ok := overrides[srcField.Name]; ok {
			if mapped, exists := dst.FieldMap[mappedName]; exists {
				dstField = &mapped
			}
		}
		if dstField == nil {
			if exact, exists := dst.FieldMap[srcField.Name]; exists {
				dstField = &exact
			} else {
				dstField = policy.FindField(srcField, dst)
			}
		}
		if dstField == nil || seen[dstField.Name] || !policy.Compatible(srcField.Type, dstField.Type) {
			continue
		}
		seen[dstField.Name] = true
		mappings = append(mappings, Mapping{
			SrcField: srcField.Name, DstField: dstField.Name,
			Conversion: policy.Convert(srcField, *dstField, "src"),
		})
	}
	return mappings
}

// AppendMissingMappings 追加服务专属映射时保留已有目标赋值
func AppendMissingMappings(mappings, additions []Mapping) []Mapping {
	exists := make(map[string]bool, len(mappings))
	for _, mapping := range mappings {
		exists[mapping.DstField] = true
	}
	for _, addition := range additions {
		if !exists[addition.DstField] {
			mappings = append(mappings, addition)
		}
	}
	return mappings
}
