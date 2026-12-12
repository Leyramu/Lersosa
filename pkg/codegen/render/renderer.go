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
	"embed"
	"errors"
	"fmt"
	"strings"
	"sync"
	"text/template"

	pkgStr "github.com/leyramu/lersosa/pkg/utils/strutil"

	"github.com/leyramu/lersosa/pkg/log"
)

//go:embed templates
var templateFS embed.FS

// templatesPattern 模板文件匹配式
const templatesPattern = "templates/*.tmpl"

// TemplateRenderer 模板渲染器
type TemplateRenderer struct {
	load func() (*template.Template, error)
	log  *log.Helper
}

// NewTemplateRenderer 构造模板渲染器
func NewTemplateRenderer(logger log.Logger) *TemplateRenderer {
	renderer := &TemplateRenderer{
		log: log.NewHelper(logger),
	}
	renderer.load = sync.OnceValues(func() (*template.Template, error) {
		set, err := template.New("codegen").Funcs(templateFuncMap()).ParseFS(templateFS, templatesPattern)
		if err != nil {
			return nil, fmt.Errorf("解析模板集失败: %w", err)
		}
		return set, nil
	})
	return renderer
}

// Render 按模板名渲染内容
func (renderer *TemplateRenderer) Render(_ context.Context, name string, data *RenderData) (string, error) {
	if name == "" {
		return "", errors.New("模板名不能为空")
	}
	if data == nil {
		return "", ErrMissingTableSnapshot
	}
	if err := data.Validate(); err != nil {
		return "", err
	}
	set, err := renderer.load()
	if err != nil {
		return "", err
	}
	var builder strings.Builder
	if err = set.ExecuteTemplate(&builder, name, data); err != nil {
		return "", fmt.Errorf("渲染模板 %s 失败: %w", name, err)
	}
	renderer.log.Debugf("模板 %s 渲染完成，共 %d 字节", name, builder.Len())
	return builder.String(), nil
}

// templateFuncMap 模板函数集
func templateFuncMap() template.FuncMap {
	return template.FuncMap{
		"lower":      strings.ToLower,
		"upper":      strings.ToUpper,
		"title":      strings.ToTitle,
		"camel":      pkgStr.ToLowerCamel,
		"pascal":     pkgStr.ToPascalCase,
		"snake":      pkgStr.ToSnake,
		"trim":       strings.TrimSpace,
		"trimSuffix": func(suffix, value string) string { return strings.TrimSuffix(value, suffix) },
		"trimPrefix": func(prefix, value string) string { return strings.TrimPrefix(value, prefix) },
		"hasSuffix": func(value string, suffixes ...string) bool {
			return pkgStr.HasAnySuffixFold(value, suffixes)
		},
		"hasPrefix": func(value string, prefixes ...string) bool {
			return pkgStr.HasAnyPrefixFold(value, prefixes)
		},
		"join": strings.Join,
		"add":  func(a, b int) int { return a + b },
		"hasUnique": func(columns []ColumnView) bool {
			for _, column := range columns {
				if column.IsUnique {
					return true
				}
			}
			return false
		},
		"hasJSON": func(columns []ColumnView) bool {
			for _, column := range columns {
				if column.GoFieldType == "map[string]any" {
					return true
				}
			}
			return false
		},
		"protoType": func(goType string) string {
			switch goType {
			case "int64", "int32", "bool":
				return goType
			case "float64":
				return "double"
			case "float32":
				return "float"
			case "[]byte":
				return "bytes"
			case "map[string]any":
				return "google.protobuf.Struct"
			default:
				return "string"
			}
		},
	}
}
