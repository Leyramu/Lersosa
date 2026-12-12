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
	"sort"
	"strings"
)

// generateGraphQLPayloads reuses the checked matcher for non-CRUD RPC payloads.
// API-owned configuration resolves nested messages, lists and additional RPC sources.
// Fetching, ownership checks and ordinary Go collection assembly stay in Executor.
func generateGraphQLPayloads(root string, res ACLResource, pairs []ACLPair) (string, error) {
	helpers := map[string]string{}
	var funcs []ConvertorFunc
	var imports []string
	for _, pair := range pairs {
		pbAlias := pair.Source.Alias
		if pair.Target.Alias != "model" {
			pbAlias = pair.Target.Alias
		}
		policy := graphQLACLPolicy(pbAlias, helpers)
		imports = append(imports, fmt.Sprintf("%s %q", pair.Source.Alias, pair.Source.Import), fmt.Sprintf("%s %q", pair.Target.Alias, pair.Target.Import))
		src, err := findACLStruct(root, pair.Source)
		if err != nil {
			return "", err
		}
		dst, err := findACLStruct(root, pair.Target)
		if err != nil {
			return "", err
		}
		var parameters []string
		for _, name := range pair.ArgumentFields {
			field := dst.FieldMap[name]
			if field.Name == "" {
				return "", fmt.Errorf("%s: argument field %s does not exist", pair.FuncName, name)
			}
			argument := LowerFirst(name)
			parameters = append(parameters, argument+" "+aclFieldType(field.Type, pair.Target.Alias))
			pair.Overrides[name] = ACLOverride{Expression: argument}
		}
		if pair.Target.Alias == "model" && dst.FieldMap["ID"].Name != "" && pair.Overrides["ID"].Expression == "" {
			id := detectACLIDField(src)
			if id != "" {
				pair.Overrides["ID"] = ACLOverride{SourceField: id, Expression: "strconv.FormatInt(src." + id + ", 10)"}
			}
		}

		for _, field := range dst.Fields {
			for _, source := range src.Fields {
				if !strings.EqualFold(source.Name, field.Name) {
					continue
				}
				for _, nested := range pairs {
					if len(nested.AdditionalSources) > 0 {
						continue
					}
					if source.Type == "[]*"+nested.Source.Name && field.Type == "[]*"+nested.Target.Name {
						pair.Overrides[field.Name] = ACLOverride{SourceField: source.Name, Expression: fmt.Sprintf("func() []*model.%s { rows := make([]*model.%s, 0, len(src.%s)); for _, row := range src.%s { if row != nil { rows = append(rows, %s(row)) } }; return rows }()", nested.Target.Name, nested.Target.Name, source.Name, source.Name, nested.FuncName)}
					}
				}
			}
		}
		// Flatten checked nested protobuf messages into their scalar model fields.
		if pair.FlattenField != "" && src.FieldMap[pair.FlattenField].Name == "" {
			return "", fmt.Errorf("%s: nested field %s does not exist", pair.FuncName, pair.FlattenField)
		}
		matched := map[string]bool{}
		for _, mapping := range MatchFields(src, dst, nil, policy) {
			matched[mapping.DstField] = true
		}
		for _, field := range dst.Fields {
			if matched[field.Name] || pair.Overrides[field.Name].Expression != "" {
				continue
			}
			var flattened *ACLOverride
			for _, parent := range src.Fields {
				if pair.FlattenField != "" && parent.Name != pair.FlattenField {
					continue
				}
				if !strings.HasPrefix(parent.Type, "*") || strings.ContainsAny(parent.Type, ".[]") {
					continue
				}
				nested := FindStructInDir(filepath.Join(root, pair.Source.Dir), strings.TrimPrefix(parent.Type, "*"))
				for _, child := range nested.Fields {
					if !strings.EqualFold(child.Name, field.Name) || !policy.Compatible(child.Type, field.Type) {
						continue
					}
					if flattened != nil {
						return "", fmt.Errorf("%s: ambiguous nested field %s", pair.FuncName, field.Name)
					}
					conversion := policy.Convert(child, field, "src."+parent.Name)
					override := ACLOverride{SourceField: parent.Name, Expression: fmt.Sprintf("func() %s { var value %s; if src.%s != nil { value = %s }; return value }()", field.Type, field.Type, parent.Name, conversion)}
					flattened = &override
				}
			}
			if flattened != nil {
				pair.Overrides[field.Name] = *flattened
			}
		}
		fn, err := buildACLPair(root, pair, policy, true)
		if err != nil {
			return "", err
		}
		covered := map[string]bool{}
		for _, mapping := range fn.Mappings {
			covered[mapping.DstField] = true
		}
		for index, ref := range pair.AdditionalSources {
			info, err := findACLStruct(root, ref)
			if err != nil {
				return "", err
			}
			argument := fmt.Sprintf("source%d", index+1)
			parameters = append(parameters, argument+" *"+ref.Alias+"."+ref.Name)
			imports = append(imports, fmt.Sprintf("%s %q", ref.Alias, ref.Import))
			sourcePolicy := graphQLACLPolicy(ref.Alias, helpers)
			for _, mapping := range MatchFields(info, dst, nil, sourcePolicy) {
				if covered[mapping.DstField] {
					continue
				}
				conversion := sourcePolicy.Convert(info.FieldMap[mapping.SrcField], dst.FieldMap[mapping.DstField], argument)
				fieldType := aclFieldType(dst.FieldMap[mapping.DstField].Type, pair.Target.Alias)
				mapping.Conversion = fmt.Sprintf("func() %s { var value %s; if %s != nil { value = %s }; return value }()", fieldType, fieldType, argument, conversion)
				fn.Mappings = append(fn.Mappings, mapping)
				covered[mapping.DstField] = true
			}
		}
		for _, field := range dst.Fields {
			if isExportedACLField(field.Name) && !covered[field.Name] {
				return "", fmt.Errorf("%s: uncovered target field %s.%s; align the model or declare its source", pair.FuncName, dst.Name, field.Name)
			}
		}
		fn.AdditionalParams = strings.Join(parameters, ", ")
		fn.NormalizeNil = src.FieldMap["Total"].Name != "" && dst.FieldMap["Total"].Name != ""
		funcs = append(funcs, fn)
	}
	var used strings.Builder
	used.WriteString(collectACLConversions(funcs))
	if strings.Contains(used.String(), "timeutil.") {
		imports = append(imports, `timeutil "github.com/leyramu/lersosa/pkg/utils/time"`)
	}
	if strings.Contains(used.String(), "time.Time") {
		imports = append(imports, `"time"`)
	}
	for _, fn := range funcs {
		used.WriteString(fn.AdditionalParams)
	}
	if strings.Contains(used.String(), "structpb.") {
		imports = append(imports, `structpb "google.golang.org/protobuf/types/known/structpb"`)
	}
	var extra strings.Builder
	if strings.Contains(used.String(), "strconv.") || strings.Contains(used.String(), "formatOptionalID(") || strings.Contains(used.String(), "formatIDs(") {
		imports = append(imports, `"strconv"`)
	}
	if strings.Contains(used.String(), "ptrutil.") {
		imports = append(imports, fmt.Sprintf("%q", PtrUtilImport))
	}
	if strings.Contains(used.String(), "slices.Clone(") {
		imports = append(imports, `"slices"`)
	}
	if strings.Contains(used.String(), "formatIDs(") {
		extra.WriteString(aclFormatIDSSrc)
	}
	if strings.Contains(used.String(), "formatOptionalID(") {
		extra.WriteString(aclFormatOptionalIDSrc)
	}
	names := make([]string, 0, len(helpers))
	for name := range helpers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		extra.WriteString(helpers[name])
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

// aclFieldType qualifies package-local members used as function arguments.
func aclFieldType(value, alias string) string {
	name := strings.TrimLeft(value, "[]*")
	if len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z' && !strings.Contains(name, ".") {
		return strings.Replace(value, name, alias+"."+name, 1)
	}
	return value
}
