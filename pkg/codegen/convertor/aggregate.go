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
	"strings"
)

// FindAggregateRoot 定位并返回存在的聚合根结构
func FindAggregateRoot(domainModelDir, subBizName string) StructInfo {
	candidates := []string{
		filepath.Join(domainModelDir, subBizName+"_aggregate.go"),
		filepath.Join(domainModelDir, UnderscoreFree(subBizName)+"_aggregate.go"),
	}
	expectedName := PascalCase(subBizName) + "A"
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err != nil {
			continue
		}
		if info := findAggregateModel(domainModelDir, expectedName); info.Name != "" {
			return info
		}
	}
	return StructInfo{}
}

// aggregateWriteViewMinColumns 聚合写视图所需最少业务列数
const aggregateWriteViewMinColumns = 2

// IsAggregateWriteView 判断命令字段是否足以整体构造聚合
func IsAggregateWriteView(mappings []Mapping) bool {
	columns := 0
	for _, mapping := range mappings {
		switch mapping.DstField {
		case "CreateDept", "CreateBy", "CreateTime", "UpdateBy", "UpdateTime", "Remark":
			continue
		}
		if !isIdentityReference(mapping.SrcField) {
			columns++
		}
	}
	return columns >= aggregateWriteViewMinColumns
}

// isIdentityReference 判断字段名是否只表达行指针而不携带业务属性
func isIdentityReference(name string) bool {
	return name == "ID" || strings.HasSuffix(name, "ID") || strings.HasSuffix(name, "Id")
}

// MatchAggregateFields 经聚合根访问器映射实体到 DO
func MatchAggregateFields(entityStruct, doStruct StructInfo, policy MatchPolicy, subBizName string) []Mapping {
	varName := LowerFirst(PascalCase(subBizName))
	mappings := MatchFields(entityStruct, doStruct, nil, policy)
	for index := range mappings {
		mappings[index].Conversion = strings.ReplaceAll(mappings[index].Conversion, "src.", varName+".")
	}
	return mappings
}

// BuildAggregateToDOBody 渲染聚合根转 DO 函数体并解包实体
func BuildAggregateToDOBody(dstTypeRef, subBizName string, mappings []Mapping) string {
	varName := LowerFirst(PascalCase(subBizName))
	accessor := PascalCase(subBizName)
	var body strings.Builder
	body.WriteString("\tif src == nil {\n")
	body.WriteString("\t\treturn nil\n")
	body.WriteString("\t}\n")
	body.WriteString("\t" + varName + " := src." + accessor + "()\n")
	body.WriteString("\tif " + varName + " == nil {\n")
	body.WriteString("\t\treturn nil\n")
	body.WriteString("\t}\n")
	body.WriteString("\treturn &" + dstTypeRef + "{\n")
	for _, mapping := range mappings {
		body.WriteString("\t\t" + mapping.DstField + ": " + mapping.Conversion + ",\n")
	}
	body.WriteString("\t}\n")
	return body.String()
}

// BuildDOToAggregateCode 渲染 DO 转聚合根一次性构造
func BuildDOToAggregateCode(doTypeRef, aggregateTypeRef, entityTypeRef string, entityMappings []Mapping, aggregateStruct, doStruct StructInfo, subBizName string) (ConvertorFunc, error) {
	valueArgs, err := relationValueArgs(aggregateStruct, doStruct, aggregateTypeRef, PascalCase(subBizName))
	if err != nil {
		return ConvertorFunc{}, err
	}
	call, err := aggregateConstructorCall(
		aggregateTypeRef,
		structLiteral(entityTypeRef, entityMappings),
		aggregateStruct,
		valueArgs,
	)
	if err != nil {
		return ConvertorFunc{}, err
	}
	aggregateName := aggregateShortName(aggregateTypeRef)
	return ConvertorFunc{
		FuncName:   fmt.Sprintf("To%s", aggregateName),
		Comment:    "DO转聚合根",
		SrcTypeRef: doTypeRef,
		DstTypeRef: aggregateTypeRef,
		Body:       nilGuardBody(call),
		Aggregate:  true,
	}, nil
}

// BuildCmdToAggregateBody 渲染命令转聚合根一次性构造体
func BuildCmdToAggregateBody(aggregateTypeRef, entityTypeRef string, entityMappings []Mapping, aggregateStruct, cmdStruct StructInfo, subBizName string) (string, error) {
	valueArgs, err := relationValueArgs(aggregateStruct, cmdStruct, aggregateTypeRef, PascalCase(subBizName))
	if err != nil {
		return "", err
	}
	call, err := aggregateConstructorCall(
		aggregateTypeRef,
		structLiteral(entityTypeRef, entityMappings),
		aggregateStruct,
		valueArgs,
	)
	if err != nil {
		return "", err
	}
	return nilGuardBody(call), nil
}

// nilGuardBody 渲染先判空再一次性构造的函数体
func nilGuardBody(call string) string {
	return "\tif src == nil {\n\t\treturn nil\n\t}\n\treturn " + strings.TrimSuffix(call, "\n")
}

// aggregateConstructorCall 按聚合成员声明顺序渲染一次性构造
func aggregateConstructorCall(aggregateTypeRef, entityArg string, aggregateStruct StructInfo, valueArgs []string) (string, error) {
	aggregateName := aggregateShortName(aggregateTypeRef)
	args := make([]string, 0, len(aggregateStruct.Fields))
	valueIndex := 0
	for _, field := range aggregateStruct.Fields {
		typeName := NormalizeType(field.Type)
		switch {
		case strings.HasSuffix(typeName, "V"):
			if valueIndex >= len(valueArgs) {
				return "", fmt.Errorf("聚合 %s 的值对象成员 %s 没有对应装配参数", aggregateName, field.Name)
			}
			args = append(args, valueArgs[valueIndex])
			valueIndex++
		case strings.HasPrefix(strings.TrimSpace(field.Type), "*"):
			args = append(args, entityArg)
		default:
			return "", fmt.Errorf("聚合 %s 成员 %s 的类型 %s 无法装配", aggregateName, field.Name, field.Type)
		}
	}
	if len(args) == 0 {
		return "", fmt.Errorf("聚合 %s 没有可装配成员", aggregateName)
	}
	return fmt.Sprintf("%s.New%s(%s)\n", aggregateAlias(aggregateTypeRef), aggregateName, strings.Join(args, ", ")), nil
}

// relationValueArgs 按参照结构的关系 ID 字段装配聚合值对象
// 未命中的值关系落为零值 XxxV{} 未表态占位 指针值对象(State/RAGContext 等瞬态)一律落 nil
// 允许命令只表态其触碰的部分关系(assign/cancel 语义) 不再因部分命中而报错
func relationValueArgs(aggregateStruct, refStruct StructInfo, aggregateTypeRef, bizPrefix string) ([]string, error) {
	args := make([]string, 0, len(aggregateStruct.Fields))
	for _, field := range aggregateStruct.Fields {
		typeName := NormalizeType(field.Type)
		if !strings.HasSuffix(typeName, "V") {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(field.Type), "*") {
			args = append(args, "nil")
			continue
		}
		if candidate := matchedReferenceField(refStruct, typeName, bizPrefix); candidate != "" {
			args = append(args, fmt.Sprintf("%s.New%s(src.%s)", aggregateAlias(aggregateTypeRef), typeName, candidate))
			continue
		}
		args = append(args, fmt.Sprintf("%s.%s{}", aggregateAlias(aggregateTypeRef), typeName))
	}
	return args, nil
}

// statedRelationCount 统计参照结构按命名约定命中的非指针值关系数量 用于放行只携带关系的关系型命令
func statedRelationCount(aggregateStruct, refStruct StructInfo, bizPrefix string) int {
	count := 0
	for _, field := range aggregateStruct.Fields {
		typeName := NormalizeType(field.Type)
		if !strings.HasSuffix(typeName, "V") || strings.HasPrefix(strings.TrimSpace(field.Type), "*") {
			continue
		}
		if matchedReferenceField(refStruct, typeName, bizPrefix) != "" {
			count++
		}
	}
	return count
}

// matchedReferenceField 返回参照结构上该值对象的关系 ID 字段名
func matchedReferenceField(refStruct StructInfo, typeName, bizPrefix string) string {
	for _, candidate := range referenceFieldNames(typeName, bizPrefix) {
		if hasInt64SliceField(refStruct, candidate) {
			return candidate
		}
	}
	return ""
}

// referenceFieldNames 给出值对象对应的关系 ID 字段候选名
func referenceFieldNames(typeName, bizPrefix string) []string {
	relation := strings.TrimSuffix(strings.TrimPrefix(typeName, bizPrefix), "V")
	return []string{relation + "IDs", bizPrefix + relation + "s"}
}

// hasInt64SliceField 报告结构上是否存在名为 name 的 []int64 字段
func hasInt64SliceField(info StructInfo, name string) bool {
	for _, field := range info.Fields {
		if field.Name == name && NormalizeType(field.Type) == "[]int64" {
			return true
		}
	}
	return false
}

// structLiteral 渲染实体字面量入参
func structLiteral(typeRef string, mappings []Mapping) string {
	var literal strings.Builder
	literal.WriteString("&" + typeRef + "{\n")
	for _, mapping := range mappings {
		literal.WriteString("\t\t" + mapping.DstField + ": " + mapping.Conversion + ",\n")
	}
	literal.WriteString("\t}")
	return literal.String()
}

func aggregateAlias(typeRef string) string {
	return typeRef[:strings.LastIndex(typeRef, ".")]
}

func aggregateShortName(typeRef string) string {
	return strings.TrimPrefix(typeRef[strings.LastIndex(typeRef, ".")+1:], "*")
}
