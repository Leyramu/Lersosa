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

// EntEdgeRules 开关 Ent 边派生的额外字段规则
type EntEdgeRules struct {
	StringKeys  bool
	SingleNames bool
}

// ApplyEntEdgeMappings 追加 Ent 边派生转换并返回其调用的 helper
func ApplyEntEdgeMappings(entEntityFile string, entStruct, doStruct StructInfo, convertors []ConvertorFunc, rules EntEdgeRules) string {
	edgesStruct := MustFindStruct(entEntityFile, entStruct.Name+"Edges")
	if edgesStruct.Name == "" {
		return ""
	}

	edgeByEntityName := make(map[string]Field)
	singleEdgeByEntityName := make(map[string]Field)
	for _, edgeField := range edgesStruct.Fields {
		rawType := strings.TrimSpace(edgeField.Type)
		normalizedType := NormalizeType(edgeField.Type)
		if after, ok := strings.CutPrefix(normalizedType, "[]*"); ok {
			edgeByEntityName[after] = edgeField
			edgeByEntityName[Singularize(edgeField.Name)] = edgeField
			continue
		}
		if after, ok := strings.CutPrefix(rawType, "*"); ok {
			singleEdgeByEntityName[after] = edgeField
			singleEdgeByEntityName[Singularize(edgeField.Name)] = edgeField
		}
	}

	var additions []Mapping
	var helperCode strings.Builder
	seenHelpers := make(map[string]bool)
	targetFuncName := "To" + entStruct.Name + "DoFromEnt"
	mappedDst := make(map[string]bool)
	for i := range convertors {
		if convertors[i].FuncName == targetFuncName {
			for _, m := range convertors[i].Mappings {
				mappedDst[m.DstField] = true
			}
			break
		}
	}
	for _, doField := range doStruct.Fields {
		if mappedDst[doField.Name] {
			continue
		}
		if rules.StringKeys && NormalizeType(doField.Type) == "[]string" {
			edgeEntityName := Singularize(doField.Name)
			edgeField, ok := edgeByEntityName[edgeEntityName]
			if !ok {
				continue
			}
			itemField := edgeEntityName + "Key"
			helperName := LowerFirst(entStruct.Name) + edgeEntityName + "Keys"
			additions = append(additions, Mapping{
				DstField:   doField.Name,
				Conversion: helperName + "(src)",
			})
			if seenHelpers[helperName] {
				continue
			}
			seenHelpers[helperName] = true
			_, _ = fmt.Fprintf(&helperCode, `
func %s(src *ent.%s) []string {
	if src == nil || src.Edges.%s == nil {
		return nil
	}
	values := make([]string, 0, len(src.Edges.%s))
	for _, item := range src.Edges.%s {
		if item != nil && item.%s != "" {
			values = append(values, item.%s)
		}
	}
	return values
}
`, helperName, entStruct.Name, edgeField.Name, edgeField.Name, edgeField.Name, itemField, itemField)
			continue
		}
		if NormalizeType(doField.Type) != "[]int64" || !strings.HasSuffix(doField.Name, "IDs") {
			if !rules.SingleNames ||
				(NormalizeType(doField.Type) != "string" && NormalizeType(doField.Type) != "*string") ||
				!strings.HasSuffix(doField.Name, "Name") {
				continue
			}
			edgeEntityName := strings.TrimSuffix(doField.Name, "Name")
			edgeField, ok := singleEdgeByEntityName[edgeEntityName]
			if !ok {
				continue
			}
			helperName := LowerFirst(entStruct.Name) + edgeEntityName + "Name"
			conversion := helperName + "(src)"
			if !strings.HasPrefix(strings.TrimSpace(doField.Type), "*") {
				conversion = "ptrutil.From(" + conversion + ")"
			}
			additions = append(additions, Mapping{
				DstField:   doField.Name,
				Conversion: conversion,
			})
			if seenHelpers[helperName] {
				continue
			}
			seenHelpers[helperName] = true
			_, _ = fmt.Fprintf(&helperCode, `
func %s(src *ent.%s) *string {
	if src == nil || src.Edges.%s == nil {
		return nil
	}
	return &src.Edges.%s.%s
}
`, helperName, entStruct.Name, edgeField.Name, edgeField.Name, doField.Name)
			continue
		}
		edgeEntityName := strings.TrimSuffix(doField.Name, "IDs")
		edgeField, ok := edgeByEntityName[edgeEntityName]
		if !ok {
			continue
		}
		helperName := LowerFirst(entStruct.Name) + edgeEntityName + "IDs"
		additions = append(additions, Mapping{
			DstField:   doField.Name,
			Conversion: helperName + "(src)",
		})
		if seenHelpers[helperName] {
			continue
		}
		seenHelpers[helperName] = true
		_, _ = fmt.Fprintf(&helperCode, `
func %s(src *ent.%s) []int64 {
	if src == nil || src.Edges.%s == nil {
		return nil
	}
	ids := make([]int64, 0, len(src.Edges.%s))
	for _, item := range src.Edges.%s {
		if item != nil && item.ID != 0 {
			ids = append(ids, item.ID)
		}
	}
	return ids
}
`, helperName, entStruct.Name, edgeField.Name, edgeField.Name, edgeField.Name)
	}
	if len(additions) == 0 {
		return ""
	}

	for i := range convertors {
		if convertors[i].FuncName == targetFuncName {
			convertors[i].Mappings = AppendMissingMappings(convertors[i].Mappings, additions)
			break
		}
	}
	return helperCode.String()
}
