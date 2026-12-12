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

package observability

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type tracedHealth struct {
	grpc_health_v1.UnimplementedHealthServer
}

func (*tracedHealth) Check(ctx context.Context, _ *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	_, span := otel.Tracer("test/application").Start(ctx, "application.check")
	defer span.End()
	return &grpc_health_v1.HealthCheckResponse{}, nil
}

func (*tracedHealth) Watch(request *grpc_health_v1.HealthCheckRequest, stream grpc_health_v1.Health_WatchServer) error {
	_, span := otel.Tracer("test/application").Start(stream.Context(), "application.watch")
	defer span.End()
	if err := stream.Send(&grpc_health_v1.HealthCheckResponse{}); err != nil {
		return err
	}
	if request.GetService() == "cancel" {
		<-stream.Context().Done()
		return status.FromContextError(stream.Context().Err()).Err()
	}
	return nil
}

func TestGRPCTracingCoversUnaryAndStreamLifetime(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous, propagator := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	otel.SetTracerProvider(provider)
	// Bootstrap is optional; native RPC still needs the standard wire propagator.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator())
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		otel.SetTextMapPropagator(propagator)
		_ = provider.Shutdown(context.Background())
	})
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer(GRPCServerOption(), grpc.UnaryInterceptor(func(ctx context.Context, request any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		healthRequest, ok := request.(*grpc_health_v1.HealthCheckRequest)
		if ok && healthRequest.GetService() == "denied" {
			return nil, status.Error(codes.Unauthenticated, "identity denied")
		}
		return next(ctx, request)
	}))
	grpc_health_v1.RegisterHealthServer(server, &tracedHealth{})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///trace-test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), GRPCClientOption())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	client := grpc_health_v1.NewHealthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ctx, root := provider.Tracer("test/graphql").Start(ctx, "graphql.operation")
	if _, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}
	stream, err := client.Watch(ctx, &grpc_health_v1.HealthCheckRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = stream.Recv(); err != nil {
		t.Fatal(err)
	}
	if _, err = stream.Recv(); err != io.EOF {
		t.Fatalf("stream completion=%v", err)
	}
	if _, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{Service: "denied"}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("denial=%v", err)
	}
	streamContext, cancelStream := context.WithCancel(ctx)
	canceled, err := client.Watch(streamContext, &grpc_health_v1.HealthCheckRequest{Service: "cancel"})
	if err != nil {
		cancelStream()
		t.Fatal(err)
	}
	if _, err = canceled.Recv(); err != nil {
		cancelStream()
		t.Fatal(err)
	}
	cancelStream()
	if _, err = canceled.Recv(); status.Code(err) != codes.Canceled {
		t.Fatalf("cancellation=%v", err)
	}
	root.End()
	// gRPC stats.End is emitted asynchronously after the terminal frame.
	deadline := time.Now().Add(2 * time.Second)
	for len(recorder.Ended()) < 12 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	spans := recorder.Ended()
	if len(spans) != 12 {
		t.Fatalf("ended spans=%d, want root + 4 client + 4 server + 3 application", len(spans))
	}
	byID := make(map[trace.SpanID]sdktrace.ReadOnlySpan)
	for _, span := range spans {
		byID[span.SpanContext().SpanID()] = span
		if span.SpanContext().TraceID() != root.SpanContext().TraceID() {
			t.Fatalf("disconnected span %s", span.Name())
		}
	}
	for _, span := range spans {
		if span.Name() == "application.check" || span.Name() == "application.watch" {
			parent := byID[span.Parent().SpanID()]
			if parent == nil || parent.SpanKind() != trace.SpanKindServer {
				t.Fatalf("application span has no RPC server parent: %s", span.Name())
			}
		}
	}
}
