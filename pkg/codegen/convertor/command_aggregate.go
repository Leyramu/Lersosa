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
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
)

// commandAggregateMinBusiness 命令装配聚合根所需最少业务列数 纯身份命令不携带业务载荷故不装配 只要有一个业务列就应与 Save 命令同样装配聚合根
const commandAggregateMinBusiness = 1

// generateAggregateCommands 仅为已有聚合根的领域生成 DTO 转换，无需额外参数。
func generateAggregateCommands(cfg Config, root string) ([]ConvertorFunc, []string, error) {
	dtoDir := filepath.Join(root, "internal/adapter", cfg.BizName, "dto")
	modelDir := filepath.Join(root, "internal/domain", cfg.owner(cfg.BizName), "model")
	target := FindAggregateRoot(modelDir, cfg.BizName)
	if target.Name == "" {
		return nil, nil, nil
	}
	for _, field := range target.Fields {
		if !ast.IsExported(field.Name) {
			// 私有成员的聚合沿用 GenerateAppConvertors 的已有构造函数规则。
			return nil, nil, nil
		}
	}
	module := ModuleName(root)
	imports := []string{module + "/internal/adapter/" + cfg.BizName + "/dto", module + "/internal/domain/" + cfg.owner(cfg.BizName) + "/model"}
	var functions []ConvertorFunc
	files, _ := filepath.Glob(filepath.Join(dtoDir, "*_cmd.go"))
	for _, file := range files {
		source := MustParseStruct(file)
		business := 0
		for _, field := range source.Fields {
			if !isIdentityReference(field.Name) && !strings.HasPrefix(field.Name, "Create") && !strings.HasPrefix(field.Name, "Update") && field.Name != "Remark" {
				business++
			}
		}
		if business < commandAggregateMinBusiness {
			continue
		}
		var body string
		var err error
		body, err = commandAggregateBody(cfg, root, dtoDir, modelDir, source, target, nil)
		if err != nil {
			return nil, nil, err
		}
		if body == "" {
			continue
		}
		functions = append(functions, ConvertorFunc{FuncName: "To" + target.Name + "From" + source.Name, Comment: source.Name + "转聚合根", SrcTypeRef: "dto." + source.Name, DstTypeRef: "model." + target.Name, Body: body, Aggregate: true})
	}
	if len(functions) == 0 {
		return nil, nil, nil
	}
	return functions, imports, nil
}

func commandAggregateBody(cfg Config, moduleRoot, dtoDir, modelDir string, source, target StructInfo, parents []string) (string, error) {
	topLevel := len(parents) == 0
	pair := source.Name + ":" + target.Name
	if slices.Contains(parents, pair) {
		return "", fmt.Errorf("recursive command aggregate model %s", pair)
	}
	parents = append(parents, pair)
	var fields strings.Builder
	exprs := make([]string, len(target.Fields))
	primary := strings.TrimSuffix(target.Name, "E") + "ID"
	files, _ := filepath.Glob(filepath.Join(modelDir, "*_entity.go"))
	for _, file := range files {
		if entity := MustParseStruct(file); entity.Name == target.Name {
			primary = commandPrimaryID(cfg, moduleRoot, strings.TrimSuffix(filepath.Base(file), "_entity.go"))
			break
		}
	}
	for index, dst := range target.Fields {
		if !ast.IsExported(dst.Name) {
			return "", fmt.Errorf("aggregate %s member %s is private; use its existing constructor rule", target.Name, dst.Name)
		}
		var src Field
		for _, candidate := range source.Fields {
			if strings.EqualFold(candidate.Name, dst.Name) {
				src = candidate
				break
			}
		}
		if dst.Name == "ID" {
			for _, candidate := range source.Fields {
				if strings.EqualFold(candidate.Name, primary) {
					src = candidate
					break
				}
			}
		}
		nested := findAggregateModel(modelDir, strings.TrimPrefix(strings.TrimPrefix(dst.Type, "[]"), "*"))
		if nested.Name == "" {
			if src.Name == "" {
				continue
			}
			if !cfg.Policy.Compatible(src.Type, dst.Type) {
				return "", fmt.Errorf("command %s.%s cannot convert to %s.%s", source.Name, src.Name, target.Name, dst.Name)
			}
			expression := cfg.Policy.Convert(src, dst, "src")
			exprs[index] = expression
			fields.WriteString(dst.Name + ": " + expression + ",\n")
			continue
		}
		if src.Name == "" && dst.JSONName != "" {
			src = aggregateSourceField(source, dst.JSONName)
		}
		if src.Name == "" {
			ownID := aggregateSourceField(source, aggregateEntityPrimaryID(cfg, moduleRoot, modelDir, nested.Name))
			if strings.HasPrefix(dst.Type, "[]") || ownID.Name == "" && (dst.Name != aggregateIdentityMember(modelDir, target.Name) || aggregateSourceField(source, "ID").Name == "") {
				continue
			}
		}
		childSource, value := source, "src"
		if src.Name != "" {
			childSource = FindStructInDir(dtoDir, strings.TrimPrefix(strings.TrimPrefix(src.Type, "[]"), "*"))
			value += "." + src.Name
			if childSource.Name == "" || strings.HasPrefix(src.Type, "[]") != strings.HasPrefix(dst.Type, "[]") {
				return "", fmt.Errorf("incompatible nested input %s.%s for %s.%s", source.Name, src.Name, target.Name, dst.Name)
			}
		}
		body, err := commandAggregateBody(cfg, moduleRoot, dtoDir, modelDir, childSource, nested, parents)
		if err != nil {
			return "", err
		}
		if body == "" {
			continue
		}
		expression := "func(src *dto." + childSource.Name + ") *model." + nested.Name + " {\n" + body + "}(" + value + ")"
		if strings.HasPrefix(dst.Type, "[]") {
			expression = "func(src []*dto." + childSource.Name + ") []*model." + nested.Name + " {\nif src == nil { return nil }; result := make([]*model." + nested.Name + ", len(src)); for i, item := range src { result[i] = func(src *dto." + childSource.Name + ") *model." + nested.Name + " {\n" + body + "}(item) }; return result\n}(" + value + ")"
		}
		exprs[index] = expression
		fields.WriteString(dst.Name + ": " + expression + ",\n")
	}
	if topLevel && aggregateConstructorExists(modelDir, target.Name) {
		assembled := false
		args := make([]string, len(target.Fields))
		for index := range target.Fields {
			if exprs[index] != "" {
				args[index] = exprs[index]
				assembled = true
				continue
			}
			args[index] = aggregateZeroValue(target.Fields[index].Type)
		}
		if !assembled {
			return "", nil
		}
		return "if src == nil { return nil }; return model.New" + target.Name + "(" + strings.Join(args, ", ") + ")\n", nil
	}
	if fields.Len() == 0 {
		return "", nil
	}
	return "if src == nil { return nil }; return &model." + target.Name + "{\n" + fields.String() + "}\n", nil
}

// aggregateConstructorExists 报告领域模型目录中是否存在形如 New<name> 的聚合根总构造函数。
func aggregateConstructorExists(modelDir, name string) bool {
	files, _ := filepath.Glob(filepath.Join(modelDir, "*.go"))
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			continue
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && function.Recv == nil && function.Name.Name == "New"+name {
				return true
			}
		}
	}
	return false
}

// aggregateZeroValue 为构造函数中命令未表态的成员渲染零值实参，与结构体字面量省略字段的效果等价。
func aggregateZeroValue(typeName string) string {
	trimmed := strings.TrimSpace(typeName)
	switch {
	case trimmed == "":
		return "nil"
	case strings.HasPrefix(trimmed, "*"), strings.HasPrefix(trimmed, "[]"), strings.HasPrefix(trimmed, "map["), strings.Contains(trimmed, "interface"):
		return "nil"
	case trimmed == "string":
		return `""`
	case trimmed == "bool":
		return "false"
	case trimmed == "byte", trimmed == "rune",
		strings.HasPrefix(trimmed, "int"), strings.HasPrefix(trimmed, "uint"), strings.HasPrefix(trimmed, "float"):
		return "0"
	}
	return "model." + trimmed + "{}"
}

// findAggregateModel 同时识别结构体以及 type Aggregate Entity 形式的领域模型。
func findAggregateModel(dir, name string) StructInfo {
	if !token.IsIdentifier(name) || !ast.IsExported(name) {
		return StructInfo{}
	}
	seen := map[string]bool{}
	original := name
	for !seen[name] {
		seen[name] = true
		if result := FindStructInDir(dir, name); result.Name != "" {
			result.Name = original
			return result
		}
		underlying := ""
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				continue
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if spec, ok := node.(*ast.TypeSpec); ok && spec.Name.Name == name {
					if identifier, ok := spec.Type.(*ast.Ident); ok {
						underlying = identifier.Name
					}
				}
				return true
			})
		}
		if underlying == "" {
			break
		}
		name = underlying
	}
	return StructInfo{}
}

func aggregateSourceField(source StructInfo, name string) Field {
	for _, field := range source.Fields {
		if strings.EqualFold(field.Name, name) {
			return field
		}
	}
	return Field{}
}

func aggregateEntityPrimaryID(cfg Config, root, modelDir, name string) string {
	files, _ := filepath.Glob(filepath.Join(modelDir, "*_entity.go"))
	for _, file := range files {
		if entity := MustParseStruct(file); entity.Name == name {
			return commandPrimaryID(cfg, root, strings.TrimSuffix(filepath.Base(file), "_entity.go"))
		}
	}
	return strings.TrimSuffix(name, "E") + "ID"
}

// aggregateIdentityMember 使用已有身份访问器，不以聚合成员的声明顺序猜测身份。
func aggregateIdentityMember(dir, name string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*_aggregate.go"))
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			continue
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Name.Name != "ID" || function.Recv == nil || function.Body == nil || exprString(token.NewFileSet(), function.Recv.List[0].Type) != "*"+name {
				continue
			}
			member := ""
			ast.Inspect(function.Body, func(node ast.Node) bool {
				if ret, ok := node.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
					if column, ok := ret.Results[0].(*ast.SelectorExpr); ok {
						if entity, ok := column.X.(*ast.SelectorExpr); ok {
							member = entity.Sel.Name
						}
					}
				}
				return true
			})
			return member
		}
	}
	return ""
}
