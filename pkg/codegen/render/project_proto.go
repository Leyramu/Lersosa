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

package render

import "slices"

// protoData 按本次生成的 Ent 字段声明顺序为每个消息独立连续编号。
func (p Project) protoData(data *RenderData) *RenderData {
	mappings := map[string]FieldMapping{}
	physicalNames := map[int64]string{}
	for _, column := range p.Table.Columns {
		physicalNames[column.ID] = column.ColumnName
	}
	for _, field := range p.Fields {
		mappings[physicalNames[field.ColumnID]] = field
	}
	positions := map[string]int{}
	for i, column := range data.Columns {
		positions[column.ColumnName] = i
	}
	resolve := func(columns []ColumnView, message string, contexts ...string) []ColumnView {
		result := make([]ColumnView, 0, len(columns))
		for _, column := range columns {
			if message == "Info" && column.IsSensitive {
				continue
			}
			field := mappings[column.ColumnName]
			explicit := false
			for _, usage := range field.Usages {
				declared, _ := usage.Options["message"].(string)
				if usage.IsEnabled && (declared == message || declared == p.Domain.EntityName+message) {
					explicit = true
				}
			}
			matched := false
			for _, usage := range field.Usages {
				if !usage.IsEnabled {
					continue
				}
				declared, _ := usage.Options["message"].(string)
				if explicit && declared == "" {
					continue
				}
				if declared != "" {
					matched = matched || declared == message || declared == p.Domain.EntityName+message
				} else {
					matched = matched || usage.UsageContext == message ||
						usage.UsageContext == p.Domain.EntityName+message || slices.Contains(contexts, usage.UsageContext)
				}
			}
			if message != "Info" || matched {
				result = append(result, column)
			}
		}
		slices.SortStableFunc(result, func(a, b ColumnView) int {
			return positions[a.ColumnName] - positions[b.ColumnName]
		})
		for i := range result {
			result[i].ProtoNumber = int32(i + 1)
		}
		return result
	}
	copyData := *data
	copyData.Columns = resolve(data.Columns, "Info", "response", "detail_response", "list_response", "detail", "list", "page_co", "detail_co")
	copyData.CreateColumns = resolve(protoInputColumns(data.CreateColumns), "SaveRequest", "create_request", "create", "create_cmd")
	copyData.UpdateColumns = resolve(append([]ColumnView{data.Pk}, protoInputColumns(data.UpdateColumns)...), "ModifyRequest", "update_request", "update", "update_cmd")
	copyData.QueryColumns = resolve(data.QueryColumns, "ListRequest", "query_request", "query", "page_query")
	copyData.GetPk = data.Pk
	copyData.GetPk.ProtoNumber = 1
	copyData.RemovePk = data.Pk
	copyData.RemovePk.ProtoNumber = 1
	return &copyData
}

func protoInputColumns(columns []ColumnView) []ColumnView {
	result := make([]ColumnView, 0, len(columns))
	for _, column := range columns {
		if !column.IsPk && column.GoFieldType != "time.Time" {
			result = append(result, column)
		}
	}
	return result
}
