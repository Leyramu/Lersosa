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

package known

import (
	"context"
	"encoding/json"
	"testing"

	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/stellar/known/v1"
	sysv1 "github.com/leyramu/lersosa/api/stellar/service/known/v1"
	stellarclient "github.com/leyramu/lersosa/app/bff/web/internal/client/stellar"
	knownexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/known"
	"github.com/leyramu/lersosa/pkg/security"
)

// graphqlRequest 将查询文档包装为 GraphQL HttpBody 请求体。
func graphqlRequest(query string) *httpbody.HttpBody {
	data, _ := json.Marshal(map[string]any{"query": query})
	return &httpbody.HttpBody{ContentType: "application/json", Data: data}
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

type serviceStub struct {
	sysv1.KnownClient
	paged    *sysv1.KnownPageRequest
	saved    *sysv1.KnownSaveRequest
	modified *sysv1.KnownModifyRequest
	removed  *sysv1.KnownRemoveRequest
}

func (s *serviceStub) GetKnown(_ context.Context, request *sysv1.KnownGetRequest, _ ...grpc.CallOption) (*sysv1.KnownGetReply, error) {
	return &sysv1.KnownGetReply{KnownId: request.GetKnownId()}, nil
}

func (s *serviceStub) PageKnown(_ context.Context, request *sysv1.KnownPageRequest, _ ...grpc.CallOption) (*sysv1.KnownPageReply, error) {
	s.paged = request
	return &sysv1.KnownPageReply{Rows: []*sysv1.KnownPageReply_Known{{KnownId: 9223372036854775807}, {KnownId: 2}}, Total: 2}, nil
}

func (s *serviceStub) SaveKnown(_ context.Context, request *sysv1.KnownSaveRequest, _ ...grpc.CallOption) (*sysv1.KnownSaveReply, error) {
	s.saved = request
	return &sysv1.KnownSaveReply{}, nil
}

func (s *serviceStub) ModifyKnown(_ context.Context, request *sysv1.KnownModifyRequest, _ ...grpc.CallOption) (*sysv1.KnownModifyReply, error) {
	s.modified = request
	return &sysv1.KnownModifyReply{}, nil
}

func (s *serviceStub) RemoveKnown(_ context.Context, request *sysv1.KnownRemoveRequest, _ ...grpc.CallOption) (*sysv1.KnownRemoveReply, error) {
	s.removed = request
	return &sysv1.KnownRemoveReply{}, nil
}

func TestControllerGraphQL(t *testing.T) {
	service := &serviceStub{}
	controller := NewController(knownexecutor.NewExecutor(stellarclient.NewKnownClient(service)))
	var _ bffv1.KnownServer = controller
	ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 9, TenantID: 7})
	for _, query := range []string{
		`{ stellarKnown(id: "9223372036854775807") { id } }`,
		`{ stellarKnowns(page: 1, pageSize: 10) { total rows { id } } }`,
		`mutation { saveStellarKnown(input: {sourceCatalog: "value", sourceObjectID: "value", name: "value", raDeg: 1.5, decDeg: 1.5, isEnable: true}) }`,
		`mutation { modifyStellarKnown(input: {id: "9223372036854775807", sourceCatalog: "value", sourceObjectID: "value", name: "value", raDeg: 1.5, decDeg: 1.5, isEnable: true}) }`,
		`mutation { removeStellarKnowns(ids: ["9223372036854775807"]) }`,
	} {
		reply, err := controller.ExecuteGraphQL(ctx, graphqlRequest(query))
		if err != nil {
			t.Fatal(err)
		}
		out := replyMap(reply)
		if errors := out["errors"]; errors != nil {
			t.Fatalf("%s: %v", query, errors)
		}
		if query == `{ stellarKnowns(page: 1, pageSize: 10) { total rows { id } } }` {
			page := asMap(asMap(out["data"])["stellarKnowns"])
			if page["total"] != float64(2) || len(asSlice(page["rows"])) != 2 {
				t.Fatalf("paged rows lost: %v", page)
			}
		}
	}
	if service.paged.GetPageSize() != 0 || service.saved == nil || service.modified.GetKnownId() == 0 || service.removed.GetIds()[0] != 9223372036854775807 {
		t.Fatalf("lost downstream calls: %+v %+v %+v %+v", service.paged, service.saved, service.modified, service.removed)
	}
}
