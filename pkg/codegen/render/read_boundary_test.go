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
	"regexp"
	"strings"
	"testing"
)

func TestGeneratedReadSourceKeepsCQRSBoundaries(t *testing.T) {
	project := sampleProject("go", "kratos")
	project.Features = BuiltinFeatures()
	for index := range project.Features {
		if project.Features[index].FeatureCode == "menu" {
			project.Features[index].IsEnabled = false
		}
	}
	project.Fields[0].Usages = []FieldUsage{
		{UsageContext: "response", IsEnabled: true, Options: map[string]any{"proto_number": 7}},
		{UsageContext: "update_cmd", IsEnabled: true, Options: map[string]any{"proto_number": 9}},
		{UsageContext: "detail_query", IsEnabled: true, Options: map[string]any{"proto_number": 4}},
	}
	files, err := projectEngine().PreviewProject(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	coFiles := 0
	for name, body := range files {
		if strings.Contains(name, "/command/query/") {
			for _, forbidden := range []string{"/domain/", "/convertor", "ToNoticeE(", "ToNoticeInfo("} {
				if strings.Contains(body, forbidden) {
					t.Errorf("%s violates read boundary: %s", name, forbidden)
				}
			}
			if !strings.Contains(body, "co.NoticeInfoCo") {
				t.Errorf("%s does not return independent CO", name)
			}
		}
		if strings.HasSuffix(name, "/notice_convertor.go") {
			count := len(regexp.MustCompile(`(?m)^func `).FindAllString(body, -1))
			if count != 3 {
				t.Errorf("basic converter contains %d functions, want exactly 3", count)
			}
			if strings.Contains(body, "/api/") {
				t.Error("basic converter depends on transport protocol")
			}
		}
		if strings.HasSuffix(name, "_co.go") {
			coFiles++
			if !strings.Contains(body, "NoticeInfoCo struct") {
				t.Error("CO file lacks independent response struct")
			}
			if strings.Contains(body, "Password") {
				t.Error("sensitive field leaked into response CO")
			}
		}
	}
	if coFiles != 1 {
		t.Fatalf("got %d CO files, want one slot", coFiles)
	}
}

func TestGeneratedServiceStructuresExcludeProtocolBindings(t *testing.T) {
	data := sampleRenderData()
	for _, name := range []string{"co.tmpl", "dto_save.tmpl", "dto_modify.tmpl", "dto_get.tmpl", "dto_list.tmpl", "dto_remove.tmpl"} {
		t.Run(name, func(t *testing.T) {
			body, err := projectEngine().renderer.Render(context.Background(), name, data)
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"/v1", "v1.", "/domain/", "NewSaveNoticeCmd", "NewModifyNoticeCmd", "NewGetNoticeQry", "NewListNoticeQry", "NewRemoveNoticeCmd", "NewGetNoticeReply", "NewListNoticeReply", "InfoReply", "request.Get", "structpb", "pkgProtobuf"} {
				if strings.Contains(body, forbidden) {
					t.Errorf("%s generates protocol conversion %q", name, forbidden)
				}
			}
			if !strings.Contains(body, "struct") {
				t.Fatal("independent DTO/CO structure missing")
			}
		})
	}
	body, err := projectEngine().renderer.Render(context.Background(), "rpc.tmpl", data)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"/dto", "dto.New", "co.New", "request.Get", "adapter.service."} {
		if strings.Contains(body, forbidden) {
			t.Errorf("RPC scaffold generates protocol conversion %q", forbidden)
		}
	}
	if strings.Count(body, "codes.Unimplemented") != 5 || !strings.Contains(body, "protocol binding is not implemented") {
		t.Fatal("RPC protocol binding slots must return an explicit unimplemented error")
	}
}

func TestGeneratedListDTOImportsTimeOnlyForTimeQueries(t *testing.T) {
	for _, queryType := range []string{"string", "time.Time", "*time.Time"} {
		t.Run(queryType, func(t *testing.T) {
			data := sampleRenderData()
			data.QueryColumns = []ColumnView{
				{GoFieldName: "PublishTime", GoFieldType: queryType},
				{GoFieldName: "ExpiryTime", GoFieldType: queryType},
			}
			body, err := projectEngine().renderer.Render(context.Background(), "dto_list.tmpl", data)
			if err != nil {
				t.Fatal(err)
			}
			wantImports := 0
			if queryType != "string" {
				wantImports = 1
			}
			if imports := strings.Count(body, `import "time"`); imports != wantImports {
				t.Fatalf("time imports = %d, want %d for %s queries:\n%s", imports, wantImports, queryType, body)
			}
		})
	}
}

func TestGeneratedEntSchemaImportsTimeOnlyForAuditDefaults(t *testing.T) {
	for _, column := range []string{"publish_time", "create_time", "update_time"} {
		t.Run(column, func(t *testing.T) {
			data := sampleRenderData()
			data.Columns = []ColumnView{data.Pk, {ColumnName: column, GoFieldName: "EventTime", GoFieldType: "time.Time"}}
			data.HasTime = true
			body, err := projectEngine().renderer.Render(context.Background(), "ent_schema.tmpl", data)
			if err != nil {
				t.Fatal(err)
			}
			if wantsTime := column != "publish_time"; strings.Contains(body, `"time"`) != wantsTime {
				t.Fatalf("time import must match time.Now use for %s:\n%s", column, body)
			}
		})
	}
}
