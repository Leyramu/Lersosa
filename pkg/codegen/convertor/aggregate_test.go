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
	"reflect"
	"testing"
)

func TestCommandPolicyRejectsForeignKeysBeforeMatchingPrimaryKey(t *testing.T) {
	source := StructInfo{Fields: []Field{{Name: "RoleID", Type: "int64"}, {Name: "UserID", Type: "int64"}, {Name: "DeptID", Type: "int64"}}}
	target := StructInfo{FieldMap: map[string]Field{"ID": {Name: "ID", Type: "int64"}, "DeptID": {Name: "DeptID", Type: "int64"}}}
	policy := NewPolicy(PolicyOptions{FieldRules: FieldRules{BidirectionalID: true}})
	got := MatchFields(source, target, nil, commandPolicy(policy, "userid"))
	want := []Mapping{{SrcField: "UserID", DstField: "ID", Conversion: "src.UserID"}, {SrcField: "DeptID", DstField: "DeptID", Conversion: "src.DeptID"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("command mappings=%#v, want %#v", got, want)
	}
}

func TestIsAggregateWriteViewRejectsPointerOnlyCommands(t *testing.T) {
	cases := []struct {
		name     string
		mappings []Mapping
		want     bool
	}{
		{name: "仅主键", mappings: []Mapping{{SrcField: "RoleID", DstField: "ID"}}},
		{name: "两个行指针", mappings: []Mapping{{SrcField: "TenantID", DstField: "TenantID"}, {SrcField: "PackageID", DstField: "PackageID"}}},
		{name: "主键加单列", mappings: []Mapping{{SrcField: "ID", DstField: "ID"}, {SrcField: "RoleName", DstField: "RoleName"}}},
		{name: "行指针加审计字段", mappings: []Mapping{{SrcField: "TargetID", DstField: "TargetID"}, {SrcField: "CreateDept", DstField: "CreateDept"}, {SrcField: "CreateBy", DstField: "CreateBy"}, {SrcField: "CreateTime", DstField: "CreateTime"}, {SrcField: "Remark", DstField: "Remark"}}},
		{
			name:     "主键加两列",
			mappings: []Mapping{{SrcField: "ID", DstField: "ID"}, {SrcField: "RoleName", DstField: "RoleName"}, {SrcField: "RoleKey", DstField: "RoleKey"}},
			want:     true,
		},
		{name: "实体主键不叫 ID", mappings: []Mapping{{SrcField: "TenantID", DstField: "TenantID"}, {SrcField: "TenantName", DstField: "TenantName"}, {SrcField: "ContactPhone", DstField: "ContactPhone"}}, want: true},
		{name: "空映射", mappings: nil},
	}
	for _, tc := range cases {
		if got := IsAggregateWriteView(tc.mappings); got != tc.want {
			t.Errorf("%s: IsAggregateWriteView = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestRelationValueArgsAssemblesEveryDeclaredRelation(t *testing.T) {
	cmd := StructInfo{Fields: []Field{{Name: "RoleMenus", Type: "[]int64"}, {Name: "RoleDepts", Type: "[]int64"}}}
	args, err := relationValueArgs(roleAggregate(), cmd, "model.RoleA", "Role")
	if err != nil {
		t.Fatalf("relationValueArgs() error = %v", err)
	}
	want := []string{"model.NewRoleMenuV(src.RoleMenus)", "model.NewRoleDeptV(src.RoleDepts)"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("value args = %q, want %q", args, want)
	}
}

func TestRelationValueArgsPrefersIDsConvention(t *testing.T) {
	args, err := relationValueArgs(userAggregate(), StructInfo{
		Fields: []Field{{Name: "RoleIDs", Type: "[]int64"}, {Name: "PostIDs", Type: "[]int64"}},
	}, "model.UserA", "User")
	if err != nil {
		t.Fatalf("relationValueArgs() error = %v", err)
	}
	want := []string{"model.NewUserRoleV(src.RoleIDs)", "model.NewUserPostV(src.PostIDs)"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("value args = %q, want %q", args, want)
	}
}

func TestRelationValueArgsKeepsAggregateUnspecifiedWhenNothingMatches(t *testing.T) {
	args, err := relationValueArgs(roleAggregate(), StructInfo{
		Fields: []Field{{Name: "RoleName", Type: "string"}, {Name: "MenuIDs", Type: "[]string"}},
	}, "model.RoleA", "Role")
	if err != nil {
		t.Fatalf("relationValueArgs() error = %v", err)
	}
	want := []string{"model.RoleMenuV{}", "model.RoleDeptV{}"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("value args = %q, want %q", args, want)
	}
}

func TestRelationValueArgsAllowsPartialRelationStatement(t *testing.T) {
	cmd := StructInfo{Name: "AssignUserRoleCmd", Fields: []Field{{Name: "UserID", Type: "int64"}, {Name: "RoleIDs", Type: "[]int64"}}}
	args, err := relationValueArgs(userAggregate(), cmd, "model.UserA", "User")
	if err != nil {
		t.Fatalf("a command expressing a subset of relations must not fail: %v", err)
	}
	want := []string{"model.NewUserRoleV(src.RoleIDs)", "model.UserPostV{}"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("value args = %q, want %q", args, want)
	}
}

func TestStatedRelationCountRecognizesRelationOnlyCommands(t *testing.T) {
	cmd := StructInfo{Name: "AssignUserRoleCmd", Fields: []Field{{Name: "UserID", Type: "int64"}, {Name: "RoleIDs", Type: "[]int64"}}}
	if got := statedRelationCount(userAggregate(), cmd, "User"); got != 1 {
		t.Fatalf("stated relations = %d, want 1", got)
	}
	pointerOnly := StructInfo{Name: "RemoveUserCmd", Fields: []Field{{Name: "UserID", Type: "int64"}}}
	if got := statedRelationCount(userAggregate(), pointerOnly, "User"); got != 0 {
		t.Fatalf("pure row-pointer command must state no relations, got %d", got)
	}
}

func TestAggregateConstructorCallRendersEveryMember(t *testing.T) {
	valueArgs := []string{"model.NewUserRoleV(src.RoleIDs)", "model.UserPostV{}"}
	got, err := aggregateConstructorCall("model.UserA", "&model.UserE{}", userAggregate(), valueArgs)
	if err != nil {
		t.Fatalf("aggregateConstructorCall() error = %v", err)
	}
	want := "model.NewUserA(&model.UserE{}, model.NewUserRoleV(src.RoleIDs), model.UserPostV{})\n"
	if got != want {
		t.Fatalf("constructor call = %q, want %q", got, want)
	}
}

func TestAggregateConstructorCallRejectsUnassemblableMembers(t *testing.T) {
	unknown := userAggregate()
	unknown.Fields = append(unknown.Fields, Field{Name: "log", Type: "string"})
	if _, err := aggregateConstructorCall("model.UserA", "&model.UserE{}", unknown, []string{"model.UserRoleV{}", "model.UserPostV{}"}); err == nil {
		t.Fatal("unknown aggregate member must abort rendering")
	}

	short := userAggregate()
	if _, err := aggregateConstructorCall("model.UserA", "&model.UserE{}", short, []string{"model.UserRoleV{}"}); err == nil {
		t.Fatal("missing value object argument must abort rendering")
	}
}

func TestOrderAggregateFirstKeepsRelativeOrder(t *testing.T) {
	got := orderAggregateFirst([]ConvertorFunc{
		{FuncName: "ToRoleDoFromEnt"},
		{FuncName: "ToRoleDo", Aggregate: true},
		{FuncName: "ToRoleGetCoFromDO"},
		{FuncName: "ToRoleAFromSaveRoleCmd", Aggregate: true},
	})
	want := []string{"ToRoleDo", "ToRoleAFromSaveRoleCmd", "ToRoleDoFromEnt", "ToRoleGetCoFromDO"}
	for index, name := range want {
		if got[index].FuncName != name {
			t.Fatalf("order = %s, want %s", funcNames(got), want)
		}
	}
}

func funcNames(convertors []ConvertorFunc) []string {
	names := make([]string, 0, len(convertors))
	for _, convertor := range convertors {
		names = append(names, convertor.FuncName)
	}
	return names
}

func roleAggregate() StructInfo {
	return StructInfo{Fields: []Field{
		{Name: "role", Type: "*RoleE"},
		{Name: "menus", Type: "RoleMenuV"},
		{Name: "depts", Type: "RoleDeptV"},
	}}
}

func userAggregate() StructInfo {
	return StructInfo{Fields: []Field{
		{Name: "user", Type: "*UserE"},
		{Name: "roles", Type: "UserRoleV"},
		{Name: "posts", Type: "UserPostV"},
	}}
}
