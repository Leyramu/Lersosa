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

package oss

import (
	"context"
	"encoding/json"
	"testing"

	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/resource/oss/v1"

	resv1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"

	resourceclient "github.com/leyramu/lersosa/app/bff/web/internal/client/resource"

	ossexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/resource/oss"
	"github.com/leyramu/lersosa/pkg/security"
)

type ossServiceStub struct {
	resv1.OssClient
	paged    *resv1.OssPageRequest
	modified *resv1.OssModifyRequest
	removed  *resv1.OssRemoveRequest
}

func (s *ossServiceStub) GetOss(_ context.Context, request *resv1.OssGetRequest, _ ...grpc.CallOption) (*resv1.OssGetReply, error) {
	return &resv1.OssGetReply{OssId: request.GetOssId(), ObjectKey: "key", FileName: "name", OriginalName: "original", FileSuffix: "txt", Url: "https://example.test/file", FileSize: 9223372036854775807, IsEnable: true, Service: "S3"}, nil
}

func (s *ossServiceStub) PageOss(_ context.Context, request *resv1.OssPageRequest, _ ...grpc.CallOption) (*resv1.OssPageReply, error) {
	s.paged = request
	return &resv1.OssPageReply{Rows: []*resv1.OssPageReply_Oss{{OssId: 9223372036854775807, ObjectKey: "key", FileName: "name", OriginalName: "original", FileSuffix: "txt", Url: "https://example.test/file", FileSize: 9223372036854775807, IsEnable: true, Service: "S3"}}, Total: 1}, nil
}

func (s *ossServiceStub) ModifyOss(_ context.Context, request *resv1.OssModifyRequest, _ ...grpc.CallOption) (*resv1.OssModifyReply, error) {
	s.modified = request
	return &resv1.OssModifyReply{}, nil
}

func (s *ossServiceStub) RemoveOss(_ context.Context, request *resv1.OssRemoveRequest, _ ...grpc.CallOption) (*resv1.OssRemoveReply, error) {
	s.removed = request
	return &resv1.OssRemoveReply{}, nil
}

func TestControllerOssMetadataGraphQL(t *testing.T) {
	service := &ossServiceStub{}
	controller := NewController(ossexecutor.NewExecutor(resourceclient.NewOssClient(service)))
	var _ bffv1.OssServer = controller
	ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 9, TenantID: 7})
	for _, query := range []string{
		`{ oss(id: "9223372036854775807") { id fileSize url } }`,
		`{ osses(page: 1, pageSize: 10, isEnable: false) { total rows { id fileSize } } }`,
		`mutation { modifyOss(input: {id: "9223372036854775807", fileName: "name", originalName: "original", fileSuffix: "txt", url: "https://example.test/file", fileSize: "9223372036854775807", isEnable: false, service: "S3"}) }`,
		`mutation { removeOsses(ids: ["9223372036854775807"]) }`,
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
	}
	if service.paged.IsEnable == nil || *service.paged.IsEnable || service.modified.IsEnable == nil || *service.modified.IsEnable {
		t.Fatalf("explicit false lost: page=%v modify=%v", service.paged.IsEnable, service.modified.IsEnable)
	}
	if service.modified.GetFileSize() != 9223372036854775807 || service.removed.GetOsses()[0].GetOssId() != 9223372036854775807 {
		t.Fatalf("lost metadata: %+v %+v %+v", service.paged, service.modified, service.removed)
	}
}

// gqlBody 将 GraphQL 请求字段包装为 HttpBody。
func gqlBody(fields map[string]any) (*httpbody.HttpBody, error) {
	data, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	return &httpbody.HttpBody{ContentType: "application/json", Data: data}, nil
}

// replyMap 将 HttpBody 响应体解析为通用 map。
func replyMap(reply *httpbody.HttpBody) map[string]any {
	var out map[string]any
	_ = json.Unmarshal(reply.GetData(), &out)
	return out
}
