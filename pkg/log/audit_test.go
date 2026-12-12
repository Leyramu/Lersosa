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

package log

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	gql "github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/executor"
	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"google.golang.org/genproto/googleapis/api/httpbody"

	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
)

type operLogWriterStub struct {
	records []*AuditRecord
	err     error
}

func (stub *operLogWriterStub) Write(_ context.Context, record *AuditRecord) error {
	stub.records = append(stub.records, record)
	return stub.err
}

func TestAuditHTTPFilterWritesAuthenticatedMutation(t *testing.T) {
	writer := &operLogWriterStub{}
	logger := NewAuditLogger(writer, resolveAuditActor, NewStdLogger(io.Discard))
	t.Cleanup(logger.Close)
	filter := AuditHTTPFilter(logger)
	handler := filter(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodPost, "/v1/system/user/modify", nil)
	request = request.WithContext(withAuditActor(request.Context(), &auditActor{
		UserID: 7, TenantID: 8, Username: "alice",
	}))

	handler.ServeHTTP(httptest.NewRecorder(), request)

	logger.Close()
	if len(writer.records) != 1 {
		t.Fatalf("expected one audit record, got %d", len(writer.records))
	}
	record := writer.records[0]
	if record.TenantID != 8 || record.OperName != "alice" || record.BusinessType != "update" {
		t.Fatalf("unexpected audit record: %+v", record)
	}
}

func TestAuditHTTPFilterSkipsPostQueryAndAnonymousMutation(t *testing.T) {
	writer := &operLogWriterStub{}
	logger := NewAuditLogger(writer, resolveAuditActor, NewStdLogger(io.Discard))
	t.Cleanup(logger.Close)
	handler := AuditHTTPFilter(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	query := httptest.NewRequest(http.MethodPost, "/v1/system/user/page", nil)
	query = query.WithContext(withAuditActor(query.Context(), &auditActor{
		UserID: 7, TenantID: 8, Username: "alice",
	}))
	handler.ServeHTTP(httptest.NewRecorder(), query)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/v1/system/user/modify", nil))

	logger.Close()
	if len(writer.records) != 0 {
		t.Fatalf("unexpected audit records: %+v", writer.records)
	}
}

type graphQLAuditResolver struct{}

type graphQLAuditService struct{ schema *executor.Executor }

func (service *graphQLAuditService) ExecuteGraphQL(ctx context.Context, request *httpbody.HttpBody) (*httpbody.HttpBody, error) {
	return graphqltransport.ExecuteGQLGen(ctx, service.schema, request)
}

// Only the domain callback is a double; parsing and operation dispatch use gqlgen.
type auditExecutableSchema struct{}

func (auditExecutableSchema) Schema() *ast.Schema {
	boolean := &ast.Definition{Kind: ast.Scalar, Name: "Boolean"}
	query := &ast.Definition{Kind: ast.Object, Name: "Query", Fields: ast.FieldList{{Name: "ping", Type: ast.NonNullNamedType("Boolean", nil)}}}
	mutation := &ast.Definition{Kind: ast.Object, Name: "Mutation", Fields: ast.FieldList{{Name: "good", Type: ast.NonNullNamedType("Boolean", nil)}, {Name: "bad", Type: ast.NonNullNamedType("Boolean", nil)}}}
	return &ast.Schema{Query: query, Mutation: mutation, Types: map[string]*ast.Definition{"Boolean": boolean, "Query": query, "Mutation": mutation}, PossibleTypes: map[string][]*ast.Definition{"Query": {query}, "Mutation": {mutation}}}
}

func (auditExecutableSchema) Complexity(context.Context, string, string, int, map[string]any) (int, bool) {
	return 0, false
}

func (auditExecutableSchema) Exec(ctx context.Context) gql.ResponseHandler {
	data := map[string]any{}
	var failures gqlerror.List
	resolver := &graphQLAuditResolver{}
	op := gql.GetOperationContext(ctx)
	for _, field := range gql.CollectFields(op, op.Operation.SelectionSet, nil) {
		value, err := true, error(nil)
		switch field.Name {
		case "good":
			value, err = resolver.Good(ctx)
		case "bad":
			value, err = resolver.Bad(ctx)
		}
		data[field.Alias] = value
		if err != nil {
			failures = append(failures, gqlerror.Errorf("%s", err))
		}
	}
	encoded, _ := json.Marshal(data)
	return gql.OneShot(&gql.Response{Data: encoded, Errors: failures})
}

func (*graphQLAuditResolver) Ping() bool { return true }
func (*graphQLAuditResolver) Good(ctx context.Context) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "good", func() (bool, error) { return true, nil })
}

func (*graphQLAuditResolver) Bad(ctx context.Context) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "bad", func() (bool, error) { return false, errors.New("mutation failed") })
}

func TestGraphQLAuditUsesExecutedMutationFields(t *testing.T) {
	writer := &operLogWriterStub{}
	logger := NewAuditLogger(writer, resolveAuditActor, NewStdLogger(io.Discard))
	t.Cleanup(logger.Close)
	service := &graphQLAuditService{schema: graphqltransport.NewGQLGenExecutor(auditExecutableSchema{}, 100)}
	handler := kratoshttp.NewServer(kratoshttp.Filter(AuditHTTPFilter(logger)))
	handler.Handle("/system/user/graphql", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		request := httpbody.HttpBody{ContentType: r.Header.Get("Content-Type"), Data: data}
		reply, err := service.ExecuteGraphQL(r.Context(), &request)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(reply.GetData()); err != nil {
			t.Fatal(err)
		}
	}))
	for _, query := range []string{`{"query":"{ ping }"}`, `{"query":"mutation { good bad }"}`} {
		request := httptest.NewRequest(http.MethodPost, "/system/user/graphql", strings.NewReader(query))
		request.Header.Set("Content-Type", "application/json")
		request = request.WithContext(withAuditActor(request.Context(), &auditActor{UserID: 7, TenantID: 8, Username: "alice"}))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("GraphQL status=%d body=%s", response.Code, response.Body.String())
		}
	}
	logger.Close()
	if len(writer.records) != 2 {
		t.Fatalf("expected two mutation-field records, got %d: %+v", len(writer.records), writer.records)
	}
	statuses := map[string]string{}
	for _, record := range writer.records {
		statuses[record.Method] = record.Status
	}
	if statuses["good"] != "success" || statuses["bad"] != "fail" {
		t.Fatalf("wrong field statuses: %+v records=%+v", statuses, writer.records)
	}
}

// Mutation outcomes, field classification and the request observer are coupled
// at this boundary. Six events must reach only their own request's writer.
func TestGraphQLAuditBusinessTypesAndRequestIsolation(t *testing.T) {
	for _, tc := range []struct{ field, businessType string }{
		{"createThing", "insert"}, {"updateThing", "update"}, {"deleteThing", "delete"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			writers := []*operLogWriterStub{{}, {}}
			loggers := []*AuditLogger{
				NewAuditLogger(writers[0], resolveAuditActor, NewStdLogger(io.Discard)),
				NewAuditLogger(writers[1], resolveAuditActor, NewStdLogger(io.Discard)),
			}
			for _, logger := range loggers {
				t.Cleanup(logger.Close)
			}
			for i, logger := range loggers {
				request := httptest.NewRequest(http.MethodPost, "/system/user/graphql", nil)
				request = request.WithContext(withAuditActor(request.Context(), &auditActor{UserID: 7, TenantID: int64(8 + i), Username: "alice"}))
				handler := AuditHTTPFilter(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					result, err := graphqltransport.ExecuteMutation(r.Context(), tc.field, func() (bool, error) {
						if i == 1 {
							return false, errors.New("mutation failed")
						}
						return true, nil
					})
					if result != (i == 0) || (err != nil) != (i == 1) {
						t.Fatalf("result=%v err=%v", result, err)
					}
				}))
				handler.ServeHTTP(httptest.NewRecorder(), request)
			}
			for i, logger := range loggers {
				logger.Close()
				if len(writers[i].records) != 1 {
					t.Fatalf("request=%d records=%+v", i, writers[i].records)
				}
				r := writers[i].records[0]
				status, message := "success", ""
				if i == 1 {
					status, message = "fail", "mutation failed"
				}
				if r.BusinessType != tc.businessType || r.Method != tc.field || r.TenantID != int64(8+i) || r.Status != status || r.ErrorMsg != message {
					t.Fatalf("record=%+v", r)
				}
			}
		})
	}
}

func TestIsAuditedMutation(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   bool
	}{
		{"get", http.MethodGet, "/v1/system/user/modify", false},
		{"head", http.MethodHead, "/v1/system/user/modify", false},
		{"options", http.MethodOptions, "/v1/system/user/modify", false},
		{"post page", http.MethodPost, "/v1/system/user/page", false},
		{"graphql mutation", http.MethodPost, "/system/user/graphql", false},
		{"post get", http.MethodPost, "/v1/system/user/get", false},
		{"post list", http.MethodPost, "/v1/system/user/list", false},
		{"post tree", http.MethodPost, "/v1/system/user/tree", false},
		{"post metadata", http.MethodPost, "/v1/system/user/metadata", false},
		{"operlog", http.MethodPost, "/v1/system/operlog/delete", false},
		{"logininfor", http.MethodPost, "/v1/system/logininfor/clean", false},
		{"post mutation", http.MethodPost, "/v1/system/user/modify", true},
		{"delete mutation", http.MethodDelete, "/v1/system/user/remove", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isAuditedMutation(test.method, test.path); got != test.want {
				t.Fatalf("isAuditedMutation(%q, %q) = %t, want %t", test.method, test.path, got, test.want)
			}
		})
	}
}

func TestBusinessType(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/v1/system/role/assign", "auth"},
		{"/v1/system/role/auth", "auth"},
		{"/v1/system/user/remove", "delete"},
		{"/v1/system/user/delete", "delete"},
		{"/v1/system/user/save", "insert"},
		{"/v1/system/user/create", "insert"},
		{"/v1/system/oper/clean", "cleardata"},
		{"/v1/system/user/export", "export"},
		{"/v1/system/user/modify", "update"},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			if got := businessType(test.path); got != test.want {
				t.Fatalf("businessType(%q) = %q, want %q", test.path, got, test.want)
			}
		})
	}
}

func TestAuditHTTPFilterWriterFailureDoesNotChangeResponse(t *testing.T) {
	writer := &operLogWriterStub{err: errors.New("writer unavailable")}
	logger := NewAuditLogger(writer, resolveAuditActor, NewStdLogger(io.Discard))
	t.Cleanup(logger.Close)
	handler := AuditHTTPFilter(logger)(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusAccepted)
	}))
	request := httptest.NewRequest(http.MethodPost, "/v1/system/user/modify", nil)
	request = request.WithContext(withAuditActor(request.Context(), &auditActor{UserID: 7, TenantID: 8, Username: "alice"}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusAccepted)
	}
	logger.Close()
	if len(writer.records) != 1 {
		t.Fatalf("expected one attempted audit write, got %d", len(writer.records))
	}
}

func TestStatusRecorderPreservesFlushAndUnwrap(t *testing.T) {
	underlying := httptest.NewRecorder()
	recorder := &statusRecorder{ResponseWriter: underlying, status: http.StatusOK}
	if recorder.Unwrap() != underlying {
		t.Fatal("Unwrap did not return the underlying response writer")
	}
	recorder.Flush()
	if !underlying.Flushed {
		t.Fatal("Flush did not reach the underlying response writer")
	}
}

type auditActor struct {
	UserID   int64
	TenantID int64
	Username string
}

type auditActorContextKey struct{}

func withAuditActor(ctx context.Context, actor *auditActor) context.Context {
	return context.WithValue(ctx, auditActorContextKey{}, actor)
}

func resolveAuditActor(ctx context.Context) (int64, int64, string, bool) {
	actor, ok := ctx.Value(auditActorContextKey{}).(*auditActor)
	if !ok || actor == nil {
		return 0, 0, "", false
	}
	return actor.UserID, actor.TenantID, actor.Username, true
}

func TestAuditLoggerDoesNotWaitForWriteAndDrainsOnClose(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	logger := NewAuditLogger(AuditWriterFunc(func(context.Context, *AuditRecord) error {
		close(started)
		<-release
		return nil
	}), resolveAuditActor, NewStdLogger(io.Discard))
	// Release the writer before cleanup drains the collector.
	t.Cleanup(logger.Close)
	t.Cleanup(func() { close(release) })
	returned := make(chan struct{})
	go func() {
		logger.append(context.Background(), &AuditRecord{Method: "saveUser"})
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("log collection waited for downstream write")
	}
	<-started
	closed := make(chan struct{})
	go func() { logger.Close(); close(closed) }()
	select {
	case <-closed:
		t.Fatal("Close returned before queued write completed")
	case <-time.After(10 * time.Millisecond):
	}
	// Cleanup releases the writer, drains the collector, and waits for completion.
}

func TestAuditLoggerSnapshotsRecordAndPreservesCanceledRequestContext(t *testing.T) {
	release := make(chan struct{})
	result := make(chan AuditRecord, 1)
	type valueKey struct{}
	logger := NewAuditLogger(AuditWriterFunc(func(ctx context.Context, record *AuditRecord) error {
		<-release
		if ctx.Err() != nil || ctx.Value(valueKey{}) != "service-credential" {
			t.Error("background write lost live context or request values")
		}
		result <- *record
		return nil
	}), resolveAuditActor, NewStdLogger(io.Discard))
	t.Cleanup(logger.Close)
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), valueKey{}, "service-credential"))
	record := &AuditRecord{Method: "saveUser"}
	logger.append(ctx, record)
	cancel()
	record.Method = "modified"
	close(release)
	logger.Close()
	if got := <-result; got.Method != "saveUser" {
		t.Fatalf("queued record was changed after submission: %s", got.Method)
	}
	logger.Close()
}

func TestAuditLoggerAppliesBackpressureWithoutDroppingQueuedRecords(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	writes := 0
	logger := NewAuditLogger(AuditWriterFunc(func(context.Context, *AuditRecord) error {
		if writes == 0 {
			close(started)
			<-release
		}
		writes++
		return nil
	}), resolveAuditActor, NewStdLogger(io.Discard))
	t.Cleanup(logger.Close)
	t.Cleanup(unblock)
	logger.append(context.Background(), &AuditRecord{Method: "first"})
	<-started
	for range auditQueueCapacity {
		logger.append(context.Background(), &AuditRecord{Method: "queued"})
	}
	returned := make(chan struct{})
	go func() {
		logger.append(context.Background(), &AuditRecord{Method: "overflow"})
		close(returned)
	}()
	select {
	case <-returned:
		t.Fatal("full queue accepted a record without backpressure")
	case <-time.After(10 * time.Millisecond):
	}
	unblock()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("producer did not resume after queue drained")
	}
	logger.Close()
	if writes != auditQueueCapacity+2 {
		t.Fatalf("writes = %d, want %d", writes, auditQueueCapacity+2)
	}
}
