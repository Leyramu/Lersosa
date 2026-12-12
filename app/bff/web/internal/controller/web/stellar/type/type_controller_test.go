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

package typecontroller

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/stellar/type/v1"

	sysv1 "github.com/leyramu/lersosa/api/stellar/service/type/v1"

	stellarclient "github.com/leyramu/lersosa/app/bff/web/internal/client/stellar"

	typeexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/type"
	"github.com/leyramu/lersosa/pkg/security"
)

type typeServiceStub struct {
	sysv1.TypeClient
	paged    *sysv1.TypePageRequest
	saved    *sysv1.TypeSaveRequest
	modified *sysv1.TypeModifyRequest
	removed  *sysv1.TypeRemoveRequest
}

func (s *typeServiceStub) GetType(_ context.Context, request *sysv1.TypeGetRequest, _ ...grpc.CallOption) (*sysv1.TypeGetReply, error) {
	return &sysv1.TypeGetReply{TypeId: request.GetTypeId(), TypeCode: "STAR", TypeName: "Star", IsEnable: true}, nil
}

func (s *typeServiceStub) PageType(_ context.Context, request *sysv1.TypePageRequest, _ ...grpc.CallOption) (*sysv1.TypePageReply, error) {
	s.paged = request
	return &sysv1.TypePageReply{Rows: []*sysv1.TypePageReply_Type{{TypeId: 9223372036854775807, TypeCode: "STAR", TypeName: "Star"}, {TypeId: 2, TypeCode: "OTHER", TypeName: "Other"}}, Total: 2}, nil
}

func (s *typeServiceStub) SaveType(_ context.Context, request *sysv1.TypeSaveRequest, _ ...grpc.CallOption) (*sysv1.TypeSaveReply, error) {
	s.saved = request
	return &sysv1.TypeSaveReply{}, nil
}

func (s *typeServiceStub) ModifyType(_ context.Context, request *sysv1.TypeModifyRequest, _ ...grpc.CallOption) (*sysv1.TypeModifyReply, error) {
	s.modified = request
	return &sysv1.TypeModifyReply{}, nil
}

func (s *typeServiceStub) RemoveType(_ context.Context, request *sysv1.TypeRemoveRequest, _ ...grpc.CallOption) (*sysv1.TypeRemoveReply, error) {
	s.removed = request
	return &sysv1.TypeRemoveReply{}, nil
}

func TestControllerTypeGraphQL(t *testing.T) {
	service := &typeServiceStub{}
	controller := NewController(typeexecutor.NewExecutor(stellarclient.NewTypeClient(service)))
	var _ bffv1.TypeServer = controller
	ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 9, TenantID: 7})
	for _, query := range []string{
		`{ stellarType(id: "9223372036854775807") { id typeName } }`,
		`{ stellarTypes(page: 1, pageSize: 10) { total rows { id typeName } } }`,
		`mutation { saveStellarType(input: {typeCode: "STAR", typeName: "Star", sort: 1, isEnable: true}) }`,
		`mutation { modifyStellarType(input: {id: "9223372036854775807", typeCode: "STAR", typeName: "Star", sort: 1, isEnable: true}) }`,
		`mutation { removeStellarTypes(ids: ["9223372036854775807"]) }`,
	} {
		input, err := gqlBody(map[string]any{"query": query})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := controller.ExecuteGraphQL(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		if errors := replyMap(reply)["errors"]; errors != nil {
			t.Fatalf("%s: %v", query, errors)
		}
		if query == `{ stellarTypes(page: 1, pageSize: 10) { total rows { id typeName } } }` {
			page := asMap(asMap(replyMap(reply)["data"])["stellarTypes"])
			if page["total"] != float64(2) || len(asSlice(page["rows"])) != 2 {
				t.Fatalf("paged rows lost: %v", page)
			}
		}
	}
	if service.paged.GetPageSize() != 0 || service.saved.GetTypeId() <= 0 || service.modified.GetTypeId() != 9223372036854775807 || service.removed.GetIds()[0] != 9223372036854775807 {
		t.Fatalf("lost downstream calls: %+v %+v %+v %+v", service.paged, service.saved, service.modified, service.removed)
	}
}

func TestControllerTypeRequiresTenant(t *testing.T) {
	controller := NewController(nil)
	_, err := executeController(context.Background(), controller, `{ stellarType(id: "1") { id } }`)
	if err == nil || !strings.Contains(err.Error(), "UNAUTHENTICATED") {
		t.Fatal("unauthenticated request accepted")
	}
}

func executeController(ctx context.Context, controller *Controller, document string) (*httpbody.HttpBody, error) {
	input, _ := gqlBody(map[string]any{"query": document})
	reply, err := controller.ExecuteGraphQL(ctx, input)
	if err != nil {
		return nil, err
	}
	if problems := replyMap(reply)["errors"]; problems != nil {
		return reply, fmt.Errorf("GraphQL errors: %v", problems)
	}
	return reply, nil
}

// gqlBody 将 GraphQL 请求字段包装为 HttpBody。
func gqlBody(fields map[string]any) (*httpbody.HttpBody, error) {
	data, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	return &httpbody.HttpBody{ContentType: "application/json", Data: data}, nil
}

func asMap(value any) map[string]any {
	m, _ := value.(map[string]any)
	return m
}

func asSlice(value any) []any {
	s, _ := value.([]any)
	return s
}

// replyMap 将 HttpBody 响应体解析为通用 map。
func replyMap(reply *httpbody.HttpBody) map[string]any {
	var out map[string]any
	_ = json.Unmarshal(reply.GetData(), &out)
	return out
}

func TestControllerTypePreservesExplicitDisabledFilter(t *testing.T) {
	service := &typeServiceStub{}
	controller := NewController(typeexecutor.NewExecutor(stellarclient.NewTypeClient(service)))
	ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 9, TenantID: 7})
	if _, err := executeController(ctx, controller, `{ stellarTypes(page: 1, pageSize: 10, isEnable: false) { total rows { id isEnable } } }`); err != nil {
		t.Fatal(err)
	}
	if service.paged == nil || service.paged.IsEnable == nil || *service.paged.IsEnable {
		t.Fatal("explicit disabled flag was lost before the service query")
	}
}
