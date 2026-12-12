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
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	kratosHTTP "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	operlogv1 "github.com/leyramu/lersosa/api/system/service/operlog/v1"
	bffSystemClient "github.com/leyramu/lersosa/app/bff/web/internal/client/system"
	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
	aicontrollers "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai"
	aichat "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai/chat"
	aidocument "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai/document"
	aiknowledge "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai/knowledge"
	resourcecontrollers "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource"
	resourceoss "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource/oss"
	resourceossconfig "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource/ossconfig"
	stellarcontrollers "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar"
	stellarcandidate "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/candidate"
	stellarknown "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/known"
	stellartype "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/type"
	systemcontrollers "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system"
	systemclient "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/client"
	systemconfig "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/config"
	systemdept "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/dept"
	systemdictdata "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/dictdata"
	systemdicttype "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/dicttype"
	systemlogininfor "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/logininfor"
	systemmenu "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/menu"
	systemnotice "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/notice"
	systemoperlog "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/operlog"
	systempost "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/post"
	systemrole "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/role"
	systemsocial "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/social"
	systemtenant "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/tenant"
	systemtenantpackage "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/tenantpackage"
	systemuser "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/user"
	edgeInterceptor "github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/edge"
	operLogInterceptor "github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/operlog"
	timeoutInterceptor "github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/timeout"
	pkgLog "github.com/leyramu/lersosa/pkg/log"

	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/security"
)

// TestGraphQLHTTPRoutes exercises the aggregate registration and generated Proto routes.
// Executors remain nil: __typename is local and business calls must reject missing authentication.
func TestPublicConfigRouteDoesNotExist(t *testing.T) {
	cfg := &conf.Bootstrap_Server{Http: &conf.Bootstrap_Server_HTTP{}}
	logger := pkgLog.NewStdLogger(io.Discard)
	operationLog, cleanup := operLogInterceptor.NewOperationLogInterceptor(bffSystemClient.NewOperLogClient(&auditRPCStub{}), logger)
	defer cleanup()
	server, err := NewHTTPServer(cfg, nil, nil, nil, &systemcontrollers.Controllers{Config: systemconfig.NewController(nil)}, nil,
		newTestGatewayInterceptor(t), operationLog, timeoutInterceptor.NewInterceptor(cfg.GetHttp()), logger)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/system/config/public", bytes.NewBufferString(`{"query":"{ __typename }"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Lersosa-Authenticated-User-Id", "7")
	request.Header.Set("X-Lersosa-Authenticated-Tenant-Id", "8")
	response := httptest.NewRecorder()
	signTestGatewayRequest(t, request)
	server.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("retired public config route is still registered: %d %s", response.Code, response.Body.String())
	}
}

func TestGraphQLPolicyConfigurationRejectsInvalidStartupSettings(t *testing.T) {
	for _, settings := range []*conf.Bootstrap_Server_GraphQL{
		{MaxDepth: -1},
		{EnforcePersistedOperations: true},
	} {
		cfg := &conf.Bootstrap_Server{Http: &conf.Bootstrap_Server_HTTP{}, Graphql: settings}
		server, err := NewHTTPServer(cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		if err == nil || server != nil {
			t.Fatal("invalid GraphQL policy accepted at startup")
		}
	}
}

func TestGraphQLHTTPRoutes(t *testing.T) {
	server := kratosHTTP.NewServer()
	(&systemcontrollers.Controllers{
		Client:        systemclient.NewController(nil),
		Config:        systemconfig.NewController(nil),
		Dept:          systemdept.NewController(nil),
		DictData:      systemdictdata.NewController(nil),
		DictType:      systemdicttype.NewController(nil, nil),
		Menu:          systemmenu.NewController(nil),
		LoginInfor:    systemlogininfor.NewController(nil),
		Notice:        systemnotice.NewController(nil),
		OperLog:       systemoperlog.NewController(nil),
		Post:          systempost.NewController(nil),
		Role:          systemrole.NewController(nil),
		Social:        systemsocial.NewController(nil),
		Tenant:        systemtenant.NewController(nil),
		TenantPackage: systemtenantpackage.NewController(nil),
		User:          systemuser.NewController(nil),
	}).RegisterHTTP(server)
	(&resourcecontrollers.Controllers{
		Oss:       resourceoss.NewController(nil),
		OssConfig: resourceossconfig.NewController(nil),
	}).RegisterHTTP(server)
	(&stellarcontrollers.Controllers{
		Candidate: stellarcandidate.NewController(nil),
		Type:      stellartype.NewController(nil),
		Known:     stellarknown.NewController(nil),
	}).RegisterHTTP(server)
	(&aicontrollers.Controllers{
		Chat:      aichat.NewController(nil, nil),
		Document:  aidocument.NewController(nil),
		Knowledge: aiknowledge.NewController(nil, nil),
	}).RegisterHTTP(server)
	for _, path := range []string{"/v1/system/client/graphql", "/v1/system/config/graphql", "/v1/system/dept/graphql", "/v1/system/dictdata/graphql", "/v1/system/dicttype/graphql", "/v1/system/menu/graphql", "/v1/system/logininfor/graphql", "/v1/system/notice/graphql", "/v1/system/operlog/graphql", "/v1/system/post/graphql", "/v1/system/role/graphql", "/v1/system/social/graphql", "/v1/system/tenant/graphql", "/v1/system/tenantpackage/graphql", "/v1/system/user/graphql", "/v1/resource/oss/graphql", "/v1/resource/ossconfig/graphql", "/v1/stellar/candidate/graphql", "/v1/stellar/type/graphql", "/v1/stellar/known/graphql", "/v1/ai/chat/graphql", "/v1/ai/document/graphql", "/v1/ai/knowledge/graphql"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{"query":"{ __typename }"}`))
			request = request.WithContext(security.WithPrincipal(context.Background(), &security.Principal{UserID: 1, TenantID: 1}))
			request.Header.Set("Content-Type", "application/json")
			signTestGatewayRequest(t, request)
			server.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("status %d: %s", response.Code, response.Body.String())
			}
			var reply struct {
				Data struct {
					Typename string `json:"__typename"`
				} `json:"data"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &reply); err != nil {
				t.Fatal(err)
			}
			if reply.Data.Typename != "Query" {
				t.Fatalf("invalid GraphQL response: %s", response.Body.String())
			}
			// Every domain must consume the same operation policy, even for local introspection.
			limited := httptest.NewRecorder()
			oversized := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{"query":"{ a: __typename b: __typename }"}`))
			oversized.Header.Set("Content-Type", "application/json")
			ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 1, TenantID: 1})
			ctx = graphqltransport.WithExecutionPolicy(ctx, graphqltransport.ExecutionPolicy{ExpandedFieldLimit: 1})
			server.ServeHTTP(limited, oversized.WithContext(ctx))
			var rejected struct {
				Errors []json.RawMessage `json:"errors"`
				Data   json.RawMessage   `json:"data"`
			}
			if err := json.Unmarshal(limited.Body.Bytes(), &rejected); err != nil {
				t.Fatal(err)
			}
			if len(rejected.Errors) == 0 || len(rejected.Data) > 0 && string(rejected.Data) != "null" {
				t.Fatalf("domain bypassed operation budget: %s", limited.Body.String())
			}
		})
	}
	// Optional fixtures are captured by frontend API tests, then validated by the real controllers.
	directory := os.Getenv("LERSOSA_GQL_CONTRACTS_DIR")
	if directory == "" {
		return
	}
	files, err := filepath.Glob(filepath.Join(directory, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no frontend GraphQL contracts captured")
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var calls []struct {
			URL  string          `json:"url"`
			Body json.RawMessage `json:"body"`
		}
		if err := json.Unmarshal(raw, &calls); err != nil {
			t.Fatal(err)
		}
		if len(calls) == 0 {
			t.Fatalf("no calls in %s", file)
		}
		for _, call := range calls {
			t.Run(filepath.Base(file)+"/"+call.URL, func(t *testing.T) {
				response := httptest.NewRecorder()
				request := httptest.NewRequest(http.MethodPost, call.URL, bytes.NewReader(call.Body))
				request.Header.Set("Content-Type", "application/json")
				signTestGatewayRequest(t, request)
				server.ServeHTTP(response, request)
				if response.Code != http.StatusOK {
					t.Fatalf("status %d: %s", response.Code, response.Body.String())
				}
				var reply struct {
					Errors []struct {
						Message    string `json:"message"`
						Extensions struct {
							Code string `json:"code"`
						} `json:"extensions"`
					} `json:"errors"`
				}
				if err := json.Unmarshal(response.Body.Bytes(), &reply); err != nil {
					t.Fatal(err)
				}
				if len(reply.Errors) == 0 {
					t.Fatalf("business operation must require authentication: %s", response.Body.String())
				}
				for _, failure := range reply.Errors {
					if failure.Extensions.Code != "UNAUTHENTICATED" {
						t.Fatalf("frontend contract rejected by controller: %s", response.Body.String())
					}
				}
			})
		}
	}
}

type auditRPCStub struct {
	operlogv1.OperLogClient
	request *operlogv1.OperLogSaveRequest
	err     error
}

func (stub *auditRPCStub) SaveOperLog(ctx context.Context, request *operlogv1.OperLogSaveRequest, _ ...grpc.CallOption) (*operlogv1.OperLogSaveReply, error) {
	stub.request = request
	return &operlogv1.OperLogSaveReply{}, stub.err
}

func TestHTTPAssemblyWritesOperationLog(t *testing.T) {
	cfg := &conf.Bootstrap_Server{Http: &conf.Bootstrap_Server_HTTP{}}
	stub := &auditRPCStub{err: errors.New("operation log unavailable")}
	logger := pkgLog.NewStdLogger(io.Discard)
	operationLog, cleanup := operLogInterceptor.NewOperationLogInterceptor(bffSystemClient.NewOperLogClient(stub), logger)
	defer cleanup()
	server, err := NewHTTPServer(cfg, &aicontrollers.Controllers{}, &resourcecontrollers.Controllers{}, &stellarcontrollers.Controllers{}, &systemcontrollers.Controllers{}, nil, newTestGatewayInterceptor(t), operationLog, timeoutInterceptor.NewInterceptor(cfg.GetHttp()), logger)
	if err != nil {
		t.Fatal(err)
	}
	server.Handle("/v1/system/user/modify", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	request := httptest.NewRequest(http.MethodPost, "/v1/system/user/modify", nil)
	request.Header.Set("X-Lersosa-Authenticated-User-Id", "7")
	request.Header.Set("X-Lersosa-Authenticated-Tenant-Id", "8")
	request.Header.Set("X-Lersosa-Authenticated-Username", "alice")
	request.RemoteAddr = "127.0.0.1:1234"
	response := httptest.NewRecorder()
	signTestGatewayRequest(t, request)
	server.ServeHTTP(response, request)
	cleanup()
	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if stub.request == nil {
		t.Fatal("operation log was not written")
	}
	if stub.request.GetOperId() == 0 {
		t.Fatal("operation log must carry a client-generated oper id")
	}
	if err := stub.request.GetOperTime().CheckValid(); err != nil {
		t.Fatalf("operation log must carry a valid operation time: %v", err)
	}
	want := &operlogv1.OperLogSaveRequest{
		OperId: stub.request.GetOperId(), Title: "user", BusinessType: "update", Method: "/v1/system/user/modify",
		RequestMethod: "POST", OperatorType: "manage", OperName: "alice",
		OperUrl: "/v1/system/user/modify", OperIp: "127.0.0.1", Status: "success",
		CostTime: stub.request.GetCostTime(),
		OperTime: stub.request.GetOperTime(),
	}
	if !proto.Equal(stub.request, want) {
		t.Fatalf("audit request = %v, want %v", stub.request, want)
	}
	healthRequest := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthRequest.Header = request.Header.Clone()
	healthResponse := httptest.NewRecorder()
	server.ServeHTTP(healthResponse, healthRequest)
	if healthResponse.Code != http.StatusNotFound {
		t.Fatalf("removed health endpoint returned %d, want 404", healthResponse.Code)
	}
}

var gatewayTestKey = sync.OnceValues(func() (*rsa.PrivateKey, error) { return rsa.GenerateKey(rand.Reader, 2048) })

type gatewayTestNonces struct{}

func (gatewayTestNonces) Consume(context.Context, string, time.Duration) (bool, error) {
	return true, nil
}
func newTestGatewayInterceptor(t *testing.T) *edgeInterceptor.Interceptor {
	t.Helper()
	key, err := gatewayTestKey()
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := security.NewGatewayAssertionVerifier(security.GatewayAssertionConfig{Issuer: "test-auth", VerificationKeys: map[string]*rsa.PublicKey{"test": &key.PublicKey}, Nonces: gatewayTestNonces{}})
	if err != nil {
		t.Fatal(err)
	}
	return edgeInterceptor.NewInterceptor(verifier)
}
func signTestGatewayRequest(t *testing.T, request *http.Request) {
	t.Helper()
	if request.Header.Get("X-Lersosa-Authenticated-User-Id") == "" {
		return
	}
	t.Setenv("LERSOSA_INTERNAL_SERVICE_TOKEN", "test-only-service-credential")
	user, err := strconv.ParseInt(request.Header.Get("X-Lersosa-Authenticated-User-Id"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := strconv.ParseInt(request.Header.Get("X-Lersosa-Authenticated-Tenant-Id"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	principal := &security.Principal{UserID: user, TenantID: tenant, ClientID: 9, Username: request.Header.Get("X-Lersosa-Authenticated-Username")}
	key, err := gatewayTestKey()
	if err != nil {
		t.Fatal(err)
	}
	issuer, err := security.NewJWTIssuer(security.JWTConfig{Issuer: "test-auth", Audience: "lersosa-api", KeyID: "test", PrivateKey: key, AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := security.NewGatewayAssertionSigner(issuer).Sign(principal, security.GatewayRequest{Method: request.Method, EscapedPath: request.URL.EscapedPath(), Query: request.URL.Query()})
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set(security.HeaderGatewayAssertion, raw)
}
