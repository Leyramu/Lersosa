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
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// ACLStruct identifies a named Go struct and the import used by generated code.
// Dir is relative to the calling module's go.mod directory.
type ACLStruct struct {
	Dir    string
	Name   string
	Import string
	Alias  string
}

// ACLOverride provides an expression for a field requiring business-specific conversion.
// SourceField, when set, must exist in the source struct.
type ACLOverride struct {
	SourceField string
	Expression  string
}

// ACLPair describes one checked struct conversion. PageRowFunc generates a page
// conversion from Rows and Total and preserves an empty page for a nil source.
type ACLPair struct {
	FuncName          string
	Source            ACLStruct
	Target            ACLStruct
	Overrides         map[string]ACLOverride
	Skip              []string
	PageRowFunc       string
	FlattenField      string
	AdditionalSources []ACLStruct
	ArgumentFields    []string
}

// ACLConfig adds a strict BFF ACL output to the existing matcher and renderer.
type ACLConfig struct {
	OutputDir  string
	OutputFile string
	Package    string
	Policy     MatchPolicy
	Pairs      []ACLPair
	Imports    []string
	ExtraCode  string
}

// GenerateACL validates both Go structs and every exported destination field
// before writing a deterministic generated file.
func GenerateACL(cfg ACLConfig) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root := FindModuleRoot(cwd)
	if root == "" {
		return "", fmt.Errorf("ACL convertor: cannot find go.mod")
	}
	if cfg.OutputDir == "" || cfg.OutputFile == "" || cfg.Package == "" || len(cfg.Pairs) == 0 {
		return "", fmt.Errorf("ACL convertor: incomplete output configuration")
	}
	var funcs []ConvertorFunc
	imports := slices.Clone(cfg.Imports)
	for _, pair := range cfg.Pairs {
		fn, err := buildACLPair(root, pair, cfg.Policy, false)
		if err != nil {
			return "", err
		}
		funcs = append(funcs, fn)
		imports = append(imports, fmt.Sprintf("%s %q", pair.Source.Alias, pair.Source.Import), fmt.Sprintf("%s %q", pair.Target.Alias, pair.Target.Import))
	}
	if UsesSlicesClone(funcs) {
		imports = append(imports, fmt.Sprintf("%q", "slices"))
	}
	content, err := Render(InfraData{Package: cfg.Package, Imports: UniqueImports(imports), Convertors: funcs, ExtraCode: cfg.ExtraCode})
	if err != nil {
		return "", err
	}
	out := filepath.Join(root, cfg.OutputDir, cfg.OutputFile)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(out, content, 0o644); err != nil {
		return "", err
	}
	return out, nil
}

func buildACLPair(root string, pair ACLPair, policy MatchPolicy, allowUnmatched bool) (ConvertorFunc, error) {
	if pair.FuncName == "" {
		return ConvertorFunc{}, fmt.Errorf("ACL convertor: empty function name")
	}
	src, err := findACLStruct(root, pair.Source)
	if err != nil {
		return ConvertorFunc{}, fmt.Errorf("%s source: %w", pair.FuncName, err)
	}
	dst, err := findACLStruct(root, pair.Target)
	if err != nil {
		return ConvertorFunc{}, fmt.Errorf("%s target: %w", pair.FuncName, err)
	}
	fn := ConvertorFunc{FuncName: pair.FuncName, Comment: "converts checked ACL fields", SrcTypeRef: pair.Source.Alias + "." + src.Name, DstTypeRef: pair.Target.Alias + "." + dst.Name}
	if pair.PageRowFunc != "" {
		if src.FieldMap["Rows"].Name == "" || src.FieldMap["Total"].Name == "" || dst.FieldMap["Rows"].Name == "" || dst.FieldMap["Total"].Name == "" {
			return ConvertorFunc{}, fmt.Errorf("%s: page requires Rows and Total in both structs", pair.FuncName)
		}
		rowType := strings.TrimPrefix(dst.FieldMap["Rows"].Type, "[]*")
		if rowType == dst.FieldMap["Rows"].Type || strings.Contains(rowType, ".") {
			return ConvertorFunc{}, fmt.Errorf("%s: unsupported page row type %s", pair.FuncName, dst.FieldMap["Rows"].Type)
		}
		var fields strings.Builder
		fields.WriteString("Rows: rows, Total: src.Total")
		for _, mapping := range MatchFields(src, dst, nil, policy) {
			if mapping.DstField == "Rows" || mapping.DstField == "Total" {
				continue
			}
			expression := mapping.Conversion
			if expression == "" {
				expression = "src." + mapping.SrcField
			}
			fields.WriteString(", " + mapping.DstField + ": " + expression)
		}
		fn.Body = fmt.Sprintf("\tif src == nil { src = &%s{} }\n\trows := make([]*%s.%s, 0, len(src.Rows))\n\tfor _, row := range src.Rows { rows = append(rows, %s(row)) }\n\treturn &%s{%s}", fn.SrcTypeRef, pair.Target.Alias, rowType, pair.PageRowFunc, fn.DstTypeRef, fields.String())
		return fn, nil
	}
	matched := MatchFields(src, dst, nil, policy)
	byTarget := make(map[string]Mapping, len(matched))
	for _, m := range matched {
		byTarget[m.DstField] = m
	}
	skipped := make(map[string]bool, len(pair.Skip))
	for _, name := range pair.Skip {
		if dst.FieldMap[name].Name == "" {
			return ConvertorFunc{}, fmt.Errorf("%s: skipped target field %s does not exist", pair.FuncName, name)
		}
		skipped[name] = true
	}
	for name, override := range pair.Overrides {
		if dst.FieldMap[name].Name == "" || override.Expression == "" {
			return ConvertorFunc{}, fmt.Errorf("%s: invalid override for target field %s", pair.FuncName, name)
		}
		if override.SourceField != "" && src.FieldMap[override.SourceField].Name == "" {
			return ConvertorFunc{}, fmt.Errorf("%s: override source field %s does not exist", pair.FuncName, override.SourceField)
		}
		if skipped[name] {
			return ConvertorFunc{}, fmt.Errorf("%s: target field %s is both skipped and overridden", pair.FuncName, name)
		}
	}
	for _, field := range dst.Fields {
		if !isExportedACLField(field.Name) || skipped[field.Name] {
			continue
		}
		if override, ok := pair.Overrides[field.Name]; ok {
			fn.Mappings = append(fn.Mappings, Mapping{SrcField: override.SourceField, DstField: field.Name, Conversion: override.Expression})
			continue
		}
		mapping, ok := byTarget[field.Name]
		if !ok {
			if allowUnmatched {
				for _, source := range src.Fields {
					if strings.EqualFold(source.Name, field.Name) && !isACLParsedID(source.Type, field.Type) {
						return ConvertorFunc{}, fmt.Errorf("%s: unsupported conversion %s.%s (%s) -> %s.%s (%s)", pair.FuncName, src.Name, source.Name, source.Type, dst.Name, field.Name, field.Type)
					}
				}
				continue
			}
			return ConvertorFunc{}, fmt.Errorf("%s: uncovered target field %s.%s", pair.FuncName, dst.Name, field.Name)
		}
		fn.Mappings = append(fn.Mappings, mapping)
	}
	return fn, nil
}

// isACLParsedID leaves fallible ID parsing to the calling Controller.
func isACLParsedID(source, target string) bool {
	s, d := NormalizeType(source), NormalizeType(target)
	return (s == "string" && d == "int64") || (s == "[]string" && d == "[]int64")
}

func findACLStruct(root string, ref ACLStruct) (StructInfo, error) {
	if ref.Dir == "" || ref.Name == "" || ref.Import == "" || ref.Alias == "" {
		return StructInfo{}, fmt.Errorf("incomplete Go struct reference")
	}
	dir := filepath.Join(root, ref.Dir)
	if _, err := os.Stat(dir); err != nil {
		return StructInfo{}, fmt.Errorf("missing struct directory %s: %w", dir, err)
	}
	info := FindStructInDir(dir, ref.Name)
	if info.Name == "" {
		return StructInfo{}, fmt.Errorf("missing Go struct %s in %s", ref.Name, dir)
	}
	return info, nil
}

func isExportedACLField(name string) bool {
	return name != "" && strings.ToUpper(name[:1]) == name[:1]
}

// ACLResource 以命名与类型约定描述一个 BFF GraphQL 资源到服务 pb 的 ACL 转换，
// 消费端仅需声明不符合约定的例外字段，类型名、标准转换、辅助函数与导入全部自动推导。
type ACLResource struct {
	Domain          string
	Resource        string
	Model           string
	IDField         string
	GetComputed     map[string]ACLOverride
	ModifyOverrides map[string]ACLOverride
	InputSkips      []string
	ExtraCode       string
}

// aclDefaultGetSkips 详情读取通常不返回审计字段，存在时自动跳过。
var aclDefaultGetSkips = []string{"CreateDept", "CreateBy", "CreateTime", "UpdateBy", "UpdateTime"}

// aclFormatOptionalIDSrc 与 aclFormatIDSSrc 在对应转换出现时按需注入到产物尾部。
const aclFormatOptionalIDSrc = `func formatOptionalID(id *int64) *string {
	if id == nil {
		return nil
	}
	value := strconv.FormatInt(*id, 10)
	return &value
}
`

const aclFormatIDSSrc = `func formatIDs(ids []int64) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		result = append(result, strconv.FormatInt(id, 10))
	}
	return result
}
`

// GenerateGraphQLACL 依据 Model 名推导 {Model}GetReply/PageReply/SaveRequest/ModifyRequest/Input/Page
// 等类型，套用 pb 与 GraphQL model 之间的转换策略后写出 _convertor_gen.go。
func GenerateGraphQLACL(res ACLResource) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root := FindModuleRoot(cwd)
	if root == "" {
		return "", fmt.Errorf("ACL convertor: cannot find go.mod")
	}
	if res.Domain == "" || res.Resource == "" {
		domain, resource, derr := deriveACLDomainResource(root, cwd)
		if derr != nil {
			return "", derr
		}
		if res.Domain == "" {
			res.Domain = domain
		}
		if res.Resource == "" {
			res.Resource = resource
		}
	}
	pbImport := fmt.Sprintf("github.com/leyramu/lersosa/api/%s/service/%s/v1", res.Domain, res.Resource)
	modelImport := fmt.Sprintf("github.com/leyramu/lersosa/api/bff/web/%s/%s/v1/graphql/model", res.Domain, res.Resource)
	pbAlias := res.Domain + res.Resource + "v1"
	pbDir := filepath.Join("..", "..", "..", "api", res.Domain, "service", res.Resource, "v1")
	modelDir := filepath.Join("..", "..", "..", "api", "bff", "web", res.Domain, res.Resource, "v1", "graphql", "model")
	pbRef := func(name string) ACLStruct {
		return ACLStruct{Dir: pbDir, Name: name, Import: pbImport, Alias: pbAlias}
	}
	modelRef := func(name string) ACLStruct {
		return ACLStruct{Dir: modelDir, Name: name, Import: modelImport, Alias: "model"}
	}
	payloads, err := loadACLPayloads(filepath.Join(root, modelDir, "..", "acl.json"), pbRef, modelRef)
	if err != nil {
		return "", err
	}
	if len(payloads) > 0 {
		return generateGraphQLPayloads(root, res, payloads)
	}

	if res.Model == "" {
		model, derr := deriveACLModel(filepath.Join(root, pbDir))
		if derr != nil {
			return "", derr
		}
		res.Model = model
	}
	modelType := res.Model
	pbModel := modelType
	if FindStructInDir(filepath.Join(root, modelDir), modelType).Name == "" {
		prefixed := PascalCase(res.Domain) + modelType
		if FindStructInDir(filepath.Join(root, modelDir), prefixed).Name != "" {
			modelType = prefixed
		}
	}
	pageType := pbModel + "PageReply"
	rowType := pageType + "_" + pbModel
	saveType := pbModel + "SaveRequest"
	modifyType := pbModel + "ModifyRequest"
	pageModel := modelType + "Page"

	modelStruct, err := findACLStruct(root, modelRef(modelType))
	if err != nil {
		return "", err
	}
	rowStruct, rowErr := findACLStruct(root, pbRef(rowType))
	getStruct, getErr := findACLStruct(root, pbRef(pbModel+"GetReply"))
	_, pageErr := findACLStruct(root, pbRef(pageType))
	_, saveErr := findACLStruct(root, pbRef(saveType))
	_, modifyErr := findACLStruct(root, pbRef(modifyType))
	if getErr != nil && rowErr != nil && saveErr != nil && modifyErr != nil {
		return "", fmt.Errorf("ACL convertor: no convertible types found for %s", modelType)
	}
	idField := res.IDField
	if idField == "" {
		idSource := getStruct
		if getErr != nil {
			idSource = rowStruct
		}
		idField = detectACLIDField(idSource)
	}
	if idField == "" {
		return "", fmt.Errorf("ACL convertor: cannot detect id field for %s", modelType)
	}
	idOverride := ACLOverride{SourceField: idField, Expression: fmt.Sprintf("strconv.FormatInt(src.%s, 10)", idField)}
	getOverrides := make(map[string]ACLOverride, len(res.GetComputed)+1)
	rowOverrides := make(map[string]ACLOverride, len(res.GetComputed)+1)
	targetID := "ID"
	if modelStruct.FieldMap[targetID].Name == "" {
		targetID = ""
		for _, field := range modelStruct.Fields {
			if strings.EqualFold(field.Name, idField) {
				targetID = field.Name
				break
			}
		}
		if targetID == "" {
			return "", fmt.Errorf("ACL convertor: cannot match id field %s to %s", idField, modelType)
		}
	}
	getOverrides[targetID] = idOverride
	rowOverrides[targetID] = idOverride
	for name, override := range res.GetComputed {
		getOverrides[name] = override
		rowOverrides[name] = override
	}
	inputSkip := res.InputSkips
	if idField != "" {
		inputSkip = append([]string{idField}, res.InputSkips...)
	}

	enumHelpers := make(map[string]string)
	policy := graphQLACLPolicy(pbAlias, enumHelpers)
	pairs := make([]ACLPair, 0, 5)
	getSkip := make([]string, 0, len(aclDefaultGetSkips))
	for _, name := range aclDefaultGetSkips {
		if modelStruct.FieldMap[name].Name != "" && getStruct.FieldMap[name].Name == "" {
			getSkip = append(getSkip, name)
		}
	}
	if field := modelStruct.FieldMap["Children"]; field.Type == "[]*"+modelType {
		getOverrides["Children"] = aclChildrenOverride(getStruct, modelType, "To"+modelType+"FromGet")
		rowOverrides["Children"] = aclChildrenOverride(rowStruct, modelType, "To"+modelType+"FromRow")
	}
	if getErr == nil {
		pairs = append(pairs, ACLPair{FuncName: "To" + modelType + "FromGet", Source: pbRef(pbModel + "GetReply"), Target: modelRef(modelType), Overrides: getOverrides, Skip: getSkip})
	}
	if FindStructInDir(filepath.Join(root, pbDir), pbModel+"GetDefaultReply").Name != "" {
		pairs = append(pairs, ACLPair{FuncName: "To" + modelType + "FromDefault", Source: pbRef(pbModel + "GetDefaultReply"), Target: modelRef(modelType), Overrides: map[string]ACLOverride{targetID: idOverride}})
	}
	if rowErr == nil {
		pairs = append(pairs, ACLPair{FuncName: "To" + modelType + "FromRow", Source: pbRef(rowType), Target: modelRef(modelType), Overrides: rowOverrides})
	}
	if pageErr == nil && rowErr == nil {
		if _, err := findACLStruct(root, modelRef(pageModel)); err == nil {
			pairs = append(pairs, ACLPair{FuncName: "To" + pageModel, Source: pbRef(pageType), Target: modelRef(pageModel), PageRowFunc: "To" + modelType + "FromRow"})
		}
	}
	// 授权分页是独立的客户端用例，使用自己的协议消息和 schema 对象。
	if FindStructInDir(filepath.Join(root, pbDir), pbModel+"AuthPageReply").Name != "" {
		pairs = append(pairs,
			ACLPair{FuncName: "To" + modelType + "AuthorizationRole", Source: pbRef(pbModel + "AuthPageReply_Role"), Target: modelRef(modelType + "AuthorizationRole"), Overrides: map[string]ACLOverride{"ID": idOverride}},
			ACLPair{FuncName: "To" + modelType + "AuthorizationPage", Source: pbRef(pbModel + "AuthPageReply"), Target: modelRef(modelType + "AuthorizationPage"), PageRowFunc: "To" + modelType + "AuthorizationRole"},
		)
	}
	if saveErr == nil || modifyErr == nil {
		// 写侧仅在 model 存在输入结构时生成，缺失输入说明该资源不开放写操作，
		// 一旦确认存在输入则必须成功推导，避免掩盖真实的生成错误。
		if hasACLInput(filepath.Join(root, modelDir), modelType) {
			inputType, err := deriveACLInput(filepath.Join(root, modelDir), modelType)
			if err != nil {
				return "", err
			}
			saveStruct := FindStructInDir(filepath.Join(root, pbDir), saveType)
			if saveErr == nil && saveStruct.FieldMap[idField].Name != "" {
				pairs = append(pairs, ACLPair{FuncName: "To" + saveType, Source: modelRef(inputType), Target: pbRef(saveType), Skip: inputSkip})
			}
			if modifyErr == nil {
				pairs = append(pairs, ACLPair{FuncName: "To" + modifyType, Source: modelRef(inputType), Target: pbRef(modifyType), Overrides: res.ModifyOverrides, Skip: inputSkip})
			}
		}
	}
	if len(pairs) == 0 {
		return "", fmt.Errorf("ACL convertor: nothing to generate for %s", modelType)
	}

	var funcs []ConvertorFunc
	for _, pair := range pairs {
		fn, err := buildACLPair(root, pair, policy, true)
		if err != nil {
			return "", err
		}
		funcs = append(funcs, fn)
	}

	imports := []string{fmt.Sprintf("model %q", modelImport), fmt.Sprintf("%s %q", pbAlias, pbImport)}
	var extra strings.Builder
	extra.WriteString(res.ExtraCode)
	helperNames := make([]string, 0, len(enumHelpers))
	for name := range enumHelpers {
		helperNames = append(helperNames, name)
	}
	sort.Strings(helperNames)
	for _, name := range helperNames {
		extra.WriteString(enumHelpers[name])
	}
	used := collectACLConversions(funcs)
	if strings.Contains(used, "timeutil.") {
		imports = append(imports, `timeutil "github.com/leyramu/lersosa/pkg/utils/time"`)
	}
	if strings.Contains(used, "strconv.") || strings.Contains(used, "formatOptionalID(") {
		imports = append(imports, fmt.Sprintf("%q", "strconv"))
	}
	if strings.Contains(used, "ptrutil.") {
		imports = append(imports, fmt.Sprintf("%q", PtrUtilImport))
	}
	if strings.Contains(used, "slices.Clone(") {
		imports = append(imports, fmt.Sprintf("%q", "slices"))
	}
	if strings.Contains(used, "formatIDs(") {
		extra.WriteString(aclFormatIDSSrc)
	}
	if strings.Contains(used, "formatOptionalID(") {
		extra.WriteString(aclFormatOptionalIDSrc)
	}

	content, err := Render(InfraData{Package: "convertor", Imports: UniqueImports(imports), Convertors: funcs, ExtraCode: extra.String()})
	if err != nil {
		return "", err
	}
	out := filepath.Join(root, "internal/acl", res.Domain, res.Resource, "convertor", res.Resource+"_convertor_gen.go")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(out, content, 0o644); err != nil {
		return "", err
	}
	return out, nil
}

func aclChildrenOverride(source StructInfo, modelType, convert string) ACLOverride {
	if source.FieldMap["Children"].Name == "" {
		return ACLOverride{Expression: "[]*model." + modelType + "{}"}
	}
	return ACLOverride{SourceField: "Children", Expression: fmt.Sprintf("func() []*model.%s { rows := make([]*model.%s, 0, len(src.Children)); for _, row := range src.Children { rows = append(rows, %s(row)) }; return rows }()", modelType, modelType, convert)}
}

// detectACLIDField 取首个非指针 int64 且以 Id/ID 结尾的字段作为 GraphQL ID 的 pb 源字段。
func detectACLIDField(info StructInfo) string {
	for _, field := range info.Fields {
		if isPtrType(field.Type) {
			continue
		}
		if NormalizeType(field.Type) == "int64" && (strings.HasSuffix(field.Name, "Id") || strings.HasSuffix(field.Name, "ID")) {
			return field.Name
		}
	}
	return ""
}

// graphQLACLPolicy 组装 pb 与 GraphQL model 之间的匹配策略：同名匹配，int64/enum/slice 按类型规则转换，
// *int32 转枚举指针时自动登记一个 nil-safe 辅助函数。
func graphQLACLPolicy(pbAlias string, enumHelpers map[string]string) MatchPolicy {
	return MatchPolicy{
		FindField: func(srcField Field, dst StructInfo) *Field {
			for i := range dst.Fields {
				if strings.EqualFold(dst.Fields[i].Name, srcField.Name) {
					return &dst.Fields[i]
				}
			}
			return nil
		},
		Compatible: func(srcType, dstType string) bool {
			s := NormalizeType(srcType)
			d := NormalizeType(dstType)
			if (s == "timestamppb.Timestamp" && d == "time.Time") || (s == "time.Time" && d == "timestamppb.Timestamp") {
				return true
			}
			if s == d {
				return true
			}
			switch {
			case s == "structpb.Struct" && d == "map[string]any":
				return true
			case s == "[]int64" && d == "[]string":
				return true
			case s == "int64" && d == "string":
				return true
			case s == "int64" && d == "float64":
				return !isPtrType(srcType) && !isPtrType(dstType)
			case d == "int32" && isEnumName(s) && !isPtrType(srcType):
				return true
			case s == "int32" && isEnumName(d):
				return true
			default:
				return false
			}
		},
		Convert: func(srcField, dstField Field, srcVar string) string {
			s := NormalizeType(srcField.Type)
			d := NormalizeType(dstField.Type)
			ref := srcVar + "." + srcField.Name
			switch {
			case s == "timestamppb.Timestamp" && d == "time.Time":
				if isPtrType(dstField.Type) {
					return "timeutil.FromTimestampPtr(" + ref + ")"
				}
				return "timeutil.FromTimestamp(" + ref + ")"
			case s == "time.Time" && d == "timestamppb.Timestamp":
				if !isPtrType(srcField.Type) {
					ref = "&" + ref
				}
				return "timeutil.ToTimestamp(" + ref + ")"
			case s == "structpb.Struct" && d == "map[string]any":
				return "func() map[string]any { if " + ref + " == nil { return nil }; return " + ref + ".AsMap() }()"
			case s == "[]int64" && d == "[]string":
				return "formatIDs(" + ref + ")"
			case s == "int64" && d == "string" && isPtrType(srcField.Type) && isPtrType(dstField.Type):
				return "formatOptionalID(" + ref + ")"
			case s == "int64" && d == "string" && isPtrType(dstField.Type):
				return "formatOptionalID(&" + ref + ")"
			case s == "int64" && d == "string" && isPtrType(srcField.Type):
				return "strconv.FormatInt(ptrutil.From(" + ref + "), 10)"
			case s == "int64" && d == "string":
				return "strconv.FormatInt(" + ref + ", 10)"
			case s == "int64" && d == "float64":
				return "float64(" + ref + ")"
			case d == "int32" && isEnumName(s):
				return "int32(" + ref + ")"
			case s == "int32" && isEnumName(d) && isPtrType(dstField.Type) && isPtrType(srcField.Type):
				helper := "to" + d + "Ptr"
				enumHelpers[helper] = fmt.Sprintf("func %s(value *int32) *%s.%s {\n\tif value == nil {\n\t\treturn nil\n\t}\n\tresult := %s.%s(*value)\n\treturn &result\n}\n", helper, pbAlias, d, pbAlias, d)
				return helper + "(" + ref + ")"
			case s == "int32" && isEnumName(d) && isPtrType(dstField.Type):
				return fmt.Sprintf("new(%s.%s(%s))", pbAlias, d, ref)
			case s == "int32" && isEnumName(d) && isPtrType(srcField.Type):
				return fmt.Sprintf("%s.%s(ptrutil.From(%s))", pbAlias, d, ref)
			case s == "int32" && isEnumName(d):
				return fmt.Sprintf("%s.%s(%s)", pbAlias, d, ref)
			case NormalizeType(srcField.Type) == NormalizeType(dstField.Type) && isPtrType(srcField.Type) != isPtrType(dstField.Type):
				if isPtrType(srcField.Type) {
					return "ptrutil.From(" + ref + ")"
				}
				return "new(" + ref + ")"
			default:
				return ref
			}
		},
	}
}

// isPtrType 判断声明类型是否为指针包装。
func isPtrType(typeStr string) bool {
	return strings.HasPrefix(strings.TrimSpace(typeStr), "*")
}

// isEnumName 判断 pb 包内以大写开头的裸命名类型（枚举），排除标量与复合类型。
func isEnumName(typeStr string) bool {
	if typeStr == "" || strings.ContainsAny(typeStr, ".[]* ") {
		return false
	}
	switch typeStr {
	case "string", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "bool", "float32", "float64", "byte", "rune", "any", "error":
		return false
	}
	return typeStr[0] >= 'A' && typeStr[0] <= 'Z'
}

// collectACLConversions 汇总所有映射与函数体文本，用于按需判定导入与辅助函数。
func collectACLConversions(funcs []ConvertorFunc) string {
	var builder strings.Builder
	for _, fn := range funcs {
		builder.WriteString(fn.Body)
		for _, mapping := range fn.Mappings {
			builder.WriteString(mapping.Conversion)
		}
	}
	return builder.String()
}

// deriveACLDomainResource 从 go:generate 运行目录 internal/acl/<domain>/<resource>/convertor 反推 domain 与 resource。
func deriveACLDomainResource(root, cwd string) (string, string, error) {
	rel, err := filepath.Rel(root, cwd)
	if err != nil {
		return "", "", fmt.Errorf("ACL convertor: cannot resolve working directory: %w", err)
	}
	segments := strings.Split(filepath.ToSlash(rel), "/")
	for i := 0; i+2 < len(segments); i++ {
		if segments[i] == "acl" {
			return segments[i+1], segments[i+2], nil
		}
	}
	return "", "", fmt.Errorf("ACL convertor: cannot derive domain and resource from %s", rel)
}

// deriveACLModel prefers a unique GetReply, then a page-only resource's PageReply.
func deriveACLModel(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("ACL convertor: cannot read pb directory %s: %w", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	getModels := make(map[string]bool)
	pageModels := make(map[string]bool)
	for _, name := range names {
		infos, perr := ParseAllStructs(filepath.Join(dir, name))
		if perr != nil {
			continue
		}
		for _, info := range infos {
			if before, ok := strings.CutSuffix(info.Name, "GetReply"); ok {
				getModels[before] = true
			}
			if before, ok := strings.CutSuffix(info.Name, "PageReply"); ok {
				pageModels[before] = true
			}
		}
	}
	candidates := getModels
	if len(getModels) > 1 {
		shared := make(map[string]bool)
		for model := range getModels {
			if pageModels[model] {
				shared[model] = true
			}
		}
		if len(shared) == 1 {
			candidates = shared
		}
	}
	if len(candidates) == 0 {
		candidates = pageModels
	}
	if len(candidates) == 1 {
		for model := range candidates {
			return model, nil
		}
	}
	return "", fmt.Errorf("ACL convertor: expected one GetReply or PageReply model in %s, found %d", dir, len(candidates))
}

// hasACLInput 判断 model 包是否存在可用的写侧输入结构：{Model}Input 或唯一的 *Input。
func hasACLInput(dir, modelType string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	preferred := modelType + "Input"
	candidates := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		infos, perr := ParseAllStructs(filepath.Join(dir, entry.Name()))
		if perr != nil {
			continue
		}
		for _, info := range infos {
			if info.Name == preferred {
				return true
			}
			if strings.HasSuffix(info.Name, "Input") {
				candidates++
			}
		}
	}
	return candidates > 0
}

// deriveACLInput 定位 model 包中的输入结构：优先 {Model}Input，否则取包内唯一的 *Input 结构（如 UserWriteInput）。
func deriveACLInput(dir, modelType string) (string, error) {
	preferred := modelType + "Input"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("ACL convertor: cannot read model directory %s: %w", dir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	candidates := make([]string, 0)
	for _, name := range names {
		infos, perr := ParseAllStructs(filepath.Join(dir, name))
		if perr != nil {
			continue
		}
		for _, info := range infos {
			if info.Name == preferred {
				return preferred, nil
			}
			if strings.HasSuffix(info.Name, "Input") {
				candidates = append(candidates, info.Name)
			}
		}
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	return "", fmt.Errorf("ACL convertor: cannot determine input type for %s (candidates: %s)", modelType, strings.Join(candidates, ", "))
}
