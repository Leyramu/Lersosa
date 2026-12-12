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

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestRepositoryProtoFieldsAreConsecutive(t *testing.T) {
	if os.Getenv("LERSOSA_VALIDATE_PROTO_GENERATION") != "1" {
		t.Skip("set LERSOSA_VALIDATE_PROTO_GENERATION=1 for repository protocol checks")
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	descriptor := filepath.Join(t.TempDir(), "repository.pb")
	command := exec.CommandContext(context.Background(), "buf", "build", "--as-file-descriptor-set", "-o", descriptor)
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("repository proto compilation: %v\n%s", err, output)
	}
	body, err := os.ReadFile(descriptor)
	if err != nil {
		t.Fatal(err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(body, &set); err != nil {
		t.Fatal(err)
	}
	configs, err := filepath.Glob(filepath.Join(root, "app", "*", "*", "internal", "conf", "proto"))
	if err != nil {
		t.Fatal(err)
	}
	for _, config := range configs {
		command := exec.CommandContext(context.Background(), "buf", "build", config, "--as-file-descriptor-set", "-o", descriptor)
		command.Dir = root
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("configuration proto compilation %s: %v\n%s", config, err, output)
		}
		body, err := os.ReadFile(descriptor)
		if err != nil {
			t.Fatal(err)
		}
		var configSet descriptorpb.FileDescriptorSet
		if err := proto.Unmarshal(body, &configSet); err != nil {
			t.Fatal(err)
		}
		for _, file := range configSet.GetFile() {
			if file.GetName() == "conf.proto" {
				set.File = append(set.File, file)
			}
		}
	}
	var check func(string, []*descriptorpb.DescriptorProto)
	check = func(parent string, messages []*descriptorpb.DescriptorProto) {
		for _, message := range messages {
			name := parent + "." + message.GetName()
			if len(message.GetReservedRange()) != 0 || len(message.GetReservedName()) != 0 {
				t.Errorf("%s contains placeholder reservations", name)
			}
			for i, field := range message.GetField() {
				if field.GetNumber() != int32(i+1) {
					t.Errorf("%s.%s = %d, want %d", name, field.GetName(), field.GetNumber(), i+1)
				}
			}
			check(name, message.GetNestedType())
		}
	}
	for _, file := range set.GetFile() {
		if strings.HasPrefix(file.GetOptions().GetGoPackage(), "github.com/leyramu/lersosa/api/") || file.GetName() == "conf.proto" {
			check(file.GetPackage(), file.GetMessageType())
		}
	}
}

func TestJSONProtoImportsFollowMessageFields(t *testing.T) {
	for _, usage := range []string{"response", "create_cmd", "update_cmd", "page_query"} {
		t.Run(usage, func(t *testing.T) {
			project := sampleProject("go", "kratos")
			project.Features = []Feature{{FeatureCode: "proto", IsEnabled: true}}
			project.Table.Columns[1].DBType = "jsonb"
			project.Fields[0].Usages = []FieldUsage{
				{UsageContext: "response", IsEnabled: true, Options: map[string]any{"proto_number": 1}},
				{UsageContext: "update_cmd", IsEnabled: true, Options: map[string]any{"proto_number": 1}},
				{UsageContext: "detail_query", IsEnabled: true, Options: map[string]any{"proto_number": 1}},
			}
			project.Fields[1].Options = nil
			project.Fields[1].Usages = []FieldUsage{{UsageContext: usage, IsEnabled: true, Options: map[string]any{"proto_number": 2}}}
			files, err := projectEngine().PreviewProject(context.Background(), project)
			if err != nil {
				t.Fatal(err)
			}
			wanted := map[string]string{"response": "notice_type.proto", "create_cmd": "notice_save.proto", "update_cmd": "notice_modify.proto", "page_query": "notice_page.proto"}[usage]
			for name, body := range files {
				hasImport := strings.Contains(body, `import "google/protobuf/struct.proto";`)
				if hasImport != strings.HasSuffix(name, "/"+wanted) {
					t.Errorf("%s has Struct import = %v", name, hasImport)
				}
				number := "1"
				if usage == "update_cmd" || usage == "response" {
					number = "2"
				}
				if hasImport && !strings.Contains(body, "google.protobuf.Struct password = "+number+";") {
					t.Errorf("%s does not preserve JSON as Struct", name)
				}
			}
		})
	}
}

func TestGoProtoIsSplitAndCompiles(t *testing.T) {
	project := sampleProject("go", "kratos")
	project.Features = []Feature{{FeatureCode: "proto", IsEnabled: true}}
	project.Fields[0].Usages = []FieldUsage{
		{UsageContext: "response", IsEnabled: true, Options: map[string]any{"proto_number": 7, "reserved": []any{10}}},
		{UsageContext: "update_cmd", IsEnabled: true, Options: map[string]any{"proto_number": 9}},
		{UsageContext: "detail_query", IsEnabled: true, Options: map[string]any{"proto_number": 4}},
	}
	project.Fields[1].Usages = []FieldUsage{
		{UsageContext: "create_cmd", IsEnabled: true, Options: map[string]any{"proto_number": 13, "reserved": []any{6, 19}}},
		{UsageContext: "update_cmd", IsEnabled: true, Options: map[string]any{"proto_number": 14}},
	}
	files, err := projectEngine().PreviewProject(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	root := "api/system/service/notice/v1/proto/"
	expected := []string{"notice.proto", "notice_type.proto", "notice_save.proto", "notice_modify.proto", "notice_remove.proto", "notice_get.proto", "notice_page.proto"}
	if len(files) != len(expected) {
		t.Fatalf("got %d files, want 7 split protocol files", len(files))
	}
	for _, name := range expected {
		if files[root+name] == "" {
			t.Fatalf("missing protocol file %s", name)
		}
	}
	service := files[root+"notice.proto"]
	if strings.Contains(service, "message ") {
		t.Fatal("service file contains message definitions")
	}
	if !strings.Contains(service, `import "service/notice/v1/proto/notice_save.proto";`) {
		t.Fatal("service does not import operation protocol")
	}
	for _, operation := range []string{"新增", "修改", "删除", "获取", "查询"} {
		if !strings.Contains(service, "// "+operation) {
			t.Errorf("service operation lacks Chinese comment: %s", operation)
		}
	}
	if strings.Contains(files[root+"notice_type.proto"], "password") {
		t.Fatal("sensitive field leaked to common response type")
	}
	if !strings.Contains(files[root+"notice_save.proto"], "password = 1;") {
		t.Fatal("write-only sensitive input disappeared")
	}
	for _, body := range files {
		if strings.Contains(body, "reserved ") {
			t.Fatal("generated protocol contains placeholder reservations")
		}
	}
	if os.Getenv("LERSOSA_VALIDATE_PROTO_GENERATION") != "1" {
		t.Skip("set LERSOSA_VALIDATE_PROTO_GENERATION=1 for installed protoc checks")
	}
	protoc, err := exec.LookPath("protoc")
	if err != nil {
		t.Skip("protoc is not installed")
	}
	directory := t.TempDir()
	for name, body := range files {
		target := filepath.Join(directory, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	descriptor := filepath.Join(directory, "compiled.pb")
	args := []string{"--proto_path=" + filepath.Join(directory, "api", "system"), "--descriptor_set_out=" + descriptor, "--include_imports"}
	for _, name := range expected {
		args = append(args, "service/notice/v1/proto/"+name)
	}
	command := exec.CommandContext(context.Background(), protoc, args...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated proto compilation: %v\n%s", err, output)
	}
	body, err := os.ReadFile(descriptor)
	if err != nil {
		t.Fatal(err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(body, &set); err != nil {
		t.Fatal(err)
	}
	messages := map[string]*descriptorpb.DescriptorProto{}
	for _, file := range set.File {
		for _, message := range file.MessageType {
			messages[message.GetName()] = message
		}
	}
	for message, number := range map[string]int32{"NoticeInfo": 1, "NoticeModifyRequest": 1, "NoticeGetRequest": 1} {
		var actual int32
		for _, field := range messages[message].GetField() {
			if field.GetName() == "id" {
				actual = field.GetNumber()
			}
		}
		if actual != number {
			t.Errorf("%s.id = %d, want stable number %d", message, actual, number)
		}
	}
	if len(messages["NoticeInfo"].GetReservedRange()) != 0 || len(messages["NoticeSaveRequest"].GetReservedRange()) != 0 {
		t.Fatal("generated protocol contains placeholder reservations")
	}
	for _, name := range []string{"NoticeSaveReply", "NoticeModifyReply", "NoticeRemoveReply"} {
		if len(messages[name].GetField()) != 0 {
			t.Errorf("write reply %s contains fields", name)
		}
	}
}
