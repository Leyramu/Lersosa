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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGeneratedGoSourcesCompile exercises the installed Ent/protoc generators and Go compiler.
func TestGeneratedGoSourcesCompile(t *testing.T) {
	if os.Getenv("LERSOSA_VALIDATE_GO_GENERATION") != "1" {
		t.Skip("set LERSOSA_VALIDATE_GO_GENERATION=1 for installed Ent/protoc/Go checks")
	}
	testGeneratedGoSourcesCompile(t, false)
}

func TestGeneratedJSONAdaptersCompile(t *testing.T) {
	if os.Getenv("LERSOSA_VALIDATE_PROTO_GENERATION") != "1" {
		t.Skip("set LERSOSA_VALIDATE_PROTO_GENERATION=1 for installed protoc/Go checks")
	}
	testGeneratedGoSourcesCompile(t, true)
}

func testGeneratedGoSourcesCompile(t *testing.T, adaptersOnly bool) {
	t.Helper()
	for _, tool := range []string{"go", "protoc", "protoc-gen-go", "protoc-gen-go-grpc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("required generator %s: %v", tool, err)
		}
	}
	pkgRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []string{"mapped_fields", "json_fields"} {
		if adaptersOnly && fixture != "json_fields" {
			continue
		}
		t.Run(fixture, func(t *testing.T) {
			project := sampleProject("go", "kratos")
			project.Table.Columns = project.Table.Columns[:1]
			project.Fields = project.Fields[:1]
			project.Fields[0].Usages = []FieldUsage{
				{UsageContext: "response", IsEnabled: true, Options: map[string]any{"proto_number": 1}},
				{UsageContext: "update_cmd", IsEnabled: true, Options: map[string]any{"proto_number": 1}},
				{UsageContext: "detail_query", IsEnabled: true, Options: map[string]any{"proto_number": 1}},
			}
			names := []string{"DisplayName", "ExternalID", "APIURL", "PublishTime"}
			if fixture == "json_fields" {
				names = []string{"Settings", "Metadata"}
			}
			for i, name := range names {
				columnID := int64(i + 12)
				dbType := "varchar"
				if fixture == "json_fields" {
					dbType = []string{"json", "jsonb"}[i]
				} else if name == "PublishTime" {
					dbType = "timestamp"
				}
				project.Table.Columns = append(project.Table.Columns, PhysicalColumn{ID: columnID, ColumnName: "physical_" + strings.ToLower(name), DBType: dbType, IsUnique: fixture == "mapped_fields" && i == 0})
				project.Fields = append(project.Fields, FieldMapping{ID: columnID + 10, TargetID: 2, ColumnID: columnID, FieldName: name, SerializationName: strings.ToLower(name), Usages: []FieldUsage{
					{UsageContext: "response", IsEnabled: true, Options: map[string]any{"proto_number": i + 2}},
					{UsageContext: "create_cmd", IsEnabled: true, Options: map[string]any{"proto_number": i + 2}},
					{UsageContext: "update_cmd", IsEnabled: true, Options: map[string]any{"proto_number": i + 2}},
					{UsageContext: "page_query", IsEnabled: true, QueryOperator: "eq", Options: map[string]any{"proto_number": i + 2}},
				}})
			}
			for _, feature := range BuiltinFeatures() {
				if feature.FeatureCode != "menu" {
					project.Features = append(project.Features, feature)
				}
			}
			files, err := projectEngine().PreviewProject(context.Background(), project)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			write := func(name, body string) {
				t.Helper()
				name = filepath.Join(dir, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			// Isolate generated Ent types; reuse repository libraries except its transaction client binding.
			replacer := strings.NewReplacer("github.com/leyramu/lersosa/pkg/db/ent", "example.com/generated/ent", "github.com/leyramu/lersosa/pkg/tx", "example.com/generated/tx", "github.com/leyramu/lersosa/app/", "example.com/generated/app/", "github.com/leyramu/lersosa/api/", "example.com/generated/api/")
			protos := []string{}
			for name, body := range files {
				if adaptersOnly && !strings.HasSuffix(name, ".proto") && !strings.Contains(name, "/dto/") {
					continue
				}
				if strings.HasPrefix(name, "pkg/db/ent/schema/") {
					name = strings.TrimPrefix(name, "pkg/db/")
				}
				write(name, replacer.Replace(body))
				if strings.HasSuffix(name, ".proto") {
					protos = append(protos, filepath.Join(dir, filepath.FromSlash(name)))
				}
			}
			for _, name := range []string{"go.mod", "go.sum"} {
				body, err := os.ReadFile(filepath.Join(pkgRoot, name))
				if err != nil {
					t.Fatal(err)
				}
				content := string(body)
				if name == "go.mod" {
					content = strings.Replace(content, "module github.com/leyramu/lersosa/pkg", "module example.com/generated", 1)
					content += "\nrequire github.com/leyramu/lersosa/pkg v0.0.0\nreplace github.com/leyramu/lersosa/pkg => " + filepath.ToSlash(pkgRoot) + "\n"
				}
				write(name, content)
			}
			if !adaptersOnly {
				write("tx/tx.go", `package tx
import (
 "context"
 "example.com/generated/ent"
)
func Client(_ context.Context, client *ent.Client) *ent.Client { return client }
type EntManager struct{}
func (*EntManager) WithinTransaction(ctx context.Context, work func(context.Context) error) error { return work(ctx) }
`)
				write("ent/ent.go", "package ent\n")
			}
			if fixture == "json_fields" {
				if !adaptersOnly {
					write("app/system/service/internal/infrastructure/notice/gatewayimpl/database/json_test.go", `package database
import (
 "strings"
 "testing"
 "entgo.io/ent/dialect"
 "entgo.io/ent/dialect/sql"
 "example.com/generated/app/system/service/internal/infrastructure/notice/gatewayimpl/database/dataobject"
)
func TestJSONQuery(t *testing.T) {
 predicates, err := buildNoticePredicates(&dataobject.NoticeDo{Settings: map[string]any{"enabled": true}})
 if err != nil || len(predicates) != 1 { t.Fatalf("JSON predicates: %v %v", predicates, err) }
 selector := sql.Dialect(dialect.Postgres).Select().From(sql.Table("notice"))
 for _, predicate := range predicates { predicate(selector) }
 query, args := selector.Query()
 if !strings.Contains(query, "physical_settings") || !strings.Contains(query, "::jsonb =") || len(args) != 1 || args[0] != "{\"enabled\":true}" { t.Fatalf("JSON query: %s %v", query, args) }
 if _, err := buildNoticePredicates(&dataobject.NoticeDo{Settings: map[string]any{"invalid": func(){}}}); err == nil { t.Fatal("JSON query discarded encoding error") }
}
`)
				}
				write("app/system/service/json_test.go", `package service_test
import (
 "reflect"
 "testing"
 "example.com/generated/app/system/service/internal/adapter/notice/dto"
 "example.com/generated/app/system/service/internal/adapter/notice/dto/co"
)
func TestIndependentJSONStructures(t *testing.T) {
 value := map[string]any{"enabled": true, "nested": map[string]any{"count": float64(3)}}
 save := &dto.SaveNoticeCmd{Settings: value, Metadata: value}
 modify := &dto.ModifyNoticeCmd{Settings: value}
 query := &dto.ListNoticeQry{Settings: value}
 detail := &co.NoticeGetCo{Info: &co.NoticeInfoCo{Settings: value}}
 list := &co.NoticeListCo{Rows: []*co.NoticeInfoCo{detail.Info}}
 if !reflect.DeepEqual(save.Settings, value) || !reflect.DeepEqual(save.Metadata, value) || !reflect.DeepEqual(modify.Settings, value) || !reflect.DeepEqual(query.Settings, value) || !reflect.DeepEqual(list.Rows[0].Settings, value) { t.Fatal("native JSON fields changed") }
 if (&dto.SaveNoticeCmd{}).Settings != nil { t.Fatal("absent native JSON must remain nil") }
}
`)
			} else {
				write("mapping_test.go", `package generated_test
import (
 "testing"
 "example.com/generated/ent/notice"
)
func TestPhysicalColumns(t *testing.T) {
 if notice.FieldDisplayName != "physical_displayname" || notice.FieldExternalID != "physical_externalid" || notice.FieldAPIURL != "physical_apiurl" || notice.FieldID != "id" { t.Fatal("physical storage names changed") }
}
`)
			}
			run := func(name string, args ...string) {
				t.Helper()
				cmd := exec.CommandContext(context.Background(), name, args...)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOSUMDB=off", "GOFLAGS=-mod=mod")
				if output, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s %v: %v\n%s", name, args, err, output)
				}
			}
			if !adaptersOnly {
				run("go", "run", "entgo.io/ent/cmd/ent", "generate", "--target", filepath.Join(dir, "ent"), "./ent/schema")
			}
			args := []string{"--proto_path=" + filepath.Join(dir, "api/system"), "--go_out=" + dir, "--go_opt=module=example.com/generated", "--go-grpc_out=" + dir, "--go-grpc_opt=module=example.com/generated"}
			run("protoc", append(args, protos...)...)
			run("go", "test", "./...")
		})
	}
}
