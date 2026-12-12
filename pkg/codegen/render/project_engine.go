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
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
	"text/template"

	pkgStr "github.com/leyramu/lersosa/pkg/utils/strutil"
)

var templateFeatures = map[string]string{
	"ent_schema.tmpl": "ent_schema", "entity.tmpl": "domain_entity", "gateway.tmpl": "repository_interface", "ability.tmpl": "domain_entity",
	"dataobject.tmpl": "repository_implementation", "store.tmpl": "repository_implementation", "mapper.tmpl": "repository_implementation", "convertor.tmpl": "repository_implementation", "gatewayimpl.tmpl": "repository_implementation",
	"api.tmpl": "usecase", "co.tmpl": "query", "usecase.tmpl": "usecase", "proto.tmpl": "proto", "rpc.tmpl": "handler",
	"proto_type.tmpl": "proto", "proto_save.tmpl": "proto", "proto_modify.tmpl": "proto", "proto_remove.tmpl": "proto", "proto_get.tmpl": "proto", "proto_page.tmpl": "proto",
	"cmd_save.tmpl": "command", "cmd_modify.tmpl": "command", "cmd_remove.tmpl": "command", "dto_save.tmpl": "command", "dto_modify.tmpl": "command", "dto_remove.tmpl": "command",
	"qry_get.tmpl": "query", "qry_list.tmpl": "query", "dto_get.tmpl": "query", "dto_list.tmpl": "query", "menu_sql.tmpl": "menu",
}

// BuiltinFeatures 返回可持久化的内置能力注册，ID 由应用层分配。
func BuiltinFeatures() []Feature {
	return []Feature{
		{FeatureCode: "ent_schema", IsEnabled: true},
		{FeatureCode: "domain_entity", IsEnabled: true},
		{FeatureCode: "repository_interface", IsEnabled: true, Dependencies: []string{"domain_entity"}},
		{FeatureCode: "repository_implementation", IsEnabled: true, Dependencies: []string{"repository_interface", "ent_schema", "proto"}},
		{FeatureCode: "usecase", IsEnabled: true, Dependencies: []string{"domain_entity", "command", "query", "proto"}},
		{FeatureCode: "command", IsEnabled: true, Dependencies: []string{"repository_interface", "proto"}},
		{FeatureCode: "query", IsEnabled: true, Dependencies: []string{"repository_interface", "proto"}},
		{FeatureCode: "handler", IsEnabled: true, Dependencies: []string{"usecase", "proto"}},
		{FeatureCode: "proto", IsEnabled: true},
		{FeatureCode: "menu", IsEnabled: true},
		{FeatureCode: "grpc", IsEnabled: true, Dependencies: []string{"handler"}},
		{FeatureCode: "http", IsEnabled: true, Dependencies: []string{"handler"}},
		{FeatureCode: "frontend_api", IsEnabled: true},
		{FeatureCode: "frontend_page", IsEnabled: true, Dependencies: []string{"frontend_api"}},
		{FeatureCode: "rust_model", IsEnabled: true},
		{FeatureCode: "rust_handler", IsEnabled: true, Dependencies: []string{"rust_model"}},
	}
}

// BuiltinTemplates 返回内嵌模板的真实 SHA256。路径规则属于该版本引擎，由领域命名推导。
func BuiltinTemplates() []TemplateSpec {
	names := make([]string, 0, len(templateFeatures))
	for name := range templateFeatures {
		names = append(names, name)
	}
	slices.Sort(names)
	result := make([]TemplateSpec, 0, len(names)+4)
	add := func(source, feature, language, framework string) {
		body, _ := templateFS.ReadFile(source)
		sum := sha256.Sum256(body)
		result = append(result, TemplateSpec{TemplateCode: strings.TrimSuffix(path.Base(source), ".tmpl"), TemplateName: path.Base(source), FeatureCode: feature, Language: language, Framework: framework, ModelVersion: "1.0.0", Engine: "go_template", SourcePath: source, Checksum: hex.EncodeToString(sum[:])})
	}
	for _, name := range names {
		add("templates/"+name, templateFeatures[name], "go", "kratos")
	}
	add("templates/typescript/react_api.tmpl", "frontend_api", "typescript", "react")
	add("templates/typescript/react_page.tmpl", "frontend_page", "typescript", "react")
	add("templates/rust/axum_model.tmpl", "rust_model", "rust", "axum")
	add("templates/rust/axum_handler.tmpl", "rust_handler", "rust", "axum")
	return result
}

// PreviewProject 按目标语言渲染一份配置，同一源表可为多个目标重复调用。
func (engine *Engine) PreviewProject(ctx context.Context, p Project) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if p.Target.Language == "go" {
		if p.Target.Framework == "" {
			p.Target.Framework = "kratos"
		}
		if p.Target.ORM == "" {
			p.Target.ORM = "ent"
		}
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if len(p.Features) == 0 {
		return nil, ErrEmptyRenderTarget
	}
	enabled := map[string]bool{}
	featureIDs := map[int64]string{}
	for _, feature := range p.Features {
		enabled[feature.FeatureCode] = feature.IsEnabled
		if feature.ID != 0 {
			featureIDs[feature.ID] = feature.FeatureCode
		}
	}
	specs := p.Templates
	if len(specs) == 0 {
		for _, spec := range BuiltinTemplates() {
			if strings.EqualFold(spec.Language, p.Target.Language) && strings.EqualFold(spec.Framework, p.Target.Framework) {
				specs = append(specs, spec)
			}
		}
	}
	files := map[string]string{}
	var data *RenderData
	var legacyPaths map[string]string
	if strings.EqualFold(p.Target.Language, "go") {
		var err error
		data, err = p.goData(enabled)
		if err != nil {
			return nil, err
		}
		legacyPaths = map[string]string{}
		for _, target := range data.Targets() {
			legacyPaths[target.Template] = target.Path
		}
	}
	view, err := p.portableView()
	if err != nil {
		return nil, err
	}
	for _, spec := range specs {
		feature := spec.FeatureCode
		if spec.FeatureID != 0 {
			feature = featureIDs[spec.FeatureID]
			if feature == "" {
				return nil, fmt.Errorf("模板引用未注册功能: %s", spec.TemplateCode)
			}
		}
		if feature == "" {
			feature = templateFeatures[path.Base(spec.SourcePath)]
		}
		if !enabled[feature] {
			continue
		}
		if err := validateTemplate(spec, p.Target); err != nil {
			return nil, err
		}
		var output, content string
		if data != nil {
			name := path.Base(spec.SourcePath)
			output = legacyPaths[name]
			if output == "" {
				continue
			}
			if name == "proto.tmpl" || strings.HasPrefix(name, "proto_") {
				content, err = engine.renderer.Render(ctx, name, p.protoData(data))
			} else {
				content, err = engine.renderer.Render(ctx, name, data)
			}
		} else {
			switch path.Base(spec.SourcePath) {
			case "react_api.tmpl":
				output = "src/" + pkgStr.ToSnake(p.Domain.EntityName) + "/api.ts"
			case "react_page.tmpl":
				output = "src/" + pkgStr.ToSnake(p.Domain.EntityName) + "/Page.tsx"
			case "axum_model.tmpl":
				output = "src/" + pkgStr.ToSnake(p.Domain.EntityName) + "/model.rs"
			case "axum_handler.tmpl":
				output = "src/" + pkgStr.ToSnake(p.Domain.EntityName) + "/handler.rs"
			default:
				return nil, fmt.Errorf("模板没有可信输出规则: %s", spec.SourcePath)
			}
			var body []byte
			body, err = templateFS.ReadFile(spec.SourcePath)
			if err == nil {
				var parsed *template.Template
				parsed, err = template.New(spec.TemplateCode).Parse(string(body))
				if err == nil {
					var b strings.Builder
					err = parsed.Execute(&b, view)
					content = b.String()
				}
			}
		}
		if err != nil {
			return nil, err
		}
		if _, exists := files[output]; exists {
			return nil, fmt.Errorf("模板输出路径冲突: %s", output)
		}
		files[output] = content
	}
	if len(files) == 0 {
		return nil, ErrEmptyRenderTarget
	}
	return files, nil
}

func (p Project) goData(enabled map[string]bool) (*RenderData, error) {
	d := p.Domain
	cfg := TableConfig{
		EntityName: d.EntityName, EntityVar: d.EntityVar, DomainName: d.DomainName, ResourceName: d.ResourceName, ServiceName: d.ServiceName, GoPackage: d.PackagePath, APIPackage: d.APIPackage, ProtoPackage: d.ProtoPackage, TableName: p.Table.TableName, DisplayName: d.DisplayName, Architecture: p.Target.Architecture, OutputMode: p.Target.OutputMode, OutputPath: p.Target.OutputPath, TemplateType: TemplateCrud,
		GenEntSchema: enabled["ent_schema"], GenDomain: enabled["domain_entity"] || enabled["repository_interface"], GenRepository: enabled["repository_implementation"], GenUsecase: enabled["usecase"], GenCommand: enabled["command"], GenQuery: enabled["query"], GenHandler: enabled["handler"], GenProto: enabled["proto"], GenGrpc: true,
	}
	columns := map[int64]PhysicalColumn{}
	for _, c := range p.Table.Columns {
		columns[c.ID] = c
	}
	mapped := make([]ColumnConfig, 0, len(p.Fields))
	hasPK := false
	for _, f := range p.Fields {
		c := columns[f.ColumnID]
		fieldType := f.TypeName
		var err error
		if fieldType == "" {
			fieldType, err = MapDBType(c.DBType, "go", c.IsPrimaryKey)
			if err != nil {
				return nil, err
			}
		}
		name := f.SerializationName
		if name == "" {
			name = c.ColumnName
		}
		m := ColumnConfig{ColumnName: c.ColumnName, ColumnComment: c.ColumnComment, GoFieldName: f.FieldName, GoFieldType: fieldType, JSONName: name, ProtoName: name, ProtoType: f.SerializationType, DbType: c.DBType, IsPk: c.IsPrimaryKey, IsUnique: c.IsUnique, IsIncrement: c.IsIdentity, IsNillable: f.IsOptional, IsSensitive: f.Options["sensitive"] == true, DefaultValue: f.DefaultExpression}
		for _, u := range f.Usages {
			if !u.IsEnabled {
				continue
			}
			switch u.UsageContext {
			case "create", "create_request", "create_cmd":
				m.IsCreate = true
				m.IsRequired = u.IsRequired
			case "update", "update_request", "update_cmd":
				m.IsUpdate = true
			case "list", "list_response", "page_co":
				m.IsList = true
			case "detail", "detail_response", "response", "detail_co":
				m.IsDetail = true
			case "query", "query_request", "page_query":
				m.IsQuery = true
				m.QueryType = u.QueryOperator
			}
			m.FormType = u.UIComponent
			m.DictType = u.DictType
		}
		hasPK = hasPK || c.IsPrimaryKey
		mapped = append(mapped, m)
	}
	if !hasPK {
		return nil, ErrMissingPk
	}
	data := new(RenderData).Compose(cfg, mapped, nil)
	data.ResponseColumns = []ColumnView{}
	for _, column := range data.Columns {
		for _, field := range p.Fields {
			if columns[field.ColumnID].ColumnName != column.ColumnName {
				continue
			}
			for _, usage := range field.Usages {
				message, _ := usage.Options["message"].(string)
				response := slices.Contains([]string{"response", "detail_response", "list_response", "detail", "list", "page_co", "detail_co", "Info", p.Domain.EntityName + "Info"}, usage.UsageContext)
				if message != "" {
					response = message == "Info" || message == p.Domain.EntityName+"Info"
				}
				if usage.IsEnabled && response {
					data.ResponseColumns = append(data.ResponseColumns, column)
					break
				}
			}
		}
	}
	// 旧模板只识别一个 domain 开关，在实际制品选择中继续按 feature 精确过滤。
	return data, nil
}

type portableField struct {
	Name, Type, JSONName string
	Optional             bool
}
type portableData struct {
	Entity    string
	Fields    []portableField
	Pages     []Page
	PagesJSON string
}

func (p Project) portableView() (portableData, error) {
	view := portableData{Entity: p.Domain.EntityName, Pages: p.Pages}
	pages := p.Pages
	if pages == nil {
		pages = []Page{}
	}
	body, err := json.Marshal(pages)
	if err != nil {
		return view, fmt.Errorf("页面配置不能序列化: %w", err)
	}
	view.PagesJSON = string(body)
	columns := map[int64]PhysicalColumn{}
	for _, c := range p.Table.Columns {
		columns[c.ID] = c
	}
	for _, f := range p.Fields {
		if f.Options["sensitive"] == true {
			continue
		}
		c := columns[f.ColumnID]
		name := f.SerializationName
		if name == "" {
			name = c.ColumnName
		}
		typ := f.TypeName
		if typ == "" {
			var err error
			typ, err = MapDBType(c.DBType, p.Target.Language, c.IsPrimaryKey)
			if err != nil {
				return view, err
			}
		}
		if strings.EqualFold(p.Target.Language, "typescript") && c.IsPrimaryKey {
			typ = "string"
		}
		if strings.EqualFold(p.Target.Language, "rust") && c.IsPrimaryKey {
			typ = "String"
		}
		view.Fields = append(view.Fields, portableField{Name: pkgStr.ToSnake(f.FieldName), JSONName: name, Type: typ, Optional: f.IsOptional})
	}
	return view, nil
}
