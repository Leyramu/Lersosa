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

package rpc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	v1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/api"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto"
	"github.com/leyramu/lersosa/pkg/utils/snowflake"
)

type saveServiceStub struct {
	api.OssServiceI
	content []byte
	saved   bool
}

func TestSaveOssGRPC(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	service := &saveServiceStub{}
	v1.RegisterOssServer(server, &OssAdapter{service: service})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})
	conn, err := grpc.NewClient("passthrough:///oss", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stream, err := v1.NewOssClient(conn).SaveOss(ctx)
	if err != nil {
		t.Fatal(err)
	}
	chunk := bytes.Repeat([]byte("file"), 64*1024)
	const count = 20
	err = stream.Send(&v1.OssSaveRequest{Payload: &v1.OssSaveRequest_Metadata_{Metadata: &v1.OssSaveRequest_Metadata{
		OssId: snowflake.GenerateInt64(), OriginalName: "candidate.bin", FileSize: int64(len(chunk) * count), Service: "rustfs",
	}}})
	if err != nil {
		t.Fatal(err)
	}
	for range count {
		if err := stream.Send(&v1.OssSaveRequest{Payload: &v1.OssSaveRequest_Content{Content: chunk}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := stream.CloseAndRecv(); err != nil {
		t.Fatal(err)
	}
	if !service.saved || !bytes.Equal(service.content, bytes.Repeat(chunk, count)) {
		t.Fatal("streamed file differs from sent file")
	}
}

func (s *saveServiceStub) SaveOss(_ context.Context, cmd *dto.SaveOssCmd) error {
	var err error
	s.content, err = io.ReadAll(cmd.Content)
	s.saved = err == nil
	return err
}

type saveServerStub struct {
	grpc.ServerStream
	requests []*v1.OssSaveRequest
	closed   bool
	err      error
}

func (s *saveServerStub) Context() context.Context { return context.Background() }
func (s *saveServerStub) Recv() (*v1.OssSaveRequest, error) {
	if len(s.requests) == 0 {
		if s.err != nil {
			return nil, s.err
		}
		return nil, io.EOF
	}
	request := s.requests[0]
	s.requests = s.requests[1:]
	return request, nil
}
func (s *saveServerStub) SendAndClose(*v1.OssSaveReply) error { s.closed = true; return nil }

func TestSaveOss(t *testing.T) {
	metadata := &v1.OssSaveRequest{Payload: &v1.OssSaveRequest_Metadata_{Metadata: &v1.OssSaveRequest_Metadata{OssId: snowflake.GenerateInt64(), OriginalName: "candidate.bin", FileSize: 5, Service: "rustfs"}}}
	chunk := func(content string) *v1.OssSaveRequest {
		return &v1.OssSaveRequest{Payload: &v1.OssSaveRequest_Content{Content: []byte(content)}}
	}
	for _, test := range []struct {
		name      string
		requests  []*v1.OssSaveRequest
		streamErr error
		valid     bool
	}{
		{name: "chunks", requests: []*v1.OssSaveRequest{metadata, chunk("im"), chunk("age")}, valid: true},
		{name: "short file", requests: []*v1.OssSaveRequest{metadata, chunk("im")}},
		{name: "extra bytes", requests: []*v1.OssSaveRequest{metadata, chunk("image!")}},
		{name: "repeated metadata", requests: []*v1.OssSaveRequest{metadata, metadata}},
		{name: "missing metadata", requests: []*v1.OssSaveRequest{chunk("image")}},
		{name: "broken stream", requests: []*v1.OssSaveRequest{metadata, chunk("im")}, streamErr: errors.New("stream interrupted")},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := &saveServiceStub{}
			stream := &saveServerStub{requests: test.requests, err: test.streamErr}
			err := (&OssAdapter{service: service}).SaveOss(stream)
			if test.valid {
				if err != nil || !service.saved || !stream.closed || string(service.content) != "image" {
					t.Fatalf("save: err=%v, saved=%v, closed=%v, content=%q", err, service.saved, stream.closed, service.content)
				}
			} else if err == nil || service.saved || stream.closed {
				t.Fatalf("invalid stream completed: err=%v, saved=%v, closed=%v", err, service.saved, stream.closed)
			}
		})
	}
}
