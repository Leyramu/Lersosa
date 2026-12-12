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

package candidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	kratosgrpc "github.com/go-kratos/kratos/v3/transport/grpc"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/stellar/candidate/v1"
	ossservice "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	candidateservice "github.com/leyramu/lersosa/api/stellar/service/candidate/v1"
	knownservice "github.com/leyramu/lersosa/api/stellar/service/known/v1"
	typeservice "github.com/leyramu/lersosa/api/stellar/service/type/v1"
	resourceclient "github.com/leyramu/lersosa/app/bff/web/internal/client/resource"
	stellarclient "github.com/leyramu/lersosa/app/bff/web/internal/client/stellar"
	candidateexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/candidate"
	"github.com/leyramu/lersosa/pkg/security"
)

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

type typeStub struct {
	typeservice.TypeClient
	code  string
	total int32
	calls int
	gets  int
}

func (s *typeStub) PageType(_ context.Context, request *typeservice.TypePageRequest, _ ...grpc.CallOption) (*typeservice.TypePageReply, error) {
	s.calls++
	if s.total > 0 && request.TypeCode == nil {
		reply := &typeservice.TypePageReply{Total: s.total}
		for i := (request.GetPage() - 1) * request.GetPageSize(); i < min(request.GetPage()*request.GetPageSize(), s.total); i++ {
			row := &typeservice.TypePageReply_Type{TypeId: int64(i) + 12, TypeCode: fmt.Sprintf("type-%d", i), IsEnable: true}
			if i == 500 {
				row.IsEnable = false
			}
			reply.Rows = append(reply.Rows, row)
		}
		return reply, nil
	}
	code := s.code
	if code == "" {
		code = "candidate"
	}
	return &typeservice.TypePageReply{Rows: []*typeservice.TypePageReply_Type{{TypeId: 12, TypeCode: code, TypeName: "Candidate", IsEnable: true}}}, nil
}

func TestCandidatePageIncludesCompleteUsableTenantTypes(t *testing.T) {
	types := &typeStub{total: 501}
	files := resourceclient.NewOssClient(&ossStub{})
	typeClient := stellarclient.NewTypeClient(types)
	c := NewController(candidateexecutor.NewExecutor(stellarclient.NewCandidateClient(&candidateStub{}), stellarclient.NewKnownClient(&knownStub{}), typeClient, files))
	data := requireGraph(t, executeCandidateGraph(t, c, candidateContext(), `{ stellarCandidates(page:1,pageSize:24) { total rows { id } types { typeID isEnable } } }`))
	options := asSlice(asMap(data["stellarCandidates"])["types"])
	if len(options) != 500 || types.calls != 7 || types.gets != 0 || asMap(options[499])["typeID"] != "511" {
		t.Fatalf("options=%d calls=%d gets=%d", len(options), types.calls, types.gets)
	}
}

type ossStub struct {
	ossservice.OssClient
	saved   *ossservice.OssSaveRequest
	content []byte
	removed []int64
	gets    int
	err     error
}

type ossSaveClient struct {
	grpc.ClientStreamingClient[ossservice.OssSaveRequest, ossservice.OssSaveReply]
	owner *ossStub
}

func (s *ossStub) SaveOss(context.Context, ...grpc.CallOption) (grpc.ClientStreamingClient[ossservice.OssSaveRequest, ossservice.OssSaveReply], error) {
	return &ossSaveClient{owner: s}, nil
}

func (s *ossSaveClient) Send(request *ossservice.OssSaveRequest) error {
	if s.owner.saved == nil {
		s.owner.saved = request
	} else {
		s.owner.content = append(s.owner.content, request.GetContent()...)
	}
	return nil
}

func (s *ossSaveClient) CloseAndRecv() (*ossservice.OssSaveReply, error) {
	return &ossservice.OssSaveReply{}, nil
}

func (s *ossStub) RemoveOss(_ context.Context, request *ossservice.OssRemoveRequest, _ ...grpc.CallOption) (*ossservice.OssRemoveReply, error) {
	for _, row := range request.Osses {
		s.removed = append(s.removed, row.GetOssId())
	}
	return &ossservice.OssRemoveReply{}, nil
}

func (s *ossStub) GetOss(_ context.Context, request *ossservice.OssGetRequest, _ ...grpc.CallOption) (*ossservice.OssGetReply, error) {
	s.gets++
	if s.err != nil {
		return nil, s.err
	}
	return &ossservice.OssGetReply{OssId: request.OssId, FileName: "candidate.png", Url: "/file.png"}, nil
}

func (s *ossStub) PageOss(_ context.Context, request *ossservice.OssPageRequest, _ ...grpc.CallOption) (*ossservice.OssPageReply, error) {
	s.gets++
	if s.err != nil {
		return nil, s.err
	}
	reply := &ossservice.OssPageReply{}
	for _, id := range request.GetOssIds() {
		reply.Rows = append(reply.Rows, &ossservice.OssPageReply_Oss{OssId: id, FileName: "candidate.png", Url: "/file.png"})
	}
	reply.Total = int32(len(reply.Rows))
	return reply, nil
}

type knownStub struct {
	knownservice.KnownClient
	err error
}

func (s *knownStub) PageKnown(_ context.Context, _ *knownservice.KnownPageRequest, _ ...grpc.CallOption) (*knownservice.KnownPageReply, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &knownservice.KnownPageReply{Rows: []*knownservice.KnownPageReply_Known{{KnownId: 17, TypeId: new(int64(12)), Name: "Known A"}}}, nil
}

type candidateStub struct {
	candidateservice.CandidateClient
	page       *candidateservice.CandidatePageRequest
	modified   []*candidateservice.CandidateModifyRequest
	saved      *candidateservice.CandidateSaveRequest
	removed    *candidateservice.CandidateRemoveRequest
	saveErr    error
	err        error
	gets       int
	repeatRows bool
}

func candidateData() *candidateservice.CandidateData {
	return &candidateservice.CandidateData{
		Id: 9223372036854775807, InfoId: 11, OssId: 13, TypeId: 12,
		Observation: &candidateservice.CandidateObservation{Name: "Candidate A", Period: new(float64)},
		Matches:     []*candidateservice.CandidateMatchData{{Id: 18, StatusId: 9223372036854775807, KnownId: 17, MatchScore: 0.123}},
	}
}

func (s *candidateStub) GetCandidate(context.Context, *candidateservice.CandidateGetRequest, ...grpc.CallOption) (*candidateservice.CandidateGetReply, error) {
	s.gets++
	return &candidateservice.CandidateGetReply{Candidate: candidateData()}, s.err
}

func (s *candidateStub) PageCandidate(_ context.Context, r *candidateservice.CandidatePageRequest, _ ...grpc.CallOption) (*candidateservice.CandidatePageReply, error) {
	s.page = r
	reply := &candidateservice.CandidatePageReply{Total: 1}
	switch r.View.(type) {
	case *candidateservice.CandidatePageRequest_Candidates_:
		reply.Candidates = []*candidateservice.CandidateData{candidateData()}
		if s.repeatRows {
			reply.Candidates = append(reply.Candidates, candidateData())
			reply.Total = 2
		}
	case *candidateservice.CandidatePageRequest_Histories_:
		reply.Histories = []*candidateservice.CandidateHistoryData{{Id: 21, StatusId: 9223372036854775807, Action: "remove", BeforeData: "{}", AfterData: "{}"}}
	case *candidateservice.CandidatePageRequest_Discoveries_:
		reply.Discoveries = []*candidateservice.CandidateDiscoveryData{{Id: 22, StatusId: 9223372036854775807, Name: new("Discovery")}}
	}
	return reply, s.err
}

func TestCandidatePageDeduplicatesFilesAndIncludesTypes(t *testing.T) {
	s := &candidateStub{repeatRows: true}
	files := &ossStub{}
	c := candidateController(s, files, &knownStub{}, "")
	data := requireGraph(t, executeCandidateGraph(t, c, candidateContext(), `{ stellarCandidates(page:1,pageSize:24,onlyCandidate:true,randomize:true) { total rows { id url typeCode } types { typeID typeCode } } }`))
	page := asMap(data["stellarCandidates"])
	if files.gets != 1 || page["total"] != float64(2) || len(asSlice(page["types"])) != 1 || !s.page.GetCandidates().GetRandomize() {
		t.Fatalf("page=%v file calls=%d", page, files.gets)
	}
	files.err = errors.New("file is outside authorized data scope")
	if result := executeCandidateGraph(t, c, candidateContext(), `{ stellarCandidates(page:1,pageSize:24) { rows { url } } }`); result["errors"] == nil {
		t.Fatalf("cross-tenant file accepted: %v", result)
	}
}

func (s *candidateStub) ModifyCandidate(_ context.Context, r *candidateservice.CandidateModifyRequest, _ ...grpc.CallOption) (*candidateservice.CandidateModifyReply, error) {
	s.modified = append(s.modified, r)
	return &candidateservice.CandidateModifyReply{}, s.err
}

func (s *candidateStub) SaveCandidate(_ context.Context, r *candidateservice.CandidateSaveRequest, _ ...grpc.CallOption) (*candidateservice.CandidateSaveReply, error) {
	s.saved = r
	return &candidateservice.CandidateSaveReply{}, s.saveErr
}

func (s *candidateStub) RemoveCandidate(_ context.Context, r *candidateservice.CandidateRemoveRequest, _ ...grpc.CallOption) (*candidateservice.CandidateRemoveReply, error) {
	s.removed = r
	return &candidateservice.CandidateRemoveReply{}, s.err
}

func candidateController(s *candidateStub, osses *ossStub, known *knownStub, code string) *Controller {
	types := stellarclient.NewTypeClient(&typeStub{code: code})
	files := resourceclient.NewOssClient(osses)
	return NewController(candidateexecutor.NewExecutor(stellarclient.NewCandidateClient(s),
		stellarclient.NewKnownClient(known), types, files))
}

func candidateContext() context.Context {
	return security.WithPrincipal(context.Background(), &security.Principal{UserID: 9, TenantID: 7})
}

func executeCandidateGraph(t *testing.T, c *Controller, ctx context.Context, query string) map[string]any {
	t.Helper()
	input, err := gqlBody(map[string]any{"query": query})
	if err != nil {
		t.Fatal(err)
	}
	reply, err := c.ExecuteGraphQL(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	return replyMap(reply)
}

func requireGraph(t *testing.T, r map[string]any) map[string]any {
	t.Helper()
	if r["errors"] != nil {
		t.Fatalf("GraphQL errors: %v", r)
	}
	return asMap(r["data"])
}

func TestCandidatePageUsesAggregateAndPreservesView(t *testing.T) {
	s := &candidateStub{}
	c := candidateController(s, &ossStub{}, &knownStub{}, "")
	r := requireGraph(t, executeCandidateGraph(t, c, candidateContext(), `{stellarCandidates(page:2,pageSize:10,onlyCandidate:true) {total rows{id name period dispersionMeasure typeCode fileName}}}`))
	page := asMap(r["stellarCandidates"])
	row := asMap(asSlice(page["rows"])[0])
	if row["id"] != "9223372036854775807" || row["period"] != float64(0) || row["dispersionMeasure"] != nil || row["fileName"] != "candidate.png" || page["total"] != float64(1) {
		t.Fatalf("invalid view: %v", page)
	}
	if s.page.GetPage() != 2 || s.page.GetCandidates().GetTypeId() != 12 || s.page.GetCandidates().GetReviewStatus() != "reviewing" {
		t.Fatalf("invalid query: %v", s.page)
	}
}

func TestCandidateActionsUseOneofAndCallerRequestID(t *testing.T) {
	s := &candidateStub{}
	osses := &ossStub{}
	c := candidateController(s, osses, &knownStub{}, "")
	queries := []string{
		`mutation{modifyStellarCandidate(input:{id:"9223372036854775807",requestID:"edit-1",name:"Updated",period:0})}`,
		`mutation{markStellarScreening(id:"9223372036854775807",requestID:"screen-1",direction:"right")}`,
		`mutation{markStellarReview(id:"9223372036854775807",requestID:"review-1",typeCode:"candidate",known:false)}`,
		`mutation{generateStellarMatches(id:"9223372036854775807",requestID:"match-1",limit:5)}`,
		`mutation{verifyStellarFinal(id:"9223372036854775807",requestID:"verify-1",reviewStatus:"confirmed_new")}`,
		`mutation{modifyStellarDiscovery(input:{id:"9223372036854775807",requestID:"discovery-1",name:"Updated"})}`,
		`mutation{removeStellarCandidates(ids:["9223372036854775807"],requestID:"remove-1")}`,
	}
	for _, q := range queries {
		requireGraph(t, executeCandidateGraph(t, c, candidateContext(), q))
	}
	if len(s.modified) != 6 || s.modified[0].GetObservation().Period == nil || *s.modified[0].GetObservation().Period != 0 {
		t.Fatalf("invalid observation: %v", s.modified)
	}
	for _, r := range s.modified {
		if r.GetUserId() != 9 || r.GetId() != 9223372036854775807 || r.GetRequestId() == "" {
			t.Fatalf("invalid actor or identity: %v", r)
		}
	}
	refs := s.modified[3].GetMatching().GetReferences()
	if len(refs) != 1 || refs[0].GetId() != 17 || refs[0].GetTypeId() != 12 {
		t.Fatalf("server reference missing: %v", refs)
	}
	if s.modified[1].GetScreening().GetType().GetCode() != "candidate" || s.modified[2].GetReview().GetType().GetId() != 12 || s.modified[4].GetVerification().GetReviewStatus() != "confirmed_new" || s.modified[5].GetDiscovery().GetName() != "Updated" {
		t.Fatal("oneof action mapping failed")
	}
	if s.removed.GetRequestId() != "remove-1" || s.removed.GetUserId() != 9 || len(osses.removed) != 0 {
		t.Fatal("remove must soft delete the aggregate only")
	}
	before := len(s.modified)
	r := requireGraph(t, executeCandidateGraph(t, c, candidateContext(), `{stellarCandidateMatches(id:"9223372036854775807"){rows{matchScore knownName}}}`))
	row := asMap(asSlice(asMap(r["stellarCandidateMatches"])["rows"])[0])
	if len(s.modified) != before || row["matchScore"] != 0.123 || row["knownName"] != "Known A" {
		t.Fatal("match query must use persisted matches without computing or writing")
	}
}

func TestCandidateOwnsDiscoveryAndReadOnlyHistory(t *testing.T) {
	s := &candidateStub{}
	c := candidateController(s, &ossStub{}, &knownStub{}, "")
	requireGraph(t, executeCandidateGraph(t, c, candidateContext(), `{stellarHistories(page:1,pageSize:10,statusId:"9223372036854775807"){total rows{id statusId action beforeData afterData}}}`))
	if s.page.GetHistories().GetStatusId() != 9223372036854775807 {
		t.Fatal("history must use candidate identity")
	}
	discovery := requireGraph(t, executeCandidateGraph(t, c, candidateContext(), `{stellarDiscoveries(page:1,pageSize:10){total rows{id statusId name}}}`))
	discoveryRow := asMap(asSlice(asMap(discovery["stellarDiscoveries"])["rows"])[0])
	if discoveryRow["id"] != "22" || discoveryRow["statusId"] != "9223372036854775807" {
		t.Fatal("discovery primary key and parent status identity must remain distinct")
	}
	if s.page.GetDiscoveries() == nil {
		t.Fatal("discovery must use aggregate query")
	}
	for _, q := range []string{`mutation{saveStellarHistory}`, `mutation{removeStellarHistories}`, `mutation{saveStellarDiscovery}`, `mutation{removeStellarDiscoveries}`} {
		if executeCandidateGraph(t, c, candidateContext(), q)["errors"] == nil {
			t.Fatal("independent child writes must not exist")
		}
	}
}

func TestCandidateRejectsIdentityAndForeignReferences(t *testing.T) {
	s := &candidateStub{}
	c := candidateController(s, &ossStub{}, &knownStub{err: errors.New("known source is outside authorized data scope")}, "")
	for _, ctx := range []context.Context{context.Background(), security.WithPrincipal(context.Background(), &security.Principal{TenantID: 7})} {
		if executeCandidateGraph(t, c, ctx, `{stellarCandidates(page:1,pageSize:10){total}}`)["errors"] == nil {
			t.Fatal("missing actor accepted")
		}
	}
	if s.page != nil {
		t.Fatal("anonymous request reached downstream")
	}
	if executeCandidateGraph(t, c, candidateContext(), `mutation{generateStellarMatches(id:"9223372036854775807",requestID:"foreign")}`)["errors"] == nil || len(s.modified) != 0 {
		t.Fatal("foreign known source was sent to candidate")
	}
	for _, q := range []string{`mutation{markStellarScreening(id:"bad",requestID:"x",direction:"right")}`, `mutation{markStellarScreening(id:"1",requestID:"",direction:"right")}`} {
		if executeCandidateGraph(t, c, candidateContext(), q)["errors"] == nil {
			t.Fatal("invalid ID/request ID accepted")
		}
	}
}

func TestUploadCandidateStreamsFileAndSavesAggregateOnce(t *testing.T) {
	for _, tc := range []struct {
		name, service string
		fail          bool
	}{
		{"default", "", false}, {"rustfs", "rustfs", false}, {"save failure", "rustfs", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fail := tc.fail
			s := &candidateStub{}
			if fail {
				s.saveErr = errors.New("candidate unavailable")
			}
			osses := &ossStub{}
			c := candidateController(s, osses, &knownStub{}, "unknown")
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			operations, _ := writer.CreateFormField("operations")
			_, _ = operations.Write([]byte(`{"query":"mutation($metadata:JSON!){saveStellarCandidate(metadata:$metadata)}","variables":{"metadata":{"name":"A","originalName":"a.png","fileSize":"5","period":0,"service":"` + tc.service + `"}}}`))
			file, _ := writer.CreateFormFile("file", "a.png")
			_, _ = file.Write([]byte("image"))
			_ = writer.Close()
			server := khttp.NewServer()
			bffv1.RegisterCandidateHTTPServer(server, c)
			r := httptest.NewRequest(http.MethodPost, "/v1/stellar/candidate/graphql", &body).WithContext(candidateContext())
			r.Header.Set("Content-Type", writer.FormDataContentType())
			response := httptest.NewRecorder()
			server.ServeHTTP(response, r)
			if response.Code != http.StatusOK || bytes.Contains(response.Body.Bytes(), []byte(`"errors"`)) != fail {
				t.Fatalf("unexpected GraphQL reply: %d %s", response.Code, response.Body.String())
			}
			if s.saved == nil || s.saved.GetUserId() != 9 || s.saved.GetOssId() != osses.saved.GetMetadata().GetOssId() || s.saved.GetType().GetCode() != "unknown" || s.saved.GetObservation().Period == nil || string(osses.content) != "image" {
				t.Fatal("stream/metadata/actor not preserved")
			}
			if osses.saved.GetMetadata().GetService() != tc.service {
				t.Fatal("unspecified storage provider must select the configured default, not a business module")
			}
			if fail && (len(osses.removed) != 1 || osses.removed[0] != s.saved.GetOssId()) {
				t.Fatal("failed aggregate save must use existing file compensation")
			}
		})
	}
}

func (s *typeStub) GetType(_ context.Context, r *typeservice.TypeGetRequest, _ ...grpc.CallOption) (*typeservice.TypeGetReply, error) {
	s.gets++
	code := s.code
	if code == "" {
		code = "candidate"
	}
	return &typeservice.TypeGetReply{TypeId: r.TypeId, TypeCode: code, TypeName: "Candidate"}, nil
}

func (s *knownStub) GetKnown(_ context.Context, r *knownservice.KnownGetRequest, _ ...grpc.CallOption) (*knownservice.KnownGetReply, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &knownservice.KnownGetReply{KnownId: r.KnownId, TypeId: new(int64(12)), Name: "Known A"}, nil
}

type candidateRPCServer struct {
	candidateservice.UnimplementedCandidateServer
	requests chan *candidateservice.CandidateModifyRequest
}

func (s *candidateRPCServer) PageCandidate(ctx context.Context, r *candidateservice.CandidatePageRequest) (*candidateservice.CandidatePageReply, error) {
	values, _ := metadata.FromIncomingContext(ctx)
	if len(values.Get("x-lersosa-forwarded-tenant-id")) != 1 || values.Get("x-lersosa-forwarded-tenant-id")[0] != "7" || len(values.Get("x-lersosa-forwarded-user-id")) != 1 || values.Get("x-lersosa-forwarded-user-id")[0] != "9" {
		return nil, errors.New("authenticated principal was not forwarded")
	}
	return &candidateservice.CandidatePageReply{Candidates: []*candidateservice.CandidateData{candidateData()}, Total: 1}, nil
}

func (s *candidateRPCServer) ModifyCandidate(ctx context.Context, r *candidateservice.CandidateModifyRequest) (*candidateservice.CandidateModifyReply, error) {
	s.requests <- r
	return &candidateservice.CandidateModifyReply{}, nil
}

func TestCandidateGraphQLConnectsToGRPC(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	service := &candidateRPCServer{requests: make(chan *candidateservice.CandidateModifyRequest, 1)}
	candidateservice.RegisterCandidateServer(server, service)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := kratosgrpc.NewClient(context.Background(), kratosgrpc.WithEndpoint("passthrough:///candidate-bff-test"), kratosgrpc.WithHealthCheck(false), kratosgrpc.WithMiddleware(security.ClientMiddleware()), kratosgrpc.WithOptions(grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() })))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	c := candidateController(&candidateStub{}, &ossStub{}, &knownStub{}, "")
	c.executor = candidateexecutor.NewExecutor(stellarclient.NewCandidateClient(candidateservice.NewCandidateClient(conn)),
		stellarclient.NewKnownClient(&knownStub{}), stellarclient.NewTypeClient(&typeStub{}), resourceclient.NewOssClient(&ossStub{}))
	ctx := security.WithServiceCredential(candidateContext(), "bff-web", "test-token")
	result := requireGraph(t, executeCandidateGraph(t, c, ctx, `{stellarCandidates(page:1,pageSize:10){rows{id}}}`))
	row := asMap(asSlice(asMap(result["stellarCandidates"])["rows"])[0])
	if row["id"] != "9223372036854775807" {
		t.Fatal("gRPC/GraphQL lost ID precision")
	}
	requireGraph(t, executeCandidateGraph(t, c, ctx, `mutation{modifyStellarCandidate(input:{id:"9223372036854775807",requestID:"wire-1",name:"Updated",period:0})}`))
	r := <-service.requests
	if r.GetId() != 9223372036854775807 || r.GetUserId() != 9 || r.GetRequestId() != "wire-1" || r.GetObservation().Period == nil || r.GetObservation().GetPeriod() != 0 {
		t.Fatalf("invalid protobuf request: %v", r)
	}
}
