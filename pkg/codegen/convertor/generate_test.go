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
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestStructCompositionsGenerateMultipleDOInputs(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n\ngo 1.27.3\n")
	writeAggregateFixture(t, root, "dataobject/source.go", "package dataobject\ntype InfoDo struct { ID int64; Name string; Period *float64 }; type StatusDo struct { ID int64; Enabled *bool }; type CombinedDo struct { ID int64; Name string; Period *float64; Enabled bool }; type ChildDo struct { Name string }\n")
	writeAggregateFixture(t, root, "co/view.go", "package co\ntype ViewCo struct { ID int64; Name string; Period *float64; Enabled bool; Children []*struct { Name string }; Selected *struct { Name string } }\n")
	sources := []CompositionSource{{Parameter: "info", File: "dataobject/source.go", Type: "InfoDo"}, {Parameter: "status", File: "dataobject/source.go", Type: "StatusDo"}}
	viewSources := append(append([]CompositionSource{}, sources...), CompositionSource{Parameter: "children", File: "dataobject/source.go", Type: "ChildDo", Slice: true}, CompositionSource{Parameter: "selected", File: "dataobject/source.go", Type: "ChildDo", Optional: true})
	cfg := Config{Policy: NewPolicy(PolicyOptions{}), Compositions: []StructComposition{
		{FuncName: "ToCombinedDo", Sources: sources, TargetFile: "dataobject/source.go", TargetType: "CombinedDo", Fields: map[string]string{"ID": "status.ID"}},
		{FuncName: "ToViewCo", Sources: viewSources, TargetFile: "co/view.go", TargetType: "ViewCo", Fields: map[string]string{"ID": "status.ID", "Children": "children", "Selected": "selected"}},
	}}
	functions, imports, err := GenerateCompositions(cfg, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(functions) != 2 || !UsesPtrUtil(functions) {
		t.Fatalf("composition conversions or pointer helper missing: %#v", functions)
	}
	// The fixture supplies the helper locally to exercise generated conversions offline.
	imports = append(imports, "example.org/service/ptrutil")
	writeAggregateFixture(t, root, "ptrutil/pointer.go", "package ptrutil\nfunc From(v *bool) bool { if v == nil { return false }; return *v }\n")
	body, err := Render(InfraData{Package: "convertor", Imports: BuildImports(UniqueImports(imports)), Convertors: functions})
	if err != nil {
		t.Fatal(err)
	}
	writeAggregateFixture(t, root, "convertor/generated.go", string(body))
	writeAggregateFixture(t, root, "convertor/generated_test.go", `package convertor
import ("testing"; "example.org/service/dataobject")
func TestComposition(t *testing.T) {
 value := 0.0; enabled := true
 info := &dataobject.InfoDo{ID:11, Name:"observation", Period:&value}
 status := &dataobject.StatusDo{ID:22, Enabled:&enabled}
 row := ToCombinedDo(info,status); view := ToViewCo(info,status,[]*dataobject.ChildDo{{Name:"match"}},&dataobject.ChildDo{Name:"discovery"})
 if row.ID!=22 || view.ID!=22 || row.Name!="observation" || view.Name!="observation" || row.Period!=info.Period || view.Period!=info.Period || !row.Enabled || !view.Enabled { t.Fatal("source ownership, pointer or type conversion changed") }
 if len(view.Children)!=1 || view.Children[0].Name!="match" || view.Selected==nil || view.Selected.Name!="discovery" { t.Fatal("nested entities lost") }
 if ToCombinedDo(nil,status)!=nil || ToCombinedDo(info,nil)!=nil || ToViewCo(nil,status,nil,nil)!=nil || ToViewCo(info,nil,nil,nil)!=nil { t.Fatal("missing source accepted") }
 empty := ToViewCo(info,status,nil,nil); if empty==nil || len(empty.Children)!=0 || empty.Selected!=nil { t.Fatal("optional entities rejected") }
 status.Enabled=nil; if ToCombinedDo(info,status).Enabled { t.Fatal("nil optional bool changed") }
}
`)
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated composition failed: %v\n%s", err, output)
	}
}

func TestStructCompositionsRejectInvalidOwnership(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "dataobject/source.go", "package dataobject\ntype LeftDo struct { ID int64; Label string }; type RightDo struct { ID int64 }; type MergedDo struct { ID int64 }; type IncompleteDo struct { ID int64; Missing int64 }\n")
	for _, tc := range []struct {
		name   string
		fields map[string]string
		target string
		want   string
	}{
		{"ambiguous", nil, "MergedDo", "ambiguous"},
		{"missing source", map[string]string{"ID": "missing.ID"}, "MergedDo", "missing.ID"},
		{"missing field", map[string]string{"ID": "left.Absent"}, "MergedDo", "left.Absent"},
		{"incompatible", map[string]string{"ID": "left.Label"}, "MergedDo", "incompatible"},
		{"unknown target", map[string]string{"Absent": "left.ID"}, "MergedDo", "Absent"},
		{"missing target", nil, "MissingDo", "MissingDo"},
		{"uncovered field", map[string]string{"ID": "left.ID"}, "IncompleteDo", "uncovered target field"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{Policy: NewPolicy(PolicyOptions{}), Compositions: []StructComposition{{FuncName: "ToMergedDo", Sources: []CompositionSource{{Parameter: "left", File: "dataobject/source.go", Type: "LeftDo"}, {Parameter: "right", File: "dataobject/source.go", Type: "RightDo"}}, TargetFile: "dataobject/source.go", TargetType: tc.target, Fields: tc.fields}}}
			if _, _, err := GenerateCompositions(cfg, root); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("invalid composition: err=%v, want %q", err, tc.want)
			}
		})
	}
}

func TestAuthorizationPageACLPreservesSubjectAndOffPageSelection(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "pb/role.go", "package pb\ntype RoleAuthorizationPageReply struct { UserId int64; UserName string; SelectedRoleIds []int64; Rows []*RoleAuthorizationPageReply_Role; Total int32 }; type RoleAuthorizationPageReply_Role struct { RoleId int64 }\n")
	writeAggregateFixture(t, root, "model/role.go", "package model\ntype RoleAuthorizationPage struct { UserID string; UserName string; SelectedRoleIds []string; Rows []*RoleAuthorizationRole; Total int32 }; type RoleAuthorizationRole struct { ID string }\n")
	pair := ACLPair{FuncName: "ToRoleAuthorizationPage", Source: ACLStruct{Dir: "pb", Name: "RoleAuthorizationPageReply", Alias: "pb", Import: "example.org/service/pb"}, Target: ACLStruct{Dir: "model", Name: "RoleAuthorizationPage", Alias: "model", Import: "example.org/service/model"}, PageRowFunc: "ToRoleAuthorizationRole"}
	fn, err := buildACLPair(root, pair, graphQLACLPolicy("pb", make(map[string]string)), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"UserID: strconv.FormatInt(src.UserId, 10)", "UserName: src.UserName", "SelectedRoleIds: formatIDs(src.SelectedRoleIds)", "ToRoleAuthorizationRole(row)"} {
		if !strings.Contains(fn.Body, expected) {
			t.Fatalf("generated authorization lost %s: %s", expected, fn.Body)
		}
	}
}

func TestCOConversionsMatchEveryDatabaseEntity(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/domain/page/model/gen_page_entity.go", "package model\ntype GenPageE struct { ID int64; Title string }\n")
	writeAggregateFixture(t, root, "internal/infrastructure/page/gatewayimpl/database/dataobject/gen_page_do.go", "package dataobject\ntype GenPageDo struct { ID int64; Title string }\n")
	writeAggregateFixture(t, root, "internal/infrastructure/page/gatewayimpl/database/dataobject/gen_page_field_do.go", "package dataobject\ntype GenPageFieldDo struct { ID int64; ComponentID int64 }\n")
	writeAggregateFixture(t, root, "internal/adapter/page/dto/co/page_co.go", "package co\ntype PageCo struct { ID int64; Title string }; type PageFieldCo struct { ID int64; ComponentID int64 }; type PageMissingCo struct { ID int64 }\n")
	functions, _ := GenerateAppConvertors(Config{BizName: "page", ScanAllDOs: true, Policy: NewPolicy(PolicyOptions{})}, root)
	targets := map[string]string{}
	for _, function := range functions {
		targets[function.DstTypeRef] = function.SrcTypeRef
	}
	if len(targets) != 2 || targets["co.PageCo"] != "dataobject.GenPageDo" || targets["co.PageFieldCo"] != "dataobject.GenPageFieldDo" {
		t.Fatalf("CO conversion crossed a table boundary or omitted an entity: %#v", targets)
	}
}

func TestExplicitCompositionReplacesAutomaticSingleSourceCO(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_entity.go", "package model\ntype SampleE struct { ID int64; Name string }\n")
	dir := "internal/infrastructure/sample/gatewayimpl/database/dataobject/"
	writeAggregateFixture(t, root, dir+"sample_do.go", "package dataobject\ntype SampleDo struct { ID int64; Name string }\n")
	writeAggregateFixture(t, root, dir+"extra_do.go", "package dataobject\ntype ExtraDo struct { Name string }\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/co/sample_co.go", "package co\ntype SampleCo struct { ID int64; Name string }\n")
	cfg := Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{}), Compositions: []StructComposition{{
		FuncName: "ToSampleCoFromDO", Sources: []CompositionSource{{Parameter: "primary", File: dir + "sample_do.go", Type: "SampleDo"}, {Parameter: "extra", File: dir + "extra_do.go", Type: "ExtraDo"}},
		TargetFile: "internal/adapter/sample/dto/co/sample_co.go", TargetType: "SampleCo", Fields: map[string]string{"Name": "extra.Name"},
	}}}
	functions, _ := GenerateAppConvertors(cfg, root)
	if len(functions) != 1 || functions[0].Parameters == "" {
		t.Fatalf("explicit multi-source conversion must replace the automatic single-source conversion: %#v", functions)
	}
	cfg.Compositions = append(cfg.Compositions, cfg.Compositions[0])
	if _, _, err := GenerateCompositions(cfg, root); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate composition function must fail during generation: %v", err)
	}
}

func TestStructCompositionNestedTargetsAreChecked(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "dataobject/rows.go", "package dataobject\ntype LeftDo struct { ID int64 }; type RightDo struct { ID int64 }\n")
	for _, tc := range []struct{ name, fieldType, want string }{
		{"wrong shape", "int64", "nested target"},
		{"named assembly target", "*InternalRow", "anonymous client fields"},
		{"missing field", "*struct { Missing string }", "uncovered target field"},
		{"wrong field type", "*struct { ID []string }", "uncovered target field"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeAggregateFixture(t, root, "co/view.go", "package co\ntype ViewCo struct { Value "+tc.fieldType+" }; type InternalRow struct { ID int64 }\n")
			cfg := Config{Policy: NewPolicy(PolicyOptions{}), Compositions: []StructComposition{
				{FuncName: "Compose", Sources: []CompositionSource{{Parameter: "left", File: "dataobject/rows.go", Type: "LeftDo", Optional: true}, {Parameter: "right", File: "dataobject/rows.go", Type: "RightDo"}}, TargetFile: "co/view.go", TargetType: "ViewCo", Fields: map[string]string{"Value": "left"}},
			}}
			if _, _, err := GenerateCompositions(cfg, root); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("invalid converted source accepted: %v", err)
			}
		})
	}
}
