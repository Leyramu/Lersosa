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

import (
	"strings"

	pkgStr "github.com/leyramu/lersosa/pkg/utils/strutil"
)

// ColumnView 列渲染视图
type ColumnView struct {
	ColumnName       string
	ColumnComment    string
	GoFieldName      string
	LowerGoFieldName string
	GoFieldType      string
	JSONName         string
	ProtoName        string
	ProtoType        string
	ProtoNumber      int32
	DbType           string
	IsPk             bool
	IsUnique         bool
	IsIncrement      bool
	IsRequired       bool
	IsNillable       bool
	IsBase           bool
	IsCreate         bool
	IsUpdate         bool
	IsList           bool
	IsDetail         bool
	IsQuery          bool
	IsSensitive      bool
	QueryType        string
	FormType         string
	DictType         string
	DefaultValue     string
	ZeroVal          string
	ConverterExp     string
}

// ComposeFrom 由列配置装配自身派生值
func (view *ColumnView) ComposeFrom(column ColumnConfig) *ColumnView {
	view.ColumnName = column.ColumnName
	view.ColumnComment = column.ColumnComment
	view.GoFieldName = column.GoFieldName
	view.LowerGoFieldName = pkgStr.ToLowerCamel(column.GoFieldName)
	view.GoFieldType = column.GoFieldType
	view.JSONName = column.JSONName
	view.ProtoName = column.ProtoName
	view.ProtoType = column.ProtoType
	view.ProtoNumber = column.ProtoNumber
	view.DbType = column.DbType
	view.IsPk = column.IsPk
	view.IsUnique = column.IsUnique
	view.IsIncrement = column.IsIncrement
	view.IsRequired = column.IsRequired
	view.IsNillable = column.IsNillable
	view.IsBase = pkgStr.ContainsFold(view.GoFieldName, BaseGoFields)
	view.IsCreate = column.IsCreate
	view.IsUpdate = column.IsUpdate
	view.IsList = column.IsList
	view.IsDetail = column.IsDetail
	view.IsQuery = column.IsQuery
	view.IsSensitive = column.IsSensitive
	view.QueryType = column.QueryType
	view.FormType = column.FormType
	view.DictType = column.DictType
	view.DefaultValue = column.DefaultValue
	view.ConverterExp = column.ConverterExp
	view.applyZeroValue()
	if view.IsPk && view.ColumnName == "id" {
		view.GoFieldName = "ID"
		view.LowerGoFieldName = "id"
	}
	return view
}

// applyZeroValue 依据 Go 字段类型计算零值字面量
func (view *ColumnView) applyZeroValue() {
	switch view.GoFieldType {
	case "bool":
		view.ZeroVal = "false"
	case "int32", "int64", "float32", "float64":
		view.ZeroVal = "0"
	case "string":
		view.ZeroVal = `""`
	case "time.Time":
		view.ZeroVal = "time.Time{}"
	case "[]byte", "map[string]any":
		view.ZeroVal = "nil"
	default:
		if strings.HasPrefix(view.GoFieldType, "*") {
			view.ZeroVal = "nil"
		} else {
			view.ZeroVal = "varZero"
		}
	}
}

// IsDictBound 是否需要绑定字典
func (view *ColumnView) IsDictBound() bool {
	if view.IsBase || view.DictType == "" {
		return false
	}
	return view.FormType == FormSelect || view.FormType == FormRadio || view.FormType == FormCheckbox
}

// IsRequiredString 是否为需要非空校验的字符串列
func (view *ColumnView) IsRequiredString() bool {
	return view.IsCreate && view.IsRequired && !view.IsPk && view.GoFieldType == "string"
}

// IsQueryString 是否为字符串查询列
func (view *ColumnView) IsQueryString() bool {
	return view.IsQuery && view.GoFieldType == "string"
}

// 表单组件类型词汇表
const (
	FormSelect   = "select"
	FormRadio    = "radio"
	FormCheckbox = "checkbox"
)

// BaseGoFields 属于基类公共字段、生成时应跳过的 Go 字段名
var BaseGoFields = []string{"CreateDept", "CreateBy", "CreateTime", "UpdateBy", "UpdateTime", "TenantId"}
