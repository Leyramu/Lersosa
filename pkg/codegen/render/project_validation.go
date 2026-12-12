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
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Validate 检查快照内引用、组件图、依赖及可信模板。
func (p Project) Validate() error {
	if p.Table.ID <= 0 || p.Target.ID <= 0 || p.Target.TableID != p.Table.ID || p.Domain.TargetID != p.Target.ID {
		return fmt.Errorf("表、目标与领域绑定无效")
	}
	for _, name := range []string{p.Domain.EntityName, p.Domain.EntityVar, p.Domain.DomainName, p.Domain.ResourceName, p.Domain.ServiceName} {
		if name != "" && !identifierPattern.MatchString(name) {
			return fmt.Errorf("非法生成标识符: %s", name)
		}
	}
	if !identifierPattern.MatchString(p.Domain.EntityName) {
		return fmt.Errorf("实体名无效")
	}
	language := strings.ToLower(p.Target.Language)
	switch language {
	case "go":
		if p.Target.Framework != "" && !strings.EqualFold(p.Target.Framework, "kratos") {
			return fmt.Errorf("仅支持 Kratos 的 Go 目标")
		}
		if p.Target.ORM != "" && !strings.EqualFold(p.Target.ORM, "ent") {
			return fmt.Errorf("仅支持 Ent 的 Go 目标")
		}
	case "typescript":
		if !strings.EqualFold(p.Target.Framework, "react") {
			return fmt.Errorf("TypeScript 目标仅支持 React")
		}
	case "rust":
		if !strings.EqualFold(p.Target.Framework, "axum") {
			return fmt.Errorf("仅支持 Axum 的 Rust 目标")
		}
	default:
		return fmt.Errorf("不支持的目标语言: %s", p.Target.Language)
	}
	columns := map[int64]bool{}
	for _, c := range p.Table.Columns {
		if c.ID <= 0 || columns[c.ID] {
			return fmt.Errorf("物理列ID无效或重复")
		}
		columns[c.ID] = true
	}
	fields := map[int64]bool{}
	names := map[string]bool{}
	serialized := map[string]bool{}
	for _, f := range p.Fields {
		if f.ID <= 0 || fields[f.ID] || f.TargetID != p.Target.ID || !columns[f.ColumnID] {
			return fmt.Errorf("字段引用无效: %d", f.ID)
		}
		if !identifierPattern.MatchString(f.FieldName) || names[f.FieldName] {
			return fmt.Errorf("字段名无效或重复: %s", f.FieldName)
		}
		if f.SerializationName != "" && (!identifierPattern.MatchString(f.SerializationName) || serialized[f.SerializationName]) {
			return fmt.Errorf("序列化字段名无效或重复")
		}
		fields[f.ID] = true
		names[f.FieldName] = true
		serialized[f.SerializationName] = true
		contexts := map[string]bool{}
		for _, u := range f.Usages {
			if u.FieldMappingID != 0 && u.FieldMappingID != f.ID {
				return fmt.Errorf("用途跨字段引用")
			}
			if contexts[u.UsageContext] {
				return fmt.Errorf("字段用途重复")
			}
			contexts[u.UsageContext] = true
		}
	}
	features := map[string]Feature{}
	builtinDependencies := map[string][]string{}
	for _, feature := range BuiltinFeatures() {
		builtinDependencies[feature.FeatureCode] = feature.Dependencies
	}
	for _, f := range p.Features {
		if f.FeatureCode == "" {
			return fmt.Errorf("功能码不能为空")
		}
		if _, ok := features[f.FeatureCode]; ok {
			return fmt.Errorf("功能码重复")
		}
		f.Dependencies = append(slices.Clone(f.Dependencies), builtinDependencies[f.FeatureCode]...)
		features[f.FeatureCode] = f
	}
	state := map[string]int{}
	var visit func(string) error
	visit = func(code string) error {
		if state[code] == 1 {
			return fmt.Errorf("功能依赖成环: %s", code)
		}
		if state[code] == 2 {
			return nil
		}
		state[code] = 1
		for _, dep := range features[code].Dependencies {
			if !features[dep].IsEnabled {
				return fmt.Errorf("缺少已启用功能依赖: %s", dep)
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[code] = 2
		return nil
	}
	for code, f := range features {
		if f.IsEnabled {
			if err := visit(code); err != nil {
				return err
			}
		}
	}
	for _, spec := range p.Templates {
		if err := validateTemplate(spec, p.Target); err != nil {
			return err
		}
	}
	pages := map[int64]bool{}
	allComponents := map[int64]bool{}
	for _, page := range p.Pages {
		if page.ID <= 0 || pages[page.ID] || page.TargetID != p.Target.ID {
			return fmt.Errorf("页面绑定无效")
		}
		pages[page.ID] = true
		components := map[int64]PageComponent{}
		for _, c := range page.Components {
			if c.ID <= 0 || allComponents[c.ID] || c.PageID != page.ID {
				return fmt.Errorf("组件跨页或重复")
			}
			components[c.ID] = c
			allComponents[c.ID] = true
			for _, f := range c.Fields {
				if f.ComponentID != c.ID || !fields[f.FieldMappingID] {
					return fmt.Errorf("页面字段绑定无效")
				}
			}
		}
		for _, c := range page.Components {
			seen := map[int64]bool{c.ID: true}
			for parent := c.ParentID; parent != nil; {
				item, ok := components[*parent]
				if !ok {
					return fmt.Errorf("组件父节点跨页或不存在")
				}
				if seen[*parent] {
					return fmt.Errorf("组件父节点成环")
				}
				seen[*parent] = true
				parent = item.ParentID
			}
		}
		for _, action := range page.Actions {
			if action.PageID != page.ID {
				return fmt.Errorf("动作跨页绑定")
			}
		}
	}
	return nil
}

func validateTemplate(spec TemplateSpec, target TargetConfig) error {
	if spec.TemplateCode == "" || spec.ModelVersion != "1.0.0" {
		return fmt.Errorf("模板名或内置模板版本无效: %s", spec.TemplateCode)
	}
	if spec.Engine != "" && spec.Engine != "go_template" && spec.Engine != "go-template" && spec.Engine != "text/template" {
		return fmt.Errorf("不支持模板引擎: %s", spec.Engine)
	}
	for _, pair := range [][2]string{{spec.Language, target.Language}, {spec.Framework, target.Framework}, {spec.ORM, target.ORM}, {spec.Architecture, target.Architecture}} {
		if pair[0] != "" && !strings.EqualFold(pair[0], pair[1]) {
			return fmt.Errorf("模板与目标不兼容: %s", spec.TemplateCode)
		}
	}
	if !fs.ValidPath(spec.SourcePath) || path.Ext(spec.SourcePath) != ".tmpl" || !strings.HasPrefix(spec.SourcePath, "templates/") {
		return fmt.Errorf("非法模板路径: %s", spec.SourcePath)
	}
	body, err := templateFS.ReadFile(spec.SourcePath)
	if err != nil {
		return fmt.Errorf("模板未内嵌: %w", err)
	}
	checksum := sha256.Sum256(body)
	if !strings.EqualFold(strings.TrimPrefix(spec.Checksum, "sha256:"), hex.EncodeToString(checksum[:])) {
		return fmt.Errorf("模板校验和不匹配: %s", spec.TemplateCode)
	}
	return nil
}
