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

package service_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResourceKeepsEmptyDomainEventEntrypoints(t *testing.T) {
	for _, path := range []string{
		"internal/adapter/oss/event/oss_event_subscriber.go",
		"internal/adapter/ossconfig/event/oss_config_event_subscriber.go",
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("domain event entry must remain even without handlers: %s: %v", path, err)
		}
	}
	for path, markers := range map[string][]string{
		"cmd/server/wire_gen.go":                             {"NewOssConfigEventSubscriber"},
		"internal/adapter/adapter.go":                        {"ossConfigEvent.NewOssConfigEventSubscriber"},
		"internal/server/event/registrar/event_registrar.go": {"*ossConfigEvent.OssConfigEventSubscriber", "r.OssConfig"},
	} {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range markers {
			if !strings.Contains(string(content), marker) {
				t.Errorf("%s is missing event startup wiring %s", path, marker)
			}
		}
	}
}

func TestResourceDomainAbilitiesDoNotExposeQueries(t *testing.T) {
	root := "internal/domain"
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Base(filepath.Dir(path)) != "ability" || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		source := string(content)
		for _, marker := range []string{"func (", "Exists", "Get", "List", "Page", "Find", "Search", "Query"} {
			if marker == "func (" {
				continue
			}
			if strings.Contains(source, marker) {
				t.Fatalf("%s exposes query marker %q", filepath.ToSlash(path), marker)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan domain abilities: %v", err)
	}
}

func TestMappersDoNotExposePageOrDatabasePagination(t *testing.T) {
	root := "internal/infrastructure"
	targets := []string{
		filepath.Join(root, "oss", "gatewayimpl", "database", "oss_mapper.go"),
		filepath.Join(root, "ossconfig", "gatewayimpl", "database", "oss_config_mapper.go"),
	}
	for _, target := range targets {
		t.Run(filepath.ToSlash(target), func(t *testing.T) {
			content, err := os.ReadFile(target)
			if err != nil {
				t.Fatalf("read %s: %v", target, err)
			}
			source := string(content)
			forbidden := []string{
				"func (mapper *",
				") Page(",
				".Offset(",
				".Limit(",
			}
			if strings.Contains(source, "Page(") {
				t.Fatalf("%s mapper must not expose Page methods", target)
			}
			for _, marker := range forbidden[2:] {
				if strings.Contains(source, marker) {
					t.Fatalf("%s mapper must not perform database pagination marker %q", target, marker)
				}
			}
		})
	}
}

func TestResourceBusinessLayersDoNotCreateWatermillInfrastructure(t *testing.T) {
	roots := []string{
		"internal/application",
		"internal/domain",
	}
	forbidden := []string{
		"message.NewRouter(",
		"gochannel.NewGoChannel(",
		"forwarder.NewForwarder(",
		"watermillsql.NewPublisher(",
		"watermillsql.NewEvent(",
	}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			source := string(content)
			for _, marker := range forbidden {
				if strings.Contains(source, marker) {
					t.Fatalf("%s business layer must not create Watermill infrastructure marker %q", filepath.ToSlash(path), marker)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("scan %s: %v", root, err)
		}
	}
}

// executorslot 标识 application 层一个执行器槽位：领域、CQRS 种类与动词前缀。
type executorSlot struct {
	domain string
	kind   string
	stem   string
}

// executorDTOTypeName 把文件名 stem 转成 DTO 类型名，如 get_profile_user → GetProfileUser。
func executorDTOTypeName(stem string) string {
	parts := strings.Split(stem, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

func TestResourceDTOObjectsMapToSingleExecutors(t *testing.T) {
	dtoSlots := make(map[executorSlot]string)
	executorSlots := make(map[executorSlot]string)

	if err := filepath.WalkDir("internal/adapter", func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if filepath.Base(filepath.Dir(path)) != "dto" {
			return nil
		}
		name := filepath.Base(path)
		kind := ""
		switch {
		case strings.HasSuffix(name, "_cmd.go"):
			kind = "cmd"
		case strings.HasSuffix(name, "_qry.go"):
			kind = "qry"
		default:
			return nil
		}
		domain := filepath.Base(filepath.Dir(filepath.Dir(path)))
		dtoSlots[executorSlot{domain, kind, strings.TrimSuffix(name, "_"+kind+".go")}] = filepath.ToSlash(path)
		return nil
	}); err != nil {
		t.Fatalf("scan dto packages: %v", err)
	}

	if err := filepath.WalkDir("internal/application", func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		name := filepath.Base(path)
		kind, domain := "", ""
		switch {
		case strings.HasSuffix(name, "_cmd_exe.go"):
			if filepath.Base(filepath.Dir(path)) != "command" {
				return nil
			}
			kind = "cmd"
			domain = filepath.Base(filepath.Dir(filepath.Dir(path)))
		case strings.HasSuffix(name, "_qry_exe.go"):
			switch filepath.Base(filepath.Dir(path)) {
			case "query":
				kind = "qry"
				domain = filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path))))
			case "command":
				kind = "qry"
				domain = filepath.Base(filepath.Dir(filepath.Dir(path)))
			default:
				return nil
			}
		default:
			return nil
		}
		stem := strings.TrimSuffix(strings.TrimSuffix(name, "_exe.go"), "_"+kind)
		executorSlots[executorSlot{domain, kind, stem}] = filepath.ToSlash(path)
		return nil
	}); err != nil {
		t.Fatalf("scan executors: %v", err)
	}

	for slot, path := range dtoSlots {
		if _, ok := executorSlots[slot]; !ok {
			t.Errorf("架构违规：DTO %s 没有对应的执行器（领域 %s，种类 %s）", path, slot.domain, slot.kind)
		}
	}
	for slot, path := range executorSlots {
		if _, ok := dtoSlots[slot]; !ok {
			t.Errorf("架构违规：执行器 %s 没有对应的 DTO（领域 %s，种类 %s，动词 %s）", path, slot.domain, slot.kind, slot.stem)
		}
	}

	suffixes := map[string]string{"cmd": "Cmd", "qry": "Qry"}
	consumers := make(map[string][]string)
	for slot, path := range executorSlots {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Errorf("解析 %s 失败：%v", path, err)
			continue
		}
		want := executorDTOTypeName(slot.stem) + suffixes[slot.kind]
		methods := 0
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name == nil || fn.Type.Params == nil {
				continue
			}
			switch fn.Name.Name {
			case "Execute", "ExecuteVoid", "ExecuteStream":
			default:
				continue
			}
			methods++
			found := make([]string, 0, 1)
			for _, field := range fn.Type.Params.List {
				star, ok := field.Type.(*ast.StarExpr)
				if !ok {
					continue
				}
				selector, ok := star.X.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				pkg, ok := selector.X.(*ast.Ident)
				if !ok || pkg.Name != "dto" {
					continue
				}
				found = append(found, selector.Sel.Name)
			}
			if len(found) != 1 || found[0] != want {
				t.Errorf("架构违规：%s 的 %s 参数必须是唯一的 *dto.%s，实际为 %v", path, fn.Name.Name, want, found)
				continue
			}
			key := slot.domain + "|" + found[0]
			recorded := false
			for _, seen := range consumers[key] {
				if seen == path {
					recorded = true
					break
				}
			}
			if !recorded {
				consumers[key] = append(consumers[key], path)
			}
		}
		if methods == 0 {
			t.Errorf("架构违规：%s 缺少 Execute/ExecuteVoid/ExecuteStream 方法", path)
		}
	}
	for key, paths := range consumers {
		if len(paths) > 1 {
			t.Errorf("架构违规：DTO %s 被多个执行器消费：%v", strings.SplitN(key, "|", 2)[1], paths)
		}
	}
}
