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
	"errors"
	"strings"
	"time"

	pkgStr "github.com/leyramu/lersosa/pkg/utils/strutil"
)

// FuncNameDefault 功能名称缺省占位
const FuncNameDefault = "【请填写功能名称】"

// defaultGenerateDateLayout 生成日期格式
const defaultGenerateDateLayout = "2006-01-02"

// 渲染失败错误
var (
	ErrMissingPk              = errors.New("生成目标缺少主键列配置")
	ErrMissingTableSnapshot   = errors.New("渲染上下文缺少表配置快照")
	ErrEmptyRenderTarget      = errors.New("生成开关未勾选任何产物")
	ErrIncompleteRenderTarget = errors.New("渲染目标缺少模板名或产物路径")
	ErrEmptyOutputFiles       = errors.New("生成产物为空，无法输出")
)

// RenderData 渲染上下文，供模板消费
type RenderData struct {
	Snapshot           TableConfig
	Columns            []ColumnView
	ResponseColumns    []ColumnView
	BusinessColumns    []ColumnView
	CreateColumns      []ColumnView
	UpdateColumns      []ColumnView
	ListColumns        []ColumnView
	DetailColumns      []ColumnView
	QueryColumns       []ColumnView
	Pk                 ColumnView
	GetPk              ColumnView
	RemovePk           ColumnView
	EntityName         string
	EntityVar          string
	DomainName         string
	ResourceName       string
	ServiceName        string
	GoPackage          string
	APIPackage         string
	ProtoPackage       string
	TableName          string
	FunctionName       string
	BusinessName       string
	ModuleName         string
	PermissionPrefix   string
	Author             string
	DateTime           string
	HasTime            bool
	HasJSON            bool
	HasBytes           bool
	HasBool            bool
	HasFloat           bool
	HasInt32           bool
	HasInt64           bool
	HasNumeric         bool
	HasRequiredString  bool
	HasQueryString     bool
	Dicts              []string
	Tree               *TreeContext
	TreeContextEnabled bool
	MenuIDs            []int64
}

// Compose 由表配置与列配置装配渲染上下文
func (data *RenderData) Compose(
	snapshot TableConfig,
	columns []ColumnConfig,
	menuIDs []int64,
) *RenderData {
	data.Snapshot = snapshot
	data.EntityName = snapshot.EntityName
	data.EntityVar = snapshot.EntityVar
	data.DomainName = snapshot.DomainName
	data.ResourceName = snapshot.ResourceName
	data.ServiceName = snapshot.ServiceName
	data.GoPackage = snapshot.GoPackage
	data.APIPackage = snapshot.APIPackage
	data.ProtoPackage = snapshot.ProtoPackage
	data.TableName = snapshot.TableName
	data.Author = snapshot.Author
	data.DateTime = time.Now().Format(defaultGenerateDateLayout)
	data.MenuIDs = menuIDs
	data.ModuleName = snapshot.DomainName
	data.BusinessName = snapshot.DomainName
	data.PermissionPrefix = snapshot.PermissionPrefix()
	data.FunctionName = data.functionName(snapshot.DisplayName)
	data.TreeContextEnabled = snapshot.IsTree()

	for _, column := range columns {
		view := new(ColumnView).ComposeFrom(column)
		data.Columns = append(data.Columns, *view)
		if !view.IsBase {
			data.BusinessColumns = append(data.BusinessColumns, *view)
		}
		if view.IsCreate && !view.IsBase {
			data.CreateColumns = append(data.CreateColumns, *view)
		}
		if view.IsUpdate && !view.IsBase {
			data.UpdateColumns = append(data.UpdateColumns, *view)
		}
		if view.IsList {
			data.ListColumns = append(data.ListColumns, *view)
		}
		if view.IsDetail {
			data.DetailColumns = append(data.DetailColumns, *view)
		}
		if view.IsQuery {
			data.QueryColumns = append(data.QueryColumns, *view)
		}
		data.refreshImportFlags(view)
		if view.IsRequiredString() {
			data.HasRequiredString = true
		}
		if view.IsQueryString() {
			data.HasQueryString = true
		}
		if view.IsDictBound() {
			data.Dicts = append(data.Dicts, view.DictType)
		}
		if view.IsPk && data.Pk.ColumnName == "" {
			data.Pk = *view
		}
	}
	if data.Pk.ColumnName == "" && len(data.Columns) > 0 {
		data.Pk = data.Columns[0]
	}
	if data.TreeContextEnabled {
		data.Tree = new(TreeContext).ComposeFrom(snapshot, columns)
	}
	return data
}

// refreshImportFlags 累积生成文件的 import 需求标记
func (data *RenderData) refreshImportFlags(view *ColumnView) {
	switch view.GoFieldType {
	case "time.Time":
		data.HasTime = true
	case "map[string]any":
		data.HasJSON = true
	case "[]byte":
		data.HasBytes = true
	case "bool":
		data.HasBool = true
	case "float32", "float64":
		data.HasFloat = true
		data.HasNumeric = true
	case "int32":
		data.HasInt32 = true
		data.HasNumeric = true
	case "int64":
		data.HasInt64 = true
		data.HasNumeric = true
	}
}

// functionName 返回功能显示名，空则回落缺省占位
func (data *RenderData) functionName(displayName string) string {
	if name := strings.TrimSpace(displayName); name != "" {
		return name
	}
	return FuncNameDefault
}

// SnakEntity 返回实体名的 snake_case 形式
func (data *RenderData) SnakEntity() string { return pkgStr.ToSnake(data.EntityName) }

// HasPk 上下文是否已识别主键列
func (data *RenderData) HasPk() bool { return data.Pk.ColumnName != "" }

// OutputDir 落盘基目录
func (data *RenderData) OutputDir() string { return data.Snapshot.OutputPath }

// Validate 校验渲染上下文可被模板消费
func (data *RenderData) Validate() error {
	if data == nil || data.Snapshot.EntityName == "" {
		return ErrMissingTableSnapshot
	}
	if !data.HasPk() {
		return ErrMissingPk
	}
	return data.ValidateTargets(data.Targets())
}

// PublicColumns 返回当前目标明确用于公开响应的字段；兼容旧快照的全列输入。
func (data *RenderData) PublicColumns() []ColumnView {
	columns := data.ResponseColumns
	if columns == nil {
		columns = data.Columns
	}
	result := make([]ColumnView, 0, len(columns))
	for _, column := range columns {
		if !column.IsSensitive {
			result = append(result, column)
		}
	}
	return result
}

// HasPublicTime 判断独立公开CO是否需要时间类型。
func (data *RenderData) HasPublicTime() bool {
	for _, column := range data.PublicColumns() {
		if column.GoFieldType == "time.Time" {
			return true
		}
	}
	return false
}
