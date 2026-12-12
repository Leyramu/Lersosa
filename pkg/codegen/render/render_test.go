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
	"go/parser"
	"go/token"
	"io/fs"
	"strings"
	"testing"
	"text/template"
)

// TestAllTemplatesParse 校验模板集可被解析
func TestAllTemplatesParse(t *testing.T) {
	if _, err := template.New("codegen").Funcs(templateFuncMap()).ParseFS(templateFS, templatesPattern); err != nil {
		t.Fatalf("解析模板集失败: %v", err)
	}
}

// TestTemplatesRenderValidGo 逐个渲染模板并校验 Go 产物语法
func TestTemplatesRenderValidGo(t *testing.T) {
	set, err := template.New("codegen").Funcs(templateFuncMap()).ParseFS(templateFS, templatesPattern)
	if err != nil {
		t.Fatalf("解析模板集失败: %v", err)
	}
	entries, err := fs.ReadDir(templateFS, "templates")
	if err != nil {
		t.Fatalf("读取模板目录失败: %v", err)
	}
	data := sampleRenderData()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".tmpl") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			var builder strings.Builder
			if execErr := set.ExecuteTemplate(&builder, name, data); execErr != nil {
				t.Fatalf("渲染模板 %s 失败: %v", name, execErr)
			}
			output := builder.String()
			if strings.TrimSpace(output) == "" {
				t.Fatalf("模板 %s 渲染结果为空", name)
			}
			if name == "menu_sql.tmpl" || name == "proto.tmpl" || strings.HasPrefix(name, "proto_") {
				return
			}
			fset := token.NewFileSet()
			if _, parseErr := parser.ParseFile(fset, strings.TrimSuffix(name, ".tmpl")+".go", output, parser.ParseComments); parseErr != nil {
				t.Fatalf("模板 %s 产物非法 Go: %v\n----\n%s", name, parseErr, output)
			}
		})
	}
}

// sampleRenderData 构造覆盖典型列形态的渲染上下文
func sampleRenderData() *RenderData {
	cfg := TableConfig{
		EntityName:    "Notice",
		EntityVar:     "notice",
		DomainName:    "notice",
		ResourceName:  "notice",
		ServiceName:   "system",
		GoPackage:     "github.com/leyramu/lersosa/app/system/service",
		APIPackage:    "github.com/leyramu/lersosa/api/system/service",
		ProtoPackage:  "system.service.notice.v1",
		TableName:     "t_notice",
		DisplayName:   "公告",
		Author:        "gen",
		TemplateType:  TemplateCrud,
		Architecture:  ArchitectureDDDCQRS,
		OutputMode:    OutputModeZip,
		GenEntSchema:  true,
		GenDomain:     true,
		GenRepository: true,
		GenUsecase:    true,
		GenCommand:    true,
		GenQuery:      true,
		GenHandler:    true,
		GenGrpc:       true,
		GenHTTP:       false,
	}
	columns := []ColumnConfig{
		{
			ColumnName: "id", ColumnComment: "主键", GoFieldName: "ID", GoFieldType: "int64",
			JSONName: "id", ProtoName: "id", ProtoType: "int64", ProtoNumber: 1, IsPk: true,
			IsList: true, IsDetail: true,
		},
		{
			ColumnName: "title", ColumnComment: "标题", GoFieldName: "Title", GoFieldType: "string",
			JSONName: "title", ProtoName: "title", ProtoType: "string", ProtoNumber: 2,
			IsRequired: true, IsCreate: true, IsUpdate: true, IsList: true, IsDetail: true,
			IsQuery: true, QueryType: "like", FormType: "input",
		},
		{
			ColumnName: "status", ColumnComment: "状态", GoFieldName: "Status", GoFieldType: "string",
			JSONName: "status", ProtoName: "status", ProtoType: "string", ProtoNumber: 3,
			IsCreate: true, IsUpdate: true, IsList: true, IsDetail: true,
			IsQuery: true, QueryType: "eq", FormType: "select", DictType: "notice_status",
		},
		{
			ColumnName: "views", ColumnComment: "浏览量", GoFieldName: "Views", GoFieldType: "int64",
			JSONName: "views", ProtoName: "views", ProtoType: "int64", ProtoNumber: 4,
			IsCreate: true, IsUpdate: true, IsList: true, IsDetail: true,
		},
		{
			ColumnName: "publish_time", ColumnComment: "发布时间", GoFieldName: "PublishTime", GoFieldType: "time.Time",
			JSONName: "publish_time", ProtoName: "publish_time", ProtoType: "google.protobuf.Timestamp", ProtoNumber: 5,
			IsCreate: true, IsUpdate: true, IsList: true, IsDetail: true,
		},
		{
			ColumnName: "create_time", ColumnComment: "创建时间", GoFieldName: "CreateTime", GoFieldType: "time.Time",
			JSONName: "create_time", ProtoName: "create_time", ProtoType: "google.protobuf.Timestamp", ProtoNumber: 6,
			IsList: true, IsDetail: true,
		},
		{
			ColumnName: "update_time", ColumnComment: "更新时间", GoFieldName: "UpdateTime", GoFieldType: "time.Time",
			JSONName: "update_time", ProtoName: "update_time", ProtoType: "google.protobuf.Timestamp", ProtoNumber: 7,
			IsDetail: true,
		},
	}
	return new(RenderData).Compose(cfg, columns, []int64{1001, 1002, 1003, 1004, 1005, 1006})
}
