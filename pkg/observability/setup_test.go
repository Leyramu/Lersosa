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
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	metricv1 "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracev1 "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
)

// Check every process, since shared middleware is inert without an SDK bootstrap.
func TestAllServiceEntrypointsInstallTelemetry(t *testing.T) {
	for _, service := range []string{"bff/web", "system/service", "resource/service", "stellar/service", "ai/service", "auth/gateway"} {
		t.Run(service, func(t *testing.T) {
			root := filepath.Join("..", "..", "app", filepath.FromSlash(service))
			source, err := os.ReadFile(filepath.Join(root, "cmd", "server", "main.go"))
			if err != nil {
				t.Fatal(err)
			}
			for _, call := range []string{"observability.Setup(context.Background(), Name, Version)", "defer observability.Shutdown(shutdownTelemetry)"} {
				if !strings.Contains(string(source), call) {
					t.Errorf("process misses %s", call)
				}
			}
			transport := "grpc"
			if service == "bff/web" {
				transport = "http"
			}
			source, err = os.ReadFile(filepath.Join(root, "internal", "server", transport, transport+"_server.go"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(source), "tracing.Server(") && !strings.Contains(string(source), "observability.GRPCServerOption()") {
				t.Error("RPC server misses trace propagation")
			}
		})
	}
}

func TestDisabledSetupPreservesInstalledProviders(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "true")
	traceProvider, meterProvider := otel.GetTracerProvider(), otel.GetMeterProvider()
	shutdown, err := Setup(context.Background(), "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if otel.GetTracerProvider() != traceProvider || otel.GetMeterProvider() != meterProvider {
		t.Fatal("disabled setup replaced existing providers")
	}
}

type traceCollector struct {
	tracev1.UnimplementedTraceServiceServer
	received chan *tracev1.ExportTraceServiceRequest
}

func (c *traceCollector) Export(_ context.Context, request *tracev1.ExportTraceServiceRequest) (*tracev1.ExportTraceServiceResponse, error) {
	c.received <- request
	return &tracev1.ExportTraceServiceResponse{}, nil
}

type metricCollector struct {
	metricv1.UnimplementedMetricsServiceServer
	received chan *metricv1.ExportMetricsServiceRequest
}

func (c *metricCollector) Export(_ context.Context, request *metricv1.ExportMetricsServiceRequest) (*metricv1.ExportMetricsServiceResponse, error) {
	c.received <- request
	return &metricv1.ExportMetricsServiceResponse{}, nil
}

func TestConfiguredSetupExportsOTLPAndInstallsProvidersOnlyOnce(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	collector := grpc.NewServer()
	defer collector.Stop()
	traces, meters := &traceCollector{received: make(chan *tracev1.ExportTraceServiceRequest, 4)}, &metricCollector{received: make(chan *metricv1.ExportMetricsServiceRequest, 4)}
	tracev1.RegisterTraceServiceServer(collector, traces)
	metricv1.RegisterMetricsServiceServer(collector, meters)
	go func() { _ = collector.Serve(listener) }()
	t.Setenv("OTEL_SDK_DISABLED", "false")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://"+listener.Addr().String())
	t.Setenv("OTEL_TRACES_EXPORTER", "otlp")
	t.Setenv("OTEL_METRICS_EXPORTER", "otlp")
	previousTrace, previousMeter, previousPropagation := otel.GetTracerProvider(), otel.GetMeterProvider(), otel.GetTextMapPropagator()
	defer otel.SetTracerProvider(previousTrace)
	defer otel.SetMeterProvider(previousMeter)
	defer otel.SetTextMapPropagator(previousPropagation)
	stop, err := Setup(context.Background(), "test-graphql", "dev")
	if err != nil {
		t.Fatal(err)
	}
	installed := otel.GetTracerProvider()
	if _, err := Setup(context.Background(), "test-graphql", "dev"); err != nil || otel.GetTracerProvider() != installed {
		t.Fatal("providers reinstalled")
	}
	_, span := otel.Tracer("test").Start(context.Background(), "probe")
	span.End()
	counter, err := otel.Meter("test").Int64Counter("probe.requests")
	if err != nil {
		t.Fatal(err)
	}
	counter.Add(context.Background(), 1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := stop(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case request := <-traces.received:
		if len(request.ResourceSpans) == 0 {
			t.Fatal("empty trace export")
		}
	case <-ctx.Done():
		t.Fatal("trace exporter did not flush")
	}
	select {
	case request := <-meters.received:
		if len(request.ResourceMetrics) == 0 {
			t.Fatal("empty metric export")
		}
	case <-ctx.Done():
		t.Fatal("metric exporter did not flush")
	}
}
