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
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// PtrUtilImport 按需注入的共享指针工具包导入
const PtrUtilImport = "github.com/leyramu/lersosa/pkg/utils/ptrutil"

// Config 服务运行共享 convertor 流水线需填写的全部配置
type Config struct {
	BizName                   string
	EntName                   string
	COFieldMappings           map[string]string
	Compositions              []StructComposition
	Policy                    MatchPolicy
	EntityOwner               func(string) string
	EntFileNames              map[string]string
	EntNameForUnderscoredMain bool
	SkipDO                    func(subBizName string) bool
	ScanAllDOs                bool
	QryConditions             bool
	RequireEntDir             bool
	UseAggregateRoots         bool
	EdgeRules                 EntEdgeRules
	FailIfEmpty               bool
}

func (c Config) owner(name string) string {
	if c.EntityOwner == nil {
		return name
	}
	return c.EntityOwner(name)
}

// Generate 运行完整流水线并写出主 _convertor_gen.go
func Generate(cfg Config) {
	cwd, _ := os.Getwd()
	moduleRoot := FindModuleRoot(cwd)
	if moduleRoot == "" {
		log.Fatal("Cannot find go.mod")
	}

	outDir := filepath.Join(moduleRoot, "internal/infrastructure", cfg.BizName, "convertor")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("Failed to create directory %s: %v", outDir, err)
	}

	mainConvertors, mainImports, mainSubBizName, mainExtraCode := GenerateInfraConvertors(cfg, moduleRoot)

	appConvertors, appImports := GenerateAppConvertors(cfg, moduleRoot)
	allConvertors := orderAggregateFirst(append(mainConvertors, appConvertors...))
	if len(allConvertors) == 0 {
		if cfg.FailIfEmpty {
			log.Fatalf("No convertor generated for %s: 缺少 DO/领域实体/Ent 源文件", cfg.BizName)
		}
		return
	}
	allImports := append(mainImports, appImports...)
	if UsesPtrUtil(allConvertors) {
		allImports = append(allImports, PtrUtilImport)
	}
	if UsesJSONHelpers(allConvertors) {
		allImports = append(allImports, "encoding/json")
	}
	if UsesTimeHelpers(allConvertors) || UsesAny(allConvertors, "time.Time") {
		allImports = append(allImports, "time")
	}
	if UsesSlicesClone(allConvertors) {
		allImports = append(allImports, "slices")
	}

	outFileName := cfg.BizName + "_convertor_gen.go"
	if mainSubBizName != "" {
		outFileName = mainSubBizName + "_convertor_gen.go"
	}
	data := InfraData{
		Package:    "convertor",
		Imports:    BuildImports(UniqueImports(allImports)),
		Convertors: allConvertors,
		ExtraCode:  mainExtraCode + BuildExtraCode(allConvertors),
	}
	outFile := filepath.Join(outDir, outFileName)
	content, err := Render(data)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(outFile, content, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Generated:", outFile)
}

// GenerateInfraConvertors 生成 Infrastructure 层 Ent/DO/Domain 三向转换函数
func GenerateInfraConvertors(cfg Config, moduleRoot string) ([]ConvertorFunc, []string, string, string) {
	var mainConvertors []ConvertorFunc
	var mainImports []string
	var mainSubBizName string
	var mainExtraCode string

	bizName := cfg.BizName
	serviceRoot := filepath.Join(moduleRoot, "internal")
	if cfg.RequireEntDir {
		entDir := filepath.Join(serviceRoot, "infrastructure", cfg.owner(bizName), "gatewayimpl/database/ent")
		if _, err := os.Stat(entDir); os.IsNotExist(err) {
			return mainConvertors, mainImports, mainSubBizName, mainExtraCode
		}
	}
	domainModelDir := filepath.Join(serviceRoot, "domain", cfg.owner(bizName), "model")
	if _, err := os.Stat(domainModelDir); os.IsNotExist(err) {
		return mainConvertors, mainImports, mainSubBizName, mainExtraCode
	}
	doDir := filepath.Join(serviceRoot, "infrastructure", cfg.owner(bizName), "gatewayimpl/database/dataobject")
	if _, err := os.Stat(doDir); os.IsNotExist(err) {
		return mainConvertors, mainImports, mainSubBizName, mainExtraCode
	}

	moduleName := ModuleName(moduleRoot)
	entDirRoot := filepath.Join(moduleRoot, "../../..", "pkg/db/ent")
	entImport := filepath.ToSlash(filepath.Join(moduleName, "../../..", "pkg/db/ent"))
	domainImport := filepath.ToSlash(filepath.Join(moduleName, "internal/domain", cfg.owner(bizName), "model"))
	doImport := filepath.ToSlash(filepath.Join(moduleName, "internal/infrastructure", cfg.owner(bizName), "gatewayimpl/database/dataobject"))

	doFiles, _ := os.ReadDir(doDir)
	for _, doFile := range doFiles {
		if doFile.IsDir() {
			continue
		}
		name := doFile.Name()
		if !strings.HasSuffix(name, "_do.go") || strings.Contains(name, "_gen.go") {
			continue
		}
		subBizName := strings.TrimSuffix(name, "_do.go")
		if cfg.SkipDO != nil && cfg.SkipDO(subBizName) {
			continue
		}
		if !cfg.ScanAllDOs && !cfg.matchesMainBiz(bizName, subBizName) {
			continue
		}

		domainEntityFile := filepath.Join(domainModelDir, subBizName+"_entity.go")
		if _, err := os.Stat(domainEntityFile); os.IsNotExist(err) {
			domainEntityFile = filepath.Join(domainModelDir, UnderscoreFree(subBizName)+"_entity.go")
			if _, err := os.Stat(domainEntityFile); os.IsNotExist(err) {
				continue
			}
		}

		absEntEntityFile := findEntEntityFile(cfg, entDirRoot, bizName, subBizName)
		if absEntEntityFile == "" {
			continue
		}

		entStruct := MustParseStruct(absEntEntityFile)
		domainStruct := MustParseStruct(domainEntityFile)
		doStruct := MustParseStruct(filepath.Join(doDir, name))
		aggregateStruct := StructInfo{}
		if cfg.UseAggregateRoots {
			aggregateStruct = FindAggregateRoot(domainModelDir, subBizName)
		}

		var convertors []ConvertorFunc
		imports := []string{entImport, domainImport, doImport}

		if mappings := MatchFields(entStruct, doStruct, nil, cfg.Policy); len(mappings) > 0 {
			convertors = append(convertors, ConvertorFunc{
				FuncName:   fmt.Sprintf("To%sDoFromEnt", PascalCase(subBizName)),
				Comment:    "Ent实体转DO",
				SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(entImport), entStruct.Name),
				DstTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(doImport), doStruct.Name),
				Mappings:   mappings,
			})
		}

		if aggregateStruct.Name != "" {
			if mappings := MatchAggregateFields(domainStruct, doStruct, cfg.Policy, subBizName); len(mappings) > 0 {
				doTypeRef := fmt.Sprintf("%s.%s", ExtractPkgAlias(doImport), doStruct.Name)
				convertors = append(convertors, ConvertorFunc{
					FuncName:   fmt.Sprintf("To%sDo", PascalCase(subBizName)),
					Comment:    "聚合根转DO",
					SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(domainImport), aggregateStruct.Name),
					DstTypeRef: doTypeRef,
					Mappings:   mappings,
					Body:       BuildAggregateToDOBody(doTypeRef, subBizName, mappings),
					Aggregate:  true,
				})
			}
		} else if mappings := MatchFields(domainStruct, doStruct, nil, cfg.Policy); len(mappings) > 0 {
			convertors = append(convertors, ConvertorFunc{
				FuncName:   fmt.Sprintf("To%sDo", PascalCase(subBizName)),
				Comment:    "领域实体转DO",
				SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(domainImport), domainStruct.Name),
				DstTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(doImport), doStruct.Name),
				Mappings:   mappings,
			})
		}

		doToEntityMappings := MatchFields(doStruct, domainStruct, nil, cfg.Policy)
		if aggregateStruct.Name == "" && len(doToEntityMappings) > 0 {
			convertors = append(convertors, ConvertorFunc{
				FuncName:   fmt.Sprintf("To%sE", PascalCase(subBizName)),
				Comment:    "DO转领域实体",
				SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(doImport), doStruct.Name),
				DstTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(domainImport), domainStruct.Name),
				Mappings:   doToEntityMappings,
			})
		}
		if len(convertors) == 0 {
			continue
		}

		mainExtraCode += ApplyEntEdgeMappings(absEntEntityFile, entStruct, doStruct, convertors, cfg.EdgeRules)
		if aggregateStruct.Name != "" && len(doToEntityMappings) > 0 {
			doToAggregate, err := BuildDOToAggregateCode(
				fmt.Sprintf("%s.%s", ExtractPkgAlias(doImport), doStruct.Name),
				fmt.Sprintf("%s.%s", ExtractPkgAlias(domainImport), aggregateStruct.Name),
				fmt.Sprintf("%s.%s", ExtractPkgAlias(domainImport), domainStruct.Name),
				doToEntityMappings,
				aggregateStruct,
				doStruct,
				subBizName,
			)
			if err != nil {
				log.Fatalf("convertor %s DO转聚合根: %v", cfg.BizName, err)
			}
			convertors = append(convertors, doToAggregate)
		}
		mainConvertors = append(mainConvertors, convertors...)
		mainImports = append(mainImports, imports...)
		switch {
		case subBizName == bizName || UnderscoreFree(subBizName) == bizName:
			mainSubBizName = subBizName
		case cfg.owner(subBizName) == bizName:
			mainSubBizName = bizName
		case mainSubBizName == "":
			mainSubBizName = subBizName
		}
	}

	return mainConvertors, mainImports, mainSubBizName, mainExtraCode
}

// orderAggregateFirst 把聚合根转换排在产物最前 普通转换与辅助函数依次居后
func orderAggregateFirst(convertors []ConvertorFunc) []ConvertorFunc {
	ordered := make([]ConvertorFunc, 0, len(convertors))
	for _, convertor := range convertors {
		if convertor.Aggregate {
			ordered = append(ordered, convertor)
		}
	}
	for _, convertor := range convertors {
		if !convertor.Aggregate {
			ordered = append(ordered, convertor)
		}
	}
	return ordered
}

// matchesMainBiz 判断 DO 是否属于主业务
func (c Config) matchesMainBiz(bizName, subBizName string) bool {
	return subBizName == bizName || UnderscoreFree(subBizName) == bizName || c.owner(subBizName) == bizName
}

// findEntEntityFile 解析 DO 对应的 Ent 实体文件
func findEntEntityFile(cfg Config, entDirRoot, bizName, subBizName string) string {
	var candidates []string
	if name := cfg.EntFileNames[subBizName]; name != "" {
		candidates = append(candidates, name+".go")
	}
	isMain := subBizName == bizName ||
		(cfg.EntNameForUnderscoredMain && UnderscoreFree(subBizName) == bizName)
	if cfg.EntName != "" && isMain {
		candidates = append(candidates, cfg.EntName+".go")
	}
	candidates = append(candidates, subBizName+".go", UnderscoreFree(subBizName)+".go")
	for _, candidate := range candidates {
		path := filepath.Join(entDirRoot, candidate)
		if _, err := os.Stat(path); err == nil {
			abs, _ := filepath.Abs(path)
			return abs
		}
	}
	return ""
}

// commandPrimaryID 优先读取 Ent 原生 FieldID 元数据，不从业务目录名猜测数据库主键。
func commandPrimaryID(cfg Config, moduleRoot, subBiz string) string {
	fallback := PascalCase(cfg.BizName) + "ID"
	entity := findEntEntityFile(cfg, filepath.Join(moduleRoot, "../../..", "pkg/db/ent"), cfg.BizName, subBiz)
	if entity == "" {
		return fallback
	}
	name := strings.TrimSuffix(filepath.Base(entity), ".go")
	path := filepath.Join(filepath.Dir(entity), name, name+".go")
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if os.IsNotExist(err) {
		return fallback
	}
	if err != nil {
		log.Fatalf("parse Ent primary key metadata: %v", err)
	}
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		for _, spec := range group.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if len(value.Names) != 1 || value.Names[0].Name != "FieldID" || len(value.Values) != 1 {
				continue
			}
			literal, ok := value.Values[0].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				continue
			}
			column, err := strconv.Unquote(literal.Value)
			if err == nil {
				return strings.ReplaceAll(column, "_", "")
			}
		}
	}
	return fallback
}

// GenerateAppConvertors 生成 Application 层命令转聚合根或实体以及 DO 转 CO 转换函数
func GenerateAppConvertors(cfg Config, moduleRoot string) ([]ConvertorFunc, []string) {
	convertors, imports, err := generateAggregateCommands(cfg, moduleRoot)
	if err != nil {
		log.Fatal(err)
	}
	aggregateCommandsGenerated := len(convertors) > 0
	compositions, compositionImports, err := GenerateCompositions(cfg, moduleRoot)
	if err != nil {
		log.Fatal(err)
	}
	convertors = append(convertors, compositions...)
	imports = append(imports, compositionImports...)
	composedNames := map[string]bool{}
	for _, composition := range compositions {
		composedNames[composition.FuncName] = true
	}

	bizName := cfg.BizName
	serviceRoot := filepath.Join(moduleRoot, "internal")
	dtoDir := filepath.Join(serviceRoot, "adapter", bizName, "dto")
	if _, err := os.Stat(dtoDir); os.IsNotExist(err) {
		return convertors, imports
	}
	doDir := filepath.Join(serviceRoot, "infrastructure", cfg.owner(bizName), "gatewayimpl/database/dataobject")
	doFile := FindMainDOFile(doDir, bizName)
	if doFile == "" {
		return convertors, imports
	}
	subBiz := strings.TrimSuffix(filepath.Base(doFile), "_do.go")
	domainEntityFile := filepath.Join(serviceRoot, "domain", cfg.owner(bizName), "model", subBiz+"_entity.go")
	if _, err := os.Stat(domainEntityFile); os.IsNotExist(err) {
		domainEntityFile = filepath.Join(serviceRoot, "domain", cfg.owner(bizName), "model", UnderscoreFree(subBiz)+"_entity.go")
		if _, err := os.Stat(domainEntityFile); os.IsNotExist(err) {
			return convertors, imports
		}
	}

	moduleName := ModuleName(moduleRoot)
	domainImport := filepath.ToSlash(filepath.Join(moduleName, "internal/domain", cfg.owner(bizName), "model"))
	doImport := filepath.ToSlash(filepath.Join(moduleName, "internal/infrastructure", cfg.owner(bizName), "gatewayimpl/database/dataobject"))

	domainStruct := MustParseStruct(domainEntityFile)
	doStruct := MustParseStruct(doFile)
	cmdPolicy := commandPolicy(cfg.Policy, commandPrimaryID(cfg, moduleRoot, subBiz))
	aggregateStruct := FindAggregateRoot(filepath.Dir(domainEntityFile), subBiz)
	if aggregateStruct.Name == "" {
		aggregateStruct = FindAggregateRoot(filepath.Dir(domainEntityFile), bizName)
	}
	publicAggregate := aggregateStruct.Name != ""
	for _, field := range aggregateStruct.Fields {
		if !ast.IsExported(field.Name) {
			publicAggregate = false
			break
		}
	}
	domainImportRef := fmt.Sprintf("%s.%s", ExtractPkgAlias(domainImport), domainStruct.Name)

	dtoFileInfos, _ := os.ReadDir(dtoDir)
	for _, dtoInfo := range dtoFileInfos {
		if aggregateCommandsGenerated || publicAggregate {
			continue
		}
		if dtoInfo.IsDir() {
			continue
		}
		name := dtoInfo.Name()
		if !strings.HasSuffix(name, "_cmd.go") || strings.Contains(name, "_gen.go") {
			continue
		}

		cmdStruct := MustParseStruct(filepath.Join(dtoDir, name))
		mappings := MatchFields(cmdStruct, domainStruct, nil, cmdPolicy)
		if !IsAggregateWriteView(mappings) && statedRelationCount(aggregateStruct, cmdStruct, PascalCase(subBiz)) == 0 {
			if len(mappings) > 0 {
				fmt.Printf("skip %s: 命令只携带行指针, 不构成聚合写视图\n", cmdStruct.Name)
			}
			continue
		}

		cmdImport := filepath.ToSlash(filepath.Join(moduleName, "internal/adapter", bizName, "dto"))
		imports = append(imports, cmdImport, domainImport)
		if aggregateStruct.Name != "" {
			aggregateTypeRef := fmt.Sprintf("%s.%s", ExtractPkgAlias(domainImport), aggregateStruct.Name)
			body, err := BuildCmdToAggregateBody(
				aggregateTypeRef,
				domainImportRef,
				mappings,
				aggregateStruct,
				cmdStruct,
				subBiz,
			)
			if err != nil {
				log.Fatalf("convertor %s %s 转聚合根: %v", bizName, cmdStruct.Name, err)
			}
			convertors = append(convertors, ConvertorFunc{
				FuncName:   fmt.Sprintf("To%sFrom%s", aggregateStruct.Name, cmdStruct.Name),
				Comment:    fmt.Sprintf("%s转聚合根", cmdStruct.Name),
				SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(cmdImport), cmdStruct.Name),
				DstTypeRef: aggregateTypeRef,
				Body:       body,
				Aggregate:  true,
			})
			continue
		}
		convertors = append(convertors, ConvertorFunc{
			FuncName:   fmt.Sprintf("To%sFrom%s", domainStruct.Name, cmdStruct.Name),
			Comment:    fmt.Sprintf("%s转领域实体", cmdStruct.Name),
			SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(cmdImport), cmdStruct.Name),
			DstTypeRef: domainImportRef,
			Mappings:   mappings,
		})
	}

	coDir := filepath.Join(dtoDir, "co")
	coFiles, _ := os.ReadDir(coDir)
	for _, coInfo := range coFiles {
		name := coInfo.Name()
		if coInfo.IsDir() || !strings.HasSuffix(name, "_co.go") || strings.Contains(name, "_gen.go") {
			continue
		}
		extractedBiz := strings.TrimSuffix(name, "_co.go")
		if extractedBiz != bizName && UnderscoreFree(extractedBiz) != bizName {
			continue
		}

		coImport := filepath.ToSlash(filepath.Join(moduleName, "internal/adapter", bizName, "dto", "co"))
		doFiles := []string{doFile}
		if cfg.ScanAllDOs {
			doFiles, _ = filepath.Glob(filepath.Join(doDir, "*_do.go"))
		}
		for _, path := range doFiles {
			currentDO := MustParseStruct(path)
			entityName := strings.TrimSuffix(strings.TrimPrefix(currentDO.Name, "Gen"), "Do")
			if !cfg.ScanAllDOs {
				entityName = PascalCase(bizName)
			}
			for _, coStruct := range MustParseAllStructs(filepath.Join(coDir, name)) {
				funcName := fmt.Sprintf("To%sFromDO", coStruct.Name)
				if composedNames[funcName] {
					continue
				}
				view := strings.TrimSuffix(coStruct.Name, "Co")
				matches := strings.EqualFold(view, entityName)
				if !matches {
					for _, suffix := range []string{"Page", "Get", "List", "Data", "Detail"} {
						if strings.EqualFold(view, entityName+suffix) {
							matches = true
							break
						}
					}
				}
				if !matches {
					continue
				}
				mappings := MatchFields(currentDO, coStruct, cfg.COFieldMappings, cfg.Policy)
				if len(mappings) == 0 {
					continue
				}
				imports = append(imports, coImport, doImport)
				convertors = append(convertors, ConvertorFunc{
					FuncName:   funcName,
					Comment:    fmt.Sprintf("DO转%s", coStruct.Name),
					SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(doImport), currentDO.Name),
					DstTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(coImport), coStruct.Name),
					Mappings:   mappings,
				})
			}
		}
	}

	if cfg.QryConditions {
		qryConvertors, qryImports := GenerateQryConditions(cfg, moduleRoot, dtoDir, doImport, doStruct)
		convertors = append(convertors, qryConvertors...)
		imports = append(imports, qryImports...)
	}

	return convertors, imports
}

// GenerateQryConditions 生成查询对象到 DO 条件的转换 供查询执行器把查询契约交给 mapper
func GenerateQryConditions(cfg Config, moduleRoot, dtoDir, doImport string, doStruct StructInfo) ([]ConvertorFunc, []string) {
	files, _ := os.ReadDir(dtoDir)
	dtoImport := filepath.ToSlash(filepath.Join(ModuleName(moduleRoot), "internal/adapter", cfg.BizName, "dto"))
	var convertors []ConvertorFunc
	var imports []string
	for _, file := range files {
		name := file.Name()
		if file.IsDir() || !strings.HasSuffix(name, "_qry.go") || strings.Contains(name, "_gen.go") {
			continue
		}
		for _, qryStruct := range MustParseAllStructs(filepath.Join(dtoDir, name)) {
			mappings := MatchFields(qryStruct, doStruct, nil, cfg.Policy)
			if len(mappings) == 0 {
				continue
			}
			convertors = append(convertors, ConvertorFunc{
				FuncName:   fmt.Sprintf("To%sFrom%s", doStruct.Name, qryStruct.Name),
				Comment:    fmt.Sprintf("%s转DO查询条件", qryStruct.Name),
				SrcTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(dtoImport), qryStruct.Name),
				DstTypeRef: fmt.Sprintf("%s.%s", ExtractPkgAlias(doImport), doStruct.Name),
				Mappings:   mappings,
			})
			imports = append(imports, dtoImport, doImport)
		}
	}
	return convertors, imports
}

// FindMainDOFile 定位主业务 DO 文件
func FindMainDOFile(doDir, bizName string) string {
	candidateFile := filepath.Join(doDir, bizName+"_do.go")
	if _, err := os.Stat(candidateFile); err == nil {
		return candidateFile
	}
	files, _ := os.ReadDir(doDir)
	prefixed := ""
	ambiguous := false
	for _, f := range files {
		name := f.Name()
		if f.IsDir() || !strings.HasSuffix(name, "_do.go") || strings.Contains(name, "_gen.go") {
			continue
		}
		extractedBiz := strings.TrimSuffix(name, "_do.go")
		if extractedBiz == bizName || UnderscoreFree(extractedBiz) == bizName {
			return filepath.Join(doDir, name)
		}
		if strings.HasSuffix(extractedBiz, "_"+bizName) {
			if prefixed != "" {
				ambiguous = true
			}
			prefixed = filepath.Join(doDir, name)
		}
	}
	if !ambiguous {
		return prefixed
	}
	return ""
}
