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

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/known/timestamppb"

	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	featurev1 "github.com/leyramu/lersosa/api/gen/service/feature/v1"
	pagev1 "github.com/leyramu/lersosa/api/gen/service/page/v1"
	tablev1 "github.com/leyramu/lersosa/api/gen/service/table/v1"
	targetv1 "github.com/leyramu/lersosa/api/gen/service/target/v1"
	templatev1 "github.com/leyramu/lersosa/api/gen/service/template/v1"
	genclient "github.com/leyramu/lersosa/app/bff/web/internal/client/gen"
	systemclient "github.com/leyramu/lersosa/app/bff/web/internal/client/system"
	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
	gencontrollers "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen"
	featurecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/feature"
	pagecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/page"
	tablecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/table"
	targetcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/target"
	templatecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/template"
	featureexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/feature"
	pageexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/page"
	tableexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/table"
	targetexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/target"
	templateexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/template"
	"github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/operlog"
	"github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/timeout"
	pkglog "github.com/leyramu/lersosa/pkg/log"
)

const genTestID int64 = 9007199254740993

type genRPCStub struct {
	tablev1.TableClient
	targetv1.TargetClient
	featurev1.FeatureClient
	templatev1.TemplateClient
	pagev1.PageClient
	t               *testing.T
	calls           int
	target          *targetv1.TargetSaveRequest
	page            *pagev1.PageSaveRequest
	feature         *featurev1.FeatureSaveRequest
	template        *templatev1.TemplateSaveRequest
	imported        *tablev1.TableImportRequest
	initializeOrder []string
}

func (s *genRPCStub) ListTables(_ context.Context, r *tablev1.TableListRequest, _ ...grpc.CallOption) (*tablev1.TableListReply, error) {
	s.calls++
	if r.PageNum != 1 || r.PageSize != 20 {
		s.t.Fatalf("pagination defaults: %v", r)
	}
	metadata, _ := structpb.NewStruct(map[string]any{"api_key": "private", "comment": "visible"})
	return &tablev1.TableListReply{Rows: []*tablev1.TableData{{Id: genTestID, TableName: "orders", IsEnable: true, Metadata: metadata}}, Total: genTestID}, nil
}

func (s *genRPCStub) GetTarget(_ context.Context, r *targetv1.TargetGetRequest, _ ...grpc.CallOption) (*targetv1.TargetGetReply, error) {
	s.calls++
	return &targetv1.TargetGetReply{Target: &targetv1.TargetData{Id: r.Id, IsEnable: true, OutputPath: "orders"}, Fields: []*targetv1.TargetFieldMapping{{Id: genTestID, ColumnId: genTestID, Usages: []*targetv1.TargetFieldUsage{{UsageContext: "proto", IsEnabled: true, UiComponent: "Input"}}}}, FeatureBindings: []*targetv1.TargetFeatureBinding{{FeatureId: genTestID, IsEnabled: true}}}, nil
}

func (s *genRPCStub) ListFeatures(context.Context, *featurev1.FeatureListRequest, ...grpc.CallOption) (*featurev1.FeatureListReply, error) {
	s.calls++
	return &featurev1.FeatureListReply{Rows: []*featurev1.FeatureData{{Id: genTestID, FeatureCode: "entity", IsEnable: true}}}, nil
}

func (s *genRPCStub) ListTemplates(context.Context, *templatev1.TemplateListRequest, ...grpc.CallOption) (*templatev1.TemplateListReply, error) {
	s.calls++
	return &templatev1.TemplateListReply{Rows: []*templatev1.TemplateData{{Id: genTestID, FeatureId: genTestID, ModelVersion: "1.0.0", IsEnable: true, TemplateCode: "entity", SourcePath: "go/entity.tmpl"}}}, nil
}

func (s *genRPCStub) GetPage(_ context.Context, r *pagev1.PageGetRequest, _ ...grpc.CallOption) (*pagev1.PageGetReply, error) {
	s.calls++
	return &pagev1.PageGetReply{Page: &pagev1.PageData{Id: r.Id, Components: []*pagev1.PageComponentData{{Id: genTestID, ComponentCode: "form", Fields: []*pagev1.PageFieldData{{Id: genTestID, FieldMappingId: genTestID, IsReadonly: true}}}}, Actions: []*pagev1.PageActionData{{Id: genTestID, ApiOperation: "listOrders"}}}}, nil
}

func (s *genRPCStub) SaveTarget(_ context.Context, r *targetv1.TargetSaveRequest, _ ...grpc.CallOption) (*targetv1.TargetSaveReply, error) {
	s.calls++
	s.target = r
	return &targetv1.TargetSaveReply{}, nil
}

func (s *genRPCStub) SavePage(_ context.Context, r *pagev1.PageSaveRequest, _ ...grpc.CallOption) (*pagev1.PageSaveReply, error) {
	s.calls++
	s.page = r
	return &pagev1.PageSaveReply{}, nil
}

func (s *genRPCStub) SaveFeature(_ context.Context, r *featurev1.FeatureSaveRequest, _ ...grpc.CallOption) (*featurev1.FeatureSaveReply, error) {
	s.calls++
	s.feature = r
	return &featurev1.FeatureSaveReply{}, nil
}

func (s *genRPCStub) SaveTemplate(_ context.Context, r *templatev1.TemplateSaveRequest, _ ...grpc.CallOption) (*templatev1.TemplateSaveReply, error) {
	s.calls++
	s.template = r
	return &templatev1.TemplateSaveReply{}, nil
}

func (s *genRPCStub) ImportTable(_ context.Context, r *tablev1.TableImportRequest, _ ...grpc.CallOption) (*tablev1.TableImportReply, error) {
	s.calls++
	s.imported = r
	return &tablev1.TableImportReply{}, nil
}

func (s *genRPCStub) InitializeFeatures(context.Context, *featurev1.FeatureInitializeRequest, ...grpc.CallOption) (*featurev1.FeatureInitializeReply, error) {
	s.calls++
	s.initializeOrder = append(s.initializeOrder, "feature")
	return &featurev1.FeatureInitializeReply{}, nil
}

func (s *genRPCStub) InitializeTemplates(context.Context, *templatev1.TemplateInitializeRequest, ...grpc.CallOption) (*templatev1.TemplateInitializeReply, error) {
	s.calls++
	s.initializeOrder = append(s.initializeOrder, "template")
	return &templatev1.TemplateInitializeReply{}, nil
}

func newGenHTTPServer(t *testing.T) (*kratoshttp.Server, *genRPCStub, *auditRPCStub, func()) {
	t.Helper()
	stub := &genRPCStub{t: t}
	client := genclient.NewClient(stub, stub, stub, stub, stub)
	controllers := gencontrollers.NewControllers(tablecontroller.NewController(tableexecutor.NewExecutor(client)), targetcontroller.NewController(targetexecutor.NewExecutor(client)), featurecontroller.NewController(featureexecutor.NewExecutor(client)), templatecontroller.NewController(templateexecutor.NewExecutor(client)), pagecontroller.NewController(pageexecutor.NewExecutor(client)), nil)
	cfg := &conf.Bootstrap_Server{Http: &conf.Bootstrap_Server_HTTP{}}
	logger := pkglog.NewStdLogger(io.Discard)
	audit := &auditRPCStub{}
	operationLog, cleanup := operlog.NewOperationLogInterceptor(systemclient.NewOperLogClient(audit), logger)
	server, err := NewHTTPServer(cfg, nil, nil, nil, nil, controllers, newTestGatewayInterceptor(t), operationLog, timeout.NewInterceptor(cfg.Http), logger)
	if err != nil {
		cleanup()
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	return server, stub, audit, cleanup
}

func genRequest(t *testing.T, server *kratoshttp.Server, path, query string, authenticated bool) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if authenticated {
		request.Header.Set("X-Lersosa-Authenticated-User-Id", "9007199254740993")
		request.Header.Set("X-Lersosa-Authenticated-Tenant-Id", "9007199254740995")
		request.Header.Set("X-Lersosa-Authenticated-Username", "alice")
	}
	response := httptest.NewRecorder()
	signTestGatewayRequest(t, request)
	server.ServeHTTP(response, request)
	return response
}

func requireGenSuccess(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	var body struct {
		Errors []json.RawMessage `json:"errors"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid GraphQL response: %v %s", err, response.Body.String())
	}
	if response.Code != http.StatusOK || len(body.Errors) > 0 {
		t.Fatalf("GraphQL failure: %d %s", response.Code, response.Body.String())
	}
}

func TestGenHTTPAssemblyTypedRoutesAndAuthentication(t *testing.T) {
	server, stub, _, _ := newGenHTTPServer(t)
	for _, item := range []struct{ domain, query, expected string }{
		{"table", `{ tables { rows { id tableName metadata columns { id } } total } }`, `"total":"9007199254740993"`},
		{"target", `{ target(id:"9007199254740993") { target { id outputPath } fields { columnId usages { usageContext uiComponent } } } }`, `"uiComponent":"Input"`},
		{"feature", `{ features { id featureCode dependencies } }`, `"featureCode":"entity"`},
		{"template", `{ templates { id templateCode sourcePath } }`, `"sourcePath":"go/entity.tmpl"`},
		{"page", `{ page(id:"9007199254740993") { id components { fields { fieldMappingId isReadonly } } actions { apiOperation } } }`, `"apiOperation":"listOrders"`},
	} {
		t.Run(item.domain, func(t *testing.T) {
			path := "/v1/gen/" + item.domain + "/graphql"
			before := stub.calls
			unauthenticated := genRequest(t, server, path, item.query, false)
			if unauthenticated.Code != http.StatusUnauthorized || stub.calls != before {
				t.Fatalf("unauthenticated RPC: %d %s", unauthenticated.Code, unauthenticated.Body.String())
			}
			response := genRequest(t, server, path, item.query, true)
			requireGenSuccess(t, response)
			if stub.calls != before+1 || !strings.Contains(response.Body.String(), item.expected) {
				t.Fatalf("lost typed fields: %s", response.Body.String())
			}
			for _, private := range []string{"private", "artifactUri", "configSnapshot"} {
				if strings.Contains(response.Body.String(), private) {
					t.Fatalf("private field leaked: %s", response.Body.String())
				}
			}
		})
	}
	for _, path := range []string{"/gen/codegen/graphql", "/gen/gentable/graphql", "/gen/dbtable/graphql", "/v1/gen/job/graphql"} {
		response := genRequest(t, server, path, `{ __typename }`, true)
		if response.Code != http.StatusNotFound {
			t.Fatalf("retired route registered: %s", path)
		}
	}
}

func TestGenHTTPDoesNotExposeRetiredJobDownload(t *testing.T) {
	server, stub, _, _ := newGenHTTPServer(t)
	request := httptest.NewRequest(http.MethodGet, "/v1/gen/job/download/9007199254740993", nil)
	request.Header.Set("X-Lersosa-Authenticated-User-Id", "9007199254740993")
	request.Header.Set("X-Lersosa-Authenticated-Tenant-Id", "9007199254740995")
	request.Header.Set("X-Lersosa-Authenticated-Username", "alice")
	response := httptest.NewRecorder()
	signTestGatewayRequest(t, request)
	server.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound || stub.calls != 0 {
		t.Fatalf("retired job download reached service: %d calls=%d", response.Code, stub.calls)
	}
}

func TestGenHTTPWritesTypedGraphsDefaultsAndAudit(t *testing.T) {
	server, stub, audit, cleanup := newGenHTTPServer(t)
	for _, item := range []struct{ domain, query, field string }{
		{"table", `mutation { importTable(dataName:"main",tableName:"orders") }`, "importTable"},
		{"target", `mutation { saveTarget(input:{target:{id:"9007199254740993",tableId:"9007199254740993",targetName:"Orders",language:"go"},domain:{entityName:"Order"},fields:[{columnId:"9007199254740993",fieldName:"id",typeName:"int64",usages:[{usageContext:"proto",options:{number:1}}]}],featureBindings:[{featureId:"9007199254740993"}]}) }`, "saveTarget"},
		{"feature", `mutation { saveFeature(input:{featureCode:"entity",featureName:"Entity"}) }`, "saveFeature"},
		{"template", `mutation { saveTemplate(input:{templateCode:"entity",templateName:"Entity",featureId:"9007199254740993",modelVersion:"1.0.0",sourcePath:"go/entity.tmpl"}) }`, "saveTemplate"},
		{"page", `mutation { savePage(input:{targetId:"9007199254740993",pageCode:"orders",pageType:"list",components:[{componentCode:"form",componentType:"form",fields:[{fieldMappingId:"9007199254740993",isReadonly:true}]}],actions:[{actionCode:"list",apiOperation:"listOrders"}]}) }`, "savePage"},
	} {
		response := genRequest(t, server, "/v1/gen/"+item.domain+"/graphql", item.query, true)
		requireGenSuccess(t, response)
		if !strings.Contains(response.Body.String(), `"`+item.field+`":true`) {
			t.Fatalf("write result: %s", response.Body.String())
		}
	}
	if stub.target.Target.TableId != genTestID || !stub.target.Target.GetIsEnable() || stub.target.Fields[0].ColumnId != genTestID || stub.target.Fields[0].Usages[0].Options.AsMap()["number"] != float64(1) || stub.target.FeatureBindings[0].FeatureId != genTestID {
		t.Fatalf("target graph lost: %v", stub.target)
	}
	if stub.page.Components[0].Fields[0].FieldMappingId != genTestID || !stub.page.Components[0].Fields[0].IsReadonly || stub.page.Actions[0].ApiOperation != "listOrders" {
		t.Fatalf("page graph lost: %v", stub.page)
	}
	if !stub.feature.GetIsEnable() || !stub.template.GetIsEnable() {
		t.Fatalf("registry defaults: %v %v", stub.feature, stub.template)
	}
	if stub.feature.CreateDept != nil || stub.template.CreateDept != nil || stub.page.CreateDept != nil || stub.imported.CreateDept != nil {
		t.Fatal("BFF must omit department audit data absent from the trusted principal")
	}
	for _, item := range []struct {
		user             int64
		created, updated *timestamppb.Timestamp
	}{
		{stub.feature.CreateBy, stub.feature.CreateTime, stub.feature.UpdateTime},
		{stub.template.CreateBy, stub.template.CreateTime, stub.template.UpdateTime},
		{stub.page.CreateBy, stub.page.CreateTime, stub.page.UpdateTime},
		{stub.imported.CreateBy, stub.imported.CreateTime, stub.imported.UpdateTime},
	} {
		if item.user != genTestID {
			t.Fatalf("untrusted audit user: %d", item.user)
		}
		for _, value := range []*timestamppb.Timestamp{item.created, item.updated} {
			if err := value.CheckValid(); err != nil {
				t.Fatalf("missing audit time: %v", value)
			}
		}
	}
	response := genRequest(t, server, "/v1/gen/template/graphql", `mutation { initializeTemplates }`, true)
	requireGenSuccess(t, response)
	if strings.Join(stub.initializeOrder, ",") != "template" {
		t.Fatalf("registry initialization order: %v", stub.initializeOrder)
	}
	cleanup()
	if audit.request == nil || !strings.Contains(audit.request.Method, "initializeTemplates") || audit.request.Status != "success" {
		t.Fatalf("GraphQL audit missing: %v", audit.request)
	}
}

func TestGenHTTPUsesDatabaseFieldsAndPreservesFalse(t *testing.T) {
	server, stub, _, _ := newGenHTTPServer(t)
	for _, item := range []struct{ domain, query, expected string }{
		{"table", `{ tables { rows { isEnable } } }`, `"isEnable":true`},
		{"feature", `{ features { isEnable } }`, `"isEnable":true`},
		{"template", `{ templates { modelVersion isEnable } }`, `"modelVersion":"1.0.0"`},
		{"target", `{ target(id:"9007199254740993") { target { isEnable } featureBindings { isEnabled } fields { usages { isEnabled } } } }`, `"isEnabled":true`},
	} {
		response := genRequest(t, server, "/v1/gen/"+item.domain+"/graphql", item.query, true)
		requireGenSuccess(t, response)
		if !strings.Contains(response.Body.String(), item.expected) {
			t.Fatalf("database field lost: %s", response.Body.String())
		}
	}
	for _, item := range []struct{ domain, query string }{
		{"feature", `mutation { saveFeature(input:{featureCode:"entity",featureName:"Entity",isEnable:false}) }`},
		{"template", `mutation { saveTemplate(input:{templateCode:"entity",templateName:"Entity",featureId:"9007199254740993",modelVersion:"1.0.0",sourcePath:"go/entity.tmpl",isEnable:false}) }`},
		{"target", `mutation { saveTarget(input:{target:{tableId:"9007199254740993",targetName:"Orders",language:"go",isEnable:false},domain:{entityName:"Order"},featureBindings:[{featureId:"9007199254740993",isEnabled:false}]}) }`},
	} {
		requireGenSuccess(t, genRequest(t, server, "/v1/gen/"+item.domain+"/graphql", item.query, true))
	}
	if stub.feature.IsEnable == nil || *stub.feature.IsEnable || stub.template.IsEnable == nil || *stub.template.IsEnable || stub.target.Target.IsEnable == nil || *stub.target.Target.IsEnable || stub.target.FeatureBindings[0].IsEnabled {
		t.Fatal("explicit false was replaced by a default")
	}
	for _, item := range []struct{ domain, query string }{
		{"feature", `{ features { status } }`},
		{"template", `{ templates { version } }`},
		{"target", `{ target(id:"9007199254740993") { featureBindings { enabled } } }`},
	} {
		before := stub.calls
		response := genRequest(t, server, "/v1/gen/"+item.domain+"/graphql", item.query, true)
		if !strings.Contains(response.Body.String(), `"errors"`) || stub.calls != before {
			t.Fatal("obsolete alias reached RPC")
		}
	}
}

func TestGenHTTPRejectsUnsafeInput(t *testing.T) {
	server, stub, _, _ := newGenHTTPServer(t)
	for _, item := range []struct{ domain, query string }{
		{"table", `{ tables(pageSize:0) { total } }`},
		{"target", `mutation { saveTarget(input:{target:{tableId:"9007199254740993",targetName:"Orders",language:"go",outputPath:"../outside"}}) }`},
		{"target", `mutation { saveTarget(input:{target:{tableId:"9007199254740993",targetName:"Orders",language:"go"},fields:[{columnId:"-1",fieldName:"id",typeName:"int64"}]}) }`},
		{"feature", `mutation { saveFeature(input:{featureCode:"entity",featureName:"Entity",createBy:"9007199254740993"}) }`},
	} {
		before := stub.calls
		response := genRequest(t, server, "/v1/gen/"+item.domain+"/graphql", item.query, true)
		if stub.calls != before || !strings.Contains(response.Body.String(), `"errors"`) {
			t.Fatalf("unsafe input reached RPC: %s", response.Body.String())
		}
	}
}
