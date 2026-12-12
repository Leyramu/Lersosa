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
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leyramu/lersosa/pkg/log"
)

func projectEngine() *Engine {
	logger := log.NewStdLogger(io.Discard)
	return NewEngine(NewTemplateRenderer(logger), NewArtifactWriter(logger), logger)
}

func TestProjectBooleanSnapshotKeys(t *testing.T) {
	for name, value := range map[string]any{"usage": FieldUsage{}, "page": PageField{}} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		keys := []string{"is_enabled", "is_required"}
		if name == "page" {
			keys = []string{"is_visible", "is_readonly", "is_required"}
		}
		for _, key := range keys {
			if got, exists := fields[key]; !exists || got != false {
				t.Errorf("%s.%s must preserve false in the generation snapshot: %s", name, key, data)
			}
			if _, exists := fields[strings.TrimPrefix(key, "is_")]; exists {
				t.Errorf("%s contains a legacy boolean key: %s", name, data)
			}
		}
	}
}

// TestPortableGeneratedSourcesCompile 使用仓库已有工具链验证真实 TypeScript/Rust 编译。
func TestPortableGeneratedSourcesCompile(t *testing.T) {
	if os.Getenv("LERSOSA_VALIDATE_PORTABLE_GENERATION") != "1" {
		t.Skip("set LERSOSA_VALIDATE_PORTABLE_GENERATION=1 for installed compiler checks")
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range [][2]string{{"typescript", "react"}, {"rust", "axum"}} {
		t.Run(target[0], func(t *testing.T) {
			p := sampleProject(target[0], target[1])
			features := []string{"frontend_api", "frontend_page"}
			if target[0] == "rust" {
				features = []string{"rust_model", "rust_handler"}
			}
			for _, code := range features {
				p.Features = append(p.Features, Feature{FeatureCode: code, IsEnabled: true})
			}
			files, err := projectEngine().PreviewProject(context.Background(), p)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			writer := NewArtifactWriter(log.NewStdLogger(io.Discard))
			if _, err := writer.Write(context.Background(), dir, files); err != nil {
				t.Fatal(err)
			}
			var cmd *exec.Cmd
			if target[0] == "typescript" {
				modules := filepath.Join(root, "ui", "node_modules")
				config := map[string]any{"compilerOptions": map[string]any{"strict": true, "noEmit": true, "skipLibCheck": true, "target": "ES2022", "module": "ESNext", "moduleResolution": "bundler", "jsx": "react-jsx", "types": []string{"react"}, "typeRoots": []string{filepath.Join(modules, "@types")}, "paths": map[string][]string{"react": {filepath.Join(modules, "@types", "react", "index.d.ts")}, "react/*": {filepath.Join(modules, "@types", "react", "*.d.ts")}}}, "include": []string{"src/**/*"}}
				body, _ := json.Marshal(config)
				if err := os.WriteFile(filepath.Join(dir, "tsconfig.json"), body, 0o600); err != nil {
					t.Fatal(err)
				}
				cmd = exec.Command("node", filepath.Join(modules, "typescript", "bin", "tsc"), "-p", filepath.Join(dir, "tsconfig.json"))
			} else {
				manifest := "[package]\nname = \"generated-render-test\"\nversion = \"0.1.0\"\nedition = \"2021\"\n[dependencies]\nserde = { version = \"=1.0.228\", features = [\"derive\"] }\nserde_json = \"=1.0.149\"\naxum = { version = \"=0.8.8\", default-features = false, features = [\"json\"] }\n"
				if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(manifest), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "src", "lib.rs"), []byte("pub mod notice { pub mod model; pub mod handler; }"), 0o600); err != nil {
					t.Fatal(err)
				}
				cmd = exec.Command("cargo", "check", "--offline", "--manifest-path", filepath.Join(dir, "Cargo.toml"))
				cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(dir, "target"))
			}
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("generated %s compilation: %v\n%s", target[0], err, output)
			}
		})
	}
}

func sampleProject(language, framework string) Project {
	return Project{
		Table:  TableMetadata{ID: 1, TableName: "notice", SchemaName: "public", Columns: []PhysicalColumn{{ID: 11, ColumnName: "id", DBType: "bigint", IsPrimaryKey: true}, {ID: 12, ColumnName: "password", DBType: "varchar"}}},
		Target: TargetConfig{ID: 2, TableID: 1, Language: language, Framework: framework},
		Domain: DomainMapping{TargetID: 2, EntityName: "Notice", EntityVar: "notice", DomainName: "notice", ResourceName: "notice", ServiceName: "system", PackagePath: "github.com/leyramu/lersosa/app/system/service", APIPackage: "github.com/leyramu/lersosa/api/system/service", ProtoPackage: "system.service.notice.v1"},
		Fields: []FieldMapping{{ID: 21, TargetID: 2, ColumnID: 11, FieldName: "ID", SerializationName: "id"}, {ID: 22, TargetID: 2, ColumnID: 12, FieldName: "Password", SerializationName: "password", Options: map[string]any{"sensitive": true}}},
	}
}

func TestProjectTargetsAndSensitiveResponses(t *testing.T) {
	for _, target := range [][2]string{{"go", "kratos"}, {"typescript", "react"}, {"rust", "axum"}} {
		t.Run(target[0], func(t *testing.T) {
			p := sampleProject(target[0], target[1])
			feature := map[string]string{"go": "domain_entity", "typescript": "frontend_api", "rust": "rust_model"}[target[0]]
			p.Features = []Feature{{FeatureCode: feature, IsEnabled: true}}
			files, err := projectEngine().PreviewProject(context.Background(), p)
			if err != nil || len(files) == 0 {
				t.Fatalf("files=%v err=%v", files, err)
			}
			if target[0] != "go" {
				for path, body := range files {
					if strings.Contains(body, "password") {
						t.Fatalf("sensitive response in %s", path)
					}
				}
			}
		})
	}
}

func TestProtoUsesConsecutiveSchemaOrderNumbers(t *testing.T) {
	p := sampleProject("go", "kratos")
	p.Features = []Feature{{FeatureCode: "proto", IsEnabled: true}}
	p.Fields[0].Usages = []FieldUsage{
		{UsageContext: "response", IsEnabled: true, Options: map[string]any{"proto_number": 7}},
		{UsageContext: "update_request", IsEnabled: true, Options: map[string]any{"proto_number": 9}},
		{UsageContext: "get_request", IsEnabled: true, Options: map[string]any{"proto_number": 4}},
	}
	files, err := projectEngine().PreviewProject(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	root := "api/system/service/notice/v1/proto/"
	for name, number := range map[string]string{"notice_type.proto": "1", "notice_modify.proto": "1", "notice_get.proto": "1"} {
		if !strings.Contains(files[root+name], "int64 id = "+number+";") {
			t.Fatal(files[root+name])
		}
	}
	for _, body := range files {
		if strings.Contains(body, "password") {
			t.Fatal(body)
		}
	}
	p.Fields[0].Usages[0].Options["proto_number"] = 19000
	if _, err := projectEngine().PreviewProject(context.Background(), p); err != nil {
		t.Fatalf("legacy numbering metadata must not override schema order: %v", err)
	}
}

func TestProtoDocumentContextsAndExplicitMessage(t *testing.T) {
	p := sampleProject("go", "kratos")
	p.Features = []Feature{{FeatureCode: "proto", IsEnabled: true}}
	p.Fields[0].Usages = []FieldUsage{
		{UsageContext: "page_co", IsEnabled: true, Options: map[string]any{"proto_number": 7}},
		{UsageContext: "detail_co", IsEnabled: true, Options: map[string]any{"proto_number": 8}},
		{UsageContext: "update_cmd", IsEnabled: true, Options: map[string]any{"proto_number": 9}},
		{UsageContext: "detail_query", IsEnabled: true, Options: map[string]any{"proto_number": 4}},
	}
	if _, err := projectEngine().PreviewProject(context.Background(), p); err != nil {
		t.Fatalf("legacy response numbering must not override schema order: %v", err)
	}
	p.Fields[0].Usages = append(p.Fields[0].Usages, FieldUsage{UsageContext: "contract", IsEnabled: true, Options: map[string]any{"message": "NoticeInfo", "proto_number": 12}})
	files, err := projectEngine().PreviewProject(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	body := files["api/system/service/notice/v1/proto/notice_type.proto"]
	if !strings.Contains(body, "int64 id = 1;") {
		t.Fatal(body)
	}
}

func TestProtoModifyKeepsPrimaryKeyInSchemaOrder(t *testing.T) {
	p := sampleProject("go", "kratos")
	p.Table.Columns[0], p.Table.Columns[1] = p.Table.Columns[1], p.Table.Columns[0]
	p.Fields[0], p.Fields[1] = p.Fields[1], p.Fields[0]
	p.Fields[0].Options = nil
	p.Fields[0].Usages = []FieldUsage{{UsageContext: "update_request", IsEnabled: true}}
	p.Features = []Feature{{FeatureCode: "proto", IsEnabled: true}}
	files, err := projectEngine().PreviewProject(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	body := files["api/system/service/notice/v1/proto/notice_modify.proto"]
	if !strings.Contains(body, "string password = 1;") || !strings.Contains(body, "int64 id = 2; // 主键") {
		t.Fatal(body)
	}
}

func TestProjectReadConversionMatchesResponseUsages(t *testing.T) {
	p := sampleProject("go", "kratos")
	p.Fields[1].Options = nil
	p.Fields[0].Usages = []FieldUsage{{UsageContext: "page_co", IsEnabled: true}}
	data, err := p.goData(map[string]bool{"repository_implementation": true})
	if err != nil {
		t.Fatal(err)
	}
	body, err := projectEngine().renderer.Render(context.Background(), "qry_get.tmpl", data)
	if err != nil {
		t.Fatal(err)
	}
	response := strings.Split(body, "func toNoticeInfoCo")[1]
	if strings.Contains(response, "Password:") {
		t.Fatal("non-response field leaked into protocol conversion")
	}
}

func TestBuiltinTemplatesHaveValidChecksums(t *testing.T) {
	for _, spec := range BuiltinTemplates() {
		if err := validateTemplate(spec, TargetConfig{Language: spec.Language, Framework: spec.Framework, ORM: spec.ORM, Architecture: spec.Architecture}); err != nil {
			t.Fatalf("%s: %v", spec.SourcePath, err)
		}
		invalid := spec
		invalid.Checksum = "00"
		if validateTemplate(invalid, TargetConfig{Language: spec.Language, Framework: spec.Framework, ORM: spec.ORM, Architecture: spec.Architecture}) == nil {
			t.Fatal("tampered checksum accepted")
		}
	}
}

func TestReactPreservesTypedPageMetadata(t *testing.T) {
	p := sampleProject("typescript", "react")
	p.Features = []Feature{{FeatureCode: "frontend_api", IsEnabled: true}, {FeatureCode: "frontend_page", IsEnabled: true}}
	p.Pages = []Page{{ID: 31, TargetID: 2, PageCode: "notice-list", Title: "公告", RoutePath: "/notice", Components: []PageComponent{{ID: 32, PageID: 31, ComponentType: "table", Fields: []PageField{{ID: 33, ComponentID: 32, FieldMappingID: 21, IsVisible: true}}}}}}
	files, err := projectEngine().PreviewProject(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	page := files["src/notice/Page.tsx"]
	if !strings.Contains(page, `"page_code":"notice-list"`) || !strings.Contains(page, `"field_mapping_id":"21"`) {
		t.Fatalf("page metadata missing: %s", page)
	}
}

func TestWriterRejectsSymlinkParents(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	_, err := NewArtifactWriter(log.NewStdLogger(io.Discard)).Write(context.Background(), dir, map[string]string{"link/file.go": "bad"})
	if err == nil {
		t.Fatal("symlink parent accepted")
	}
}

func TestProjectRejectsInvalidGraphsAndTemplates(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Project)
	}{
		{"column binding", func(p *Project) { p.Fields[0].ColumnID = 999 }},
		{"target binding", func(p *Project) { p.Fields[0].TargetID = 999 }},
		{"feature dependency", func(p *Project) {
			p.Features = []Feature{{FeatureCode: "a", IsEnabled: true, Dependencies: []string{"b"}}}
		}},
		{"feature cycle", func(p *Project) {
			p.Features = []Feature{{FeatureCode: "a", IsEnabled: true, Dependencies: []string{"b"}}, {FeatureCode: "b", IsEnabled: true, Dependencies: []string{"a"}}}
		}},
		{"builtin dependency", func(p *Project) { p.Features = []Feature{{FeatureCode: "repository_implementation", IsEnabled: true}} }},
		{"template traversal", func(p *Project) {
			p.Templates = []TemplateSpec{{TemplateCode: "x", ModelVersion: "1", SourcePath: "../outside", Engine: "go-template"}}
		}},
		{"template checksum", func(p *Project) {
			p.Templates = []TemplateSpec{{TemplateCode: "x", ModelVersion: "1", SourcePath: "templates/entity.tmpl", Checksum: "bad"}}
		}},
		{"template mismatch", func(p *Project) {
			p.Templates = []TemplateSpec{{TemplateCode: "x", ModelVersion: "1", Language: "rust", SourcePath: "templates/entity.tmpl"}}
		}},
		{"page field binding", func(p *Project) {
			p.Pages = []Page{{ID: 31, TargetID: 2, Components: []PageComponent{{ID: 32, PageID: 31, Fields: []PageField{{ID: 33, ComponentID: 32, FieldMappingID: 999}}}}}}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := sampleProject("go", "kratos")
			tc.mutate(&p)
			if _, err := projectEngine().PreviewProject(context.Background(), p); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestProtoGenerationDoesNotRequireManualNumbers(t *testing.T) {
	p := sampleProject("go", "kratos")
	p.Features = []Feature{{FeatureCode: "proto", IsEnabled: true}}
	p.Fields[0].Usages = []FieldUsage{{UsageContext: "response", IsEnabled: true}}
	p.Fields[1].Usages = []FieldUsage{{UsageContext: "create_cmd", IsEnabled: true}}
	files, err := projectEngine().PreviewProject(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	root := "api/system/service/notice/v1/proto/"
	if !strings.Contains(files[root+"notice_type.proto"], "int64 id = 1;") ||
		!strings.Contains(files[root+"notice_save.proto"], "string password = 1;") {
		t.Fatal("protocol numbering must be derived from the selected schema fields")
	}
}

func TestMapDBTypePreservesIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		db, language string
		id           bool
		want         string
	}{{"BIGINT", "typescript", true, "string"}, {"bigint", "typescript", false, "string"}, {"jsonb", "go", false, "map[string]any"}, {"boolean", "rust", false, "bool"}} {
		got, err := MapDBType(tc.db, tc.language, tc.id)
		if err != nil || got != tc.want {
			t.Fatalf("%+v: %s %v", tc, got, err)
		}
	}
	if _, err := MapDBType("mystery", "go", false); err == nil {
		t.Fatal("unsupported db type accepted")
	}
}

func TestWriterPreflightsAllPathsAndConflicts(t *testing.T) {
	writer := NewArtifactWriter(log.NewStdLogger(io.Discard))
	for _, files := range []map[string]string{{"a.go": "a", "z/../../bad": "bad"}, {"a.go": "a", "z.go": "overwrite"}, {"a.go": "a", "dir": "file", "dir/sub.go": "sub"}, {"a.go": "a", "CON": "bad"}} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "z.go"), []byte("manual"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(context.Background(), dir, files); err == nil {
			t.Fatal("expected rejection")
		}
		if _, err := os.Stat(filepath.Join(dir, "a.go")); !os.IsNotExist(err) {
			t.Fatalf("partial write: %v", err)
		}
		body, _ := os.ReadFile(filepath.Join(dir, "z.go"))
		if string(body) != "manual" {
			t.Fatal("overwrote handwritten file")
		}
	}
	if _, err := writer.Archive(context.Background(), map[string]string{"../bad": "bad"}); err == nil {
		t.Fatal("unsafe archive path accepted")
	}
}
