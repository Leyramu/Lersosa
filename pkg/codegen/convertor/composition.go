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
	"strings"
)

// GenerateCompositions 生成严格的多源组合，不查询数据或推断集合关联。
func GenerateCompositions(cfg Config, moduleRoot string) ([]ConvertorFunc, []string, error) {
	var functions []ConvertorFunc
	var imports []string
	rules := map[string]bool{}
	for _, rule := range cfg.Compositions {
		if !token.IsIdentifier(rule.FuncName) || len(rule.Sources) < 2 {
			return nil, nil, fmt.Errorf("%s: composition requires a function name and sources", rule.FuncName)
		}
		if _, exists := rules[rule.FuncName]; exists {
			return nil, nil, fmt.Errorf("%s: duplicate composition function", rule.FuncName)
		}
		rules[rule.FuncName] = true
	}
	for _, rule := range cfg.Compositions {
		if cfg.Policy.FindField == nil || cfg.Policy.Compatible == nil || cfg.Policy.Convert == nil {
			return nil, nil, fmt.Errorf("%s: incomplete composition match policy", rule.FuncName)
		}
		target, targetImport, err := compositionStruct(moduleRoot, rule.TargetFile, rule.TargetType)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", rule.FuncName, err)
		}
		imports = append(imports, targetImport)
		sources := map[string]StructInfo{}
		references := map[string]CompositionSource{}
		candidates := map[string][]Mapping{}
		var parameters, guards []string
		for _, ref := range rule.Sources {
			if !token.IsIdentifier(ref.Parameter) || ref.Parameter == "nil" || sources[ref.Parameter].Name != "" {
				return nil, nil, fmt.Errorf("%s: invalid or duplicate source parameter %q", rule.FuncName, ref.Parameter)
			}
			source, sourceImport, err := compositionStruct(moduleRoot, ref.File, ref.Type)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", rule.FuncName, err)
			}
			if ref.Parameter == source.PkgName || ref.Parameter == target.PkgName {
				return nil, nil, fmt.Errorf("%s: source parameter %s shadows a struct package", rule.FuncName, ref.Parameter)
			}
			sources[ref.Parameter] = source
			references[ref.Parameter] = ref
			imports = append(imports, sourceImport)
			prefix := "*"
			if ref.Slice {
				prefix = "[]*"
			}
			parameters = append(parameters, ref.Parameter+" "+prefix+source.PkgName+"."+source.Name)
			if !ref.Optional && !ref.Slice {
				guards = append(guards, ref.Parameter+" == nil")
			}
			if ref.Slice || ref.Optional {
				continue
			}
			for _, mapping := range MatchFields(source, target, nil, cfg.Policy) {
				field := source.FieldMap[mapping.SrcField]
				if !ast.IsExported(field.Name) {
					continue
				}
				mapping.SrcField = ref.Parameter + "." + field.Name
				mapping.Conversion = cfg.Policy.Convert(field, target.FieldMap[mapping.DstField], ref.Parameter)
				candidates[mapping.DstField] = append(candidates[mapping.DstField], mapping)
			}
		}
		for field := range rule.Fields {
			if target.FieldMap[field].Name == "" {
				return nil, nil, fmt.Errorf("%s: unknown target field %s", rule.FuncName, field)
			}
		}
		function := ConvertorFunc{
			FuncName: rule.FuncName, Comment: "多个源结构体组合转换", Parameters: strings.Join(parameters, ", "),
			DstTypeRef: target.PkgName + "." + target.Name,
		}
		for _, field := range target.Fields {
			if !ast.IsExported(field.Name) {
				continue
			}
			if origin, explicit := rule.Fields[field.Name]; explicit {
				parameter, name, ok := strings.Cut(origin, ".")
				if !ok && sources[origin].Name != "" {
					conversion, err := compositionValue(references[origin], sources[origin], field, cfg.Policy)
					if err != nil {
						return nil, nil, fmt.Errorf("%s: %w", rule.FuncName, err)
					}
					function.Mappings = append(function.Mappings, Mapping{SrcField: origin, DstField: field.Name, Conversion: conversion})
					continue
				}
				if ref := references[parameter]; ref.Slice || ref.Optional {
					return nil, nil, fmt.Errorf("%s: source %s must be mapped as a whole converted value", rule.FuncName, parameter)
				}
				source := sources[parameter].FieldMap[name]
				if !ok || !ast.IsExported(source.Name) {
					return nil, nil, fmt.Errorf("%s: missing source field %s for %s", rule.FuncName, origin, field.Name)
				}
				if !cfg.Policy.Compatible(source.Type, field.Type) {
					return nil, nil, fmt.Errorf("%s: incompatible conversion %s (%s) -> %s (%s)", rule.FuncName, origin, source.Type, field.Name, field.Type)
				}
				function.Mappings = append(function.Mappings, Mapping{SrcField: origin, DstField: field.Name, Conversion: cfg.Policy.Convert(source, field, parameter)})
				continue
			}
			switch options := candidates[field.Name]; len(options) {
			case 0:
				return nil, nil, fmt.Errorf("%s: uncovered target field %s.%s", rule.FuncName, target.Name, field.Name)
			case 1:
				function.Mappings = append(function.Mappings, options[0])
			default:
				return nil, nil, fmt.Errorf("%s: ambiguous target field %s.%s; declare its source", rule.FuncName, target.Name, field.Name)
			}
		}
		var body strings.Builder
		if len(guards) > 0 {
			fmt.Fprintf(&body, "if %s { return nil }\n", strings.Join(guards, " || "))
		}
		fmt.Fprintf(&body, "return &%s{\n", function.DstTypeRef)
		for _, mapping := range function.Mappings {
			fmt.Fprintf(&body, "%s: %s,\n", mapping.DstField, mapping.Conversion)
		}
		body.WriteString("}\n")
		function.Body = body.String()
		functions = append(functions, function)
	}
	return functions, UniqueImports(imports), nil
}

func compositionValue(ref CompositionSource, source StructInfo, field Field, policy MatchPolicy) (string, error) {
	prefix := "*"
	if ref.Slice {
		prefix = "[]*"
	}
	if !strings.HasPrefix(field.Type, prefix) {
		return "", fmt.Errorf("%s: incompatible nested target %s", field.Name, field.Type)
	}
	elementType := strings.TrimPrefix(field.Type, prefix)
	expression, err := parser.ParseExpr(elementType)
	if err != nil {
		return "", err
	}
	shape, ok := expression.(*ast.StructType)
	if !ok {
		return "", fmt.Errorf("%s: nested target must declare its own anonymous client fields", field.Name)
	}
	target := StructInfo{FieldMap: map[string]Field{}}
	for _, declaration := range shape.Fields.List {
		for _, name := range declaration.Names {
			value := Field{Name: name.Name, Type: exprString(token.NewFileSet(), declaration.Type)}
			target.Fields = append(target.Fields, value)
			target.FieldMap[value.Name] = value
		}
	}
	mappings := map[string]Mapping{}
	for _, mapping := range MatchFields(source, target, nil, policy) {
		mappings[mapping.DstField] = mapping
	}
	var literal strings.Builder
	literal.WriteString("&" + elementType + "{\n")
	for _, targetField := range target.Fields {
		mapping, exists := mappings[targetField.Name]
		if !exists {
			return "", fmt.Errorf("%s: uncovered target field %s", field.Name, targetField.Name)
		}
		fmt.Fprintf(&literal, "%s: %s,\n", targetField.Name, policy.Convert(source.FieldMap[mapping.SrcField], targetField, "row"))
	}
	literal.WriteString("}")
	if !ref.Slice {
		return fmt.Sprintf("func(row *%s.%s) %s { if row == nil { return nil }; return %s }(%s)", source.PkgName, source.Name, field.Type, literal.String(), ref.Parameter), nil
	}
	return fmt.Sprintf("func() %s { rows := make(%s,0,len(%s)); for _, row := range %s { if row == nil { rows = append(rows,nil); continue }; rows = append(rows,%s) }; return rows }()", field.Type, field.Type, ref.Parameter, ref.Parameter, literal.String()), nil
}

func compositionStruct(root, file, name string) (StructInfo, string, error) {
	info, err := FindStruct(filepath.Join(root, file), name)
	if err != nil {
		return StructInfo{}, "", err
	}
	if info.Name == "" {
		return StructInfo{}, "", fmt.Errorf("missing struct %s in %s", name, file)
	}
	return info, filepath.ToSlash(filepath.Join(ModuleName(root), filepath.Dir(file))), nil
}
