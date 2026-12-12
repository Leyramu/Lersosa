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
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandAggregatesSupportNamedModels(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/save_cmd.go", `package dto
type SaveCmd struct { ID int64; Name string; IsEnable bool; Entity *Input; Children []*Input }
type Input struct { ID int64; Name string; IsEnable bool; Remark *string }
`)
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_aggregate.go", `package model
type SampleE struct { Name string; IsEnable bool }
type SampleA SampleE

type ItemE struct { ID int64; Name string; IsEnable bool; Remark *string }
`)
	cfg := Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}
	functions, _, err := generateAggregateCommands(cfg, root)
	if err != nil {
		t.Fatal(err)
	}
	var body string
	for _, function := range functions {
		body += function.Body
	}
	for _, want := range []string{"&model.SampleA{", "IsEnable: src.IsEnable", "if src == nil"} {
		if !strings.Contains(body, want) {
			t.Errorf("generated body lacks %q:\n%s", want, body)
		}
	}
}

func TestCommandAggregateNestedInputsAndPointerOnlyCommands(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/save_cmd.go", `package dto
type SaveCmd struct { Target *Input; Children []*Input }
type Input struct { ID int64; Name string; IsEnable bool; Remark *string }
`)
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/remove_cmd.go", "package dto\ntype RemoveCmd struct { ID int64 }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_aggregate.go", "package model\ntype SampleA struct { Entity *ItemE `json:\"target\"`; Children []*ItemE }\ntype ItemE struct { ID int64; Name string; IsEnable bool; Remark *string }\n")
	functions, _, err := generateAggregateCommands(Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(functions) != 1 || functions[0].FuncName != "ToSampleAFromSaveCmd" {
		t.Fatalf("unexpected aggregate conversions: %v", functions)
	}
	for _, want := range []string{"src.Target", "make([]*model.ItemE, len(src))", "Remark: src.Remark", "IsEnable: src.IsEnable"} {
		if !strings.Contains(functions[0].Body, want) {
			t.Errorf("missing nested mapping %q", want)
		}
	}
}

func TestCommandAggregateMembersDoNotConfusePrimaryAndForeignIDs(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/save_cmd.go", "package dto\ntype SaveCmd struct { ID, InfoID, UserID int64; Name string; Score float64 }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_aggregate.go", "package model\ntype SampleA struct { InfoEntity *InfoE; StatusEntity *StatusE; History *HistoryE }\ntype InfoE struct { ID int64; Name string }\ntype StatusE struct { ID int64; InfoID int64; Score float64 }\ntype HistoryE struct { ID int64; UserID int64 }; func (a *SampleA) ID() int64 { return a.StatusEntity.ID }\n")
	cfg := Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{FieldRules: FieldRules{BidirectionalID: true}})}
	functions, _, err := generateAggregateCommands(cfg, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(functions) != 1 {
		t.Fatalf("functions = %d", len(functions))
	}
	body := functions[0].Body
	for _, want := range []string{"ID: src.InfoID", "ID: src.ID", "InfoID: src.InfoID"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "History:") || strings.Contains(body, "ID: src.UserID") {
		t.Fatalf("unrequested member or foreign ID mapped:\n%s", body)
	}
}

func writeAggregateFixture(t *testing.T, root, name, source string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDomainWithoutAggregateDoesNotGenerateCommandToA(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/save_cmd.go", "package dto\ntype SaveCmd struct { ID int64; Name string; IsEnable bool }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_entity.go", "package model\ntype SampleE struct { ID int64; Name string; IsEnable bool }\n")
	writeAggregateFixture(t, root, "internal/infrastructure/sample/gatewayimpl/database/dataobject/sample_do.go", "package dataobject\ntype SampleDo struct { ID int64; Name string; IsEnable bool }\n")
	functions, _, err := generateAggregateCommands(Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}, root)
	if err != nil || len(functions) != 0 {
		t.Fatalf("functions=%v, err=%v", functions, err)
	}
	functions, _ = GenerateAppConvertors(Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}, root)
	if len(functions) != 1 || functions[0].DstTypeRef != "model.SampleE" {
		t.Fatalf("domain without aggregate must retain original DTO to entity conversion: %v", functions)
	}
}

func TestPrefixedSingleEntityGeneratesCommandToEntity(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/save_sample_cmd.go", "package dto\ntype SaveSampleCmd struct { ID int64; Name string; IsEnable bool }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/gen_sample_entity.go", "package model\ntype GenSampleE struct { ID int64; Name string; IsEnable bool }\n")
	writeAggregateFixture(t, root, "internal/infrastructure/sample/gatewayimpl/database/dataobject/gen_sample_do.go", "package dataobject\ntype GenSampleDo struct { ID int64; Name string; IsEnable bool }\n")
	functions, _ := GenerateAppConvertors(Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}, root)
	if len(functions) != 1 || functions[0].FuncName != "ToGenSampleEFromSaveSampleCmd" {
		t.Fatalf("expected DTO to single entity conversion, got %#v", functions)
	}
}

func TestAggregateDomainDoesNotFallBackToCommandToEntity(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/import_sample_cmd.go", "package dto\ntype ImportSampleCmd struct { Name string; Label string }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/gen_sample_entity.go", "package model\ntype GenSampleE struct { ID int64; Name string; Label string }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_aggregate.go", "package model\ntype SampleA struct { Entity *GenSampleE }\n")
	writeAggregateFixture(t, root, "internal/infrastructure/sample/gatewayimpl/database/dataobject/gen_sample_do.go", "package dataobject\ntype GenSampleDo struct { ID int64; Name string; Label string }\n")
	functions, imports := GenerateAppConvertors(Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}, root)
	if len(functions) != 0 {
		t.Fatalf("an incomplete aggregate command must not fall back to entity construction: %#v", functions)
	}
	if len(imports) != 0 {
		t.Fatalf("skipped aggregate commands must not retain imports: %v", imports)
	}
}

func TestMainDOIsNotMatchedToUnrelatedCOs(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/gen_sample_entity.go", "package model\ntype GenSampleE struct { ID int64; Name string }\n")
	writeAggregateFixture(t, root, "internal/infrastructure/sample/gatewayimpl/database/dataobject/gen_sample_do.go", "package dataobject\ntype GenSampleDo struct { ID int64; Name string }\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/co/sample_co.go", "package co\ntype SampleCo struct { ID int64; Name string }; type SampleGetCo struct { ID int64; Name string }; type SampleChildCo struct { ID int64; Name string }\n")
	functions, _ := GenerateAppConvertors(Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}, root)
	if len(functions) != 2 {
		t.Fatalf("main DO must only match its own CO views, got %#v", functions)
	}
	for _, function := range functions {
		if function.DstTypeRef == "co.SampleChildCo" {
			t.Fatal("main DO was matched to a child CO using incidental shared fields")
		}
	}
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/co/sample_co.go", "package co\ntype SampleChildCo struct { ID int64; Name string }\n")
	functions, imports := GenerateAppConvertors(Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}, root)
	if len(functions) != 0 || len(imports) != 0 {
		t.Fatalf("skipped CO views must not retain functions or imports: %v, %v", functions, imports)
	}
}

func TestAggregateCommandKeepsTheThreeInfrastructureConversions(t *testing.T) {
	workspace := t.TempDir()
	root := filepath.Join(workspace, "app/sample/service")
	writeAggregateFixture(t, root, "go.mod", "module example.org/app/sample/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/save_cmd.go", "package dto\ntype SaveCmd struct { ID int64; Name string; IsEnable bool }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_entity.go", "package model\ntype SampleE struct { ID int64; Name string; IsEnable bool }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_aggregate.go", "package model\ntype SampleA SampleE\n")
	writeAggregateFixture(t, root, "internal/infrastructure/sample/gatewayimpl/database/dataobject/sample_do.go", "package dataobject\ntype SampleDo struct { ID int64; Name string; IsEnable bool }\n")
	writeAggregateFixture(t, workspace, "pkg/db/ent/sample.go", "package ent\ntype Sample struct { ID int64; Name string; IsEnable bool }\n")
	cfg := Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}
	functions, _, _, _ := GenerateInfraConvertors(cfg, root)
	if got := strings.Join(funcNames(functions), ","); got != "ToSampleDoFromEnt,ToSampleDo,ToSampleE" {
		t.Fatalf("infrastructure must retain exactly the three basic conversions: %s", got)
	}
	functions, _ = GenerateAppConvertors(cfg, root)
	if len(functions) != 1 || functions[0].DstTypeRef != "model.SampleA" {
		t.Fatalf("existing aggregate must receive DTO to A conversion: %v", functions)
	}
}

func TestRelationOnlyCommandGeneratesAggregateViaConstructor(t *testing.T) {
	root := t.TempDir()
	writeAggregateFixture(t, root, "go.mod", "module example.org/service\n")
	writeAggregateFixture(t, root, "internal/adapter/sample/dto/assign_sample_role_cmd.go", "package dto\ntype AssignSampleRoleCmd struct { SampleID int64; RoleIDs []int64 }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_entity.go", "package model\ntype SampleE struct { ID int64; Name string }\n")
	writeAggregateFixture(t, root, "internal/domain/sample/model/sample_aggregate.go", "package model\ntype SampleA struct { sample *SampleE; roles SampleRoleV; posts SamplePostV }\n")
	writeAggregateFixture(t, root, "internal/infrastructure/sample/gatewayimpl/database/dataobject/sample_do.go", "package dataobject\ntype SampleDo struct { ID int64; Name string }\n")
	cfg := Config{BizName: "sample", Policy: NewPolicy(PolicyOptions{})}

	functions, _ := GenerateAppConvertors(cfg, root)
	if len(functions) != 1 || functions[0].FuncName != "ToSampleAFromAssignSampleRoleCmd" {
		t.Fatalf("relation-only command must generate aggregate converter: %#v", functions)
	}
	body := functions[0].Body
	for _, want := range []string{"model.NewSampleA(", "ID: src.SampleID", "model.NewSampleRoleV(src.RoleIDs)", "model.SamplePostV{}"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}
