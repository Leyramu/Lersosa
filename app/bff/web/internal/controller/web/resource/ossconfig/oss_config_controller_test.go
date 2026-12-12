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

package ossconfig

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/resource/ossconfig/v1"

	resv1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"

	resourceclient "github.com/leyramu/lersosa/app/bff/web/internal/client/resource"

	ossconfigexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/resource/ossconfig"
	"github.com/leyramu/lersosa/pkg/security"
)

type ossConfigServiceStub struct {
	resv1.OssConfigClient
	paged    *resv1.OssConfigPageRequest
	saved    *resv1.OssConfigSaveRequest
	modified *resv1.OssConfigModifyRequest
	removed  *resv1.OssConfigRemoveRequest
}

func (s *ossConfigServiceStub) GetOssConfig(_ context.Context, request *resv1.OssConfigGetRequest, _ ...grpc.CallOption) (*resv1.OssConfigGetReply, error) {
	return &resv1.OssConfigGetReply{OssConfigId: request.GetOssConfigId(), ConfigKey: "key", AccessKey: "access", SecretKey: "top-secret", BucketName: "bucket", Endpoint: "host", AccessPolicy: "private", IsEnable: true, Service: "S3"}, nil
}

func (s *ossConfigServiceStub) PageOssConfig(_ context.Context, request *resv1.OssConfigPageRequest, _ ...grpc.CallOption) (*resv1.OssConfigPageReply, error) {
	s.paged = request
	return &resv1.OssConfigPageReply{Rows: []*resv1.OssConfigPageReply_OssConfig{{OssConfigId: 9223372036854775807, ConfigKey: "key", AccessKey: "access", SecretKey: "top-secret", BucketName: "bucket", Endpoint: "host", AccessPolicy: "private", IsEnable: true, Service: "S3"}}, Total: 1}, nil
}

func (s *ossConfigServiceStub) SaveOssConfig(_ context.Context, request *resv1.OssConfigSaveRequest, _ ...grpc.CallOption) (*resv1.OssConfigSaveReply, error) {
	s.saved = request
	return &resv1.OssConfigSaveReply{}, nil
}

func (s *ossConfigServiceStub) ModifyOssConfig(_ context.Context, request *resv1.OssConfigModifyRequest, _ ...grpc.CallOption) (*resv1.OssConfigModifyReply, error) {
	s.modified = request
	return &resv1.OssConfigModifyReply{}, nil
}

func (s *ossConfigServiceStub) RemoveOssConfig(_ context.Context, request *resv1.OssConfigRemoveRequest, _ ...grpc.CallOption) (*resv1.OssConfigRemoveReply, error) {
	s.removed = request
	return &resv1.OssConfigRemoveReply{}, nil
}

func (s *ossConfigServiceStub) GetDefaultOssConfig(_ context.Context, _ *resv1.OssConfigGetDefaultRequest, _ ...grpc.CallOption) (*resv1.OssConfigGetDefaultReply, error) {
	return &resv1.OssConfigGetDefaultReply{OssConfigId: 1, ConfigKey: "key", AccessKey: "access", SecretKey: "top-secret", BucketName: "bucket", Endpoint: "host", AccessPolicy: "private", IsEnable: true, Service: "S3"}, nil
}

func TestControllerOssConfigGraphQL(t *testing.T) {
	service := &ossConfigServiceStub{}
	controller := NewController(ossconfigexecutor.NewExecutor(resourceclient.NewOssConfigClient(service)))
	var _ bffv1.OssConfigServer = controller
	ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 9, TenantID: 7})
	for _, query := range []string{
		`{ ossConfig(id: "9223372036854775807") { id configKey } }`,
		`{ ossConfigs(page: 1, pageSize: 10, isEnable: false) { total rows { id configKey } } }`,
		`{ defaultOssConfig { id configKey } }`,
		`mutation { saveOssConfig(input: {configKey: "key", accessKey: "access", secretKey: "top-secret", bucketName: "bucket", endpoint: "host", accessPolicy: "private", isHttps: true, isDefault: true, isEnable: false, service: "S3"}) }`,
		`mutation { modifyOssConfig(input: {id: "9223372036854775807", configKey: "key", accessKey: "access", secretKey: "top-secret", bucketName: "bucket", endpoint: "host", accessPolicy: "private", isHttps: true, isDefault: true, isEnable: false, service: "S3"}) }`,
		`mutation { removeOssConfigs(ids: ["9223372036854775807"]) }`,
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
		if strings.Contains(string(reply.GetData()), "top-secret") || strings.Contains(string(reply.GetData()), "access") {
			t.Fatalf("credential leaked: %s", reply)
		}
	}
	if service.paged.IsEnable == nil || *service.paged.IsEnable || service.modified.IsEnable == nil || *service.modified.IsEnable {
		t.Fatalf("explicit false lost: page=%v modify=%v", service.paged.IsEnable, service.modified.IsEnable)
	}
	if service.saved.GetSecretKey() != "top-secret" || service.modified.GetOssConfigId() != 9223372036854775807 || service.removed.GetOssConfigs()[0].GetOssConfigId() != 9223372036854775807 {
		t.Fatalf("lost config data: %+v %+v %+v %+v", service.paged, service.saved, service.modified, service.removed)
	}
	reply, err := executeController(ctx, controller, `{ ossConfig(id: "1") { accessKey secretKey } }`)
	if err != nil {
		t.Fatal(err)
	}
	config := asMap(asMap(replyMap(reply)["data"])["ossConfig"])
	if config["accessKey"] != "access" || config["secretKey"] != "top-secret" {
		t.Fatal("configuration credentials were not returned for editing")
	}
	if _, err := executeController(context.Background(), controller, `{ ossConfig(id: "1") { accessKey secretKey } }`); err == nil || !strings.Contains(err.Error(), "UNAUTHENTICATED") {
		t.Fatal("anonymous credential read accepted")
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

// replyMap 将 HttpBody 响应体解析为通用 map。
func replyMap(reply *httpbody.HttpBody) map[string]any {
	var out map[string]any
	_ = json.Unmarshal(reply.GetData(), &out)
	return out
}
