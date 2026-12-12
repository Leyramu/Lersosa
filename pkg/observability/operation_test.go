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
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestOperationLayersShareTraceAndRecordFailures(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	previousTrace, previousMeter := otel.GetTracerProvider(), otel.GetMeterProvider()
	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	t.Cleanup(func() {
		otel.SetTracerProvider(previousTrace)
		otel.SetMeterProvider(previousMeter)
		_ = tp.Shutdown(context.Background())
		_ = mp.Shutdown(context.Background())
	})
	ctx, root := otel.Tracer("test").Start(context.Background(), "graphql")
	failure := errors.New("database unavailable")
	for range 4 {
		var operation *Operation
		ctx, operation = StartOperation(ctx)
		operation.End(&failure)
	}
	root.End()
	spans := recorder.Ended()
	if len(spans) != 5 {
		t.Fatalf("ended spans = %d, want 5", len(spans))
	}
	for _, span := range spans[:4] {
		if span.SpanContext().TraceID() != root.SpanContext().TraceID() || span.Status().Code != codes.Error {
			t.Fatalf("layer lost parent or error status: %s", span.Name())
		}
	}
	var data metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &data); err != nil {
		t.Fatal(err)
	}
	var count uint64
	for _, scope := range data.ScopeMetrics {
		for _, measurement := range scope.Metrics {
			if measurement.Name == "lersosa.operation.duration" {
				histogram, ok := measurement.Data.(metricdata.Histogram[float64])
				if !ok {
					t.Fatalf("unexpected metric data type %T", measurement.Data)
				}
				for _, point := range histogram.DataPoints {
					count += point.Count
					if !point.Attributes.HasValue("operation.layer") || !point.Attributes.HasValue("error.type") {
						t.Fatal("missing layer or failure attributes")
					}
				}
			}
		}
	}
	if count != 4 {
		t.Fatalf("recorded operations = %d, want 4", count)
	}
}

func TestOperationCancellation(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous); _ = provider.Shutdown(context.Background()) })
	ctx, cancel := context.WithCancel(context.Background())
	_, operation := StartOperation(ctx)
	cancel()
	operation.End(nil)
	spans := recorder.Ended()
	if len(spans) != 1 || spans[0].Status().Code != codes.Error || spans[0].Status().Description != "canceled" {
		t.Fatalf("cancellation not observed: %v", spans)
	}
}

func TestOperationIdentityIsDerivedFromGoMethod(t *testing.T) {
	for _, tc := range []struct{ function, layer, name string }{
		{"github.com/leyramu/lersosa/app/bff/web/internal/executor/system/user.(*Executor).GetProfile", "executor", "bff.web.internal.executor.system.user.Executor.GetProfile"},
		{"github.com/leyramu/lersosa/app/system/service/internal/adapter/user/rpc.(*UserAdapter).GetUser", "adapter", "system.service.internal.adapter.user.rpc.UserAdapter.GetUser"},
		{"github.com/leyramu/lersosa/app/system/service/internal/application/user/command/query.(*GetUserQryExe).Execute", "application", "system.service.internal.application.user.command.query.GetUserQryExe.Execute"},
		{"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database.(*OssMapper).List", "mapper", "resource.service.internal.infrastructure.oss.gatewayimpl.database.OssMapper.List"},
	} {
		got := identifyOperation(tc.function)
		if got.layer != tc.layer || got.name != tc.name {
			t.Fatalf("identity for %s = %+v", tc.function, got)
		}
	}
	_, operation := StartOperation(context.Background())
	defer operation.End(nil)
	if operation.span == nil || operation.attributes[1].Value.AsString() != "github.com.leyramu.lersosa.pkg.observability.TestOperationIdentityIsDerivedFromGoMethod" {
		t.Fatalf("actual caller was not detected: %v", operation.attributes)
	}
}

// A layer must not depend on a developer remembering to instrument one domain.
func TestAllApplicationLayersUseCommonOperation(t *testing.T) {
	root := filepath.Join("..", "..", "app")
	counts := map[string]int{}
	missing := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		path = filepath.ToSlash(path)
		if entry.IsDir() && (entry.Name() == "gen" || entry.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		layer := ""
		switch {
		case strings.Contains(path, "/internal/executor/"):
			layer = "executor"
		case strings.Contains(path, "/internal/adapter/") && strings.Contains(path, "/rpc/"):
			layer = "adapter"
		case strings.Contains(path, "/internal/application/"):
			layer = "application"
		case strings.HasSuffix(path, "_mapper.go"):
			layer = "mapper"
		}
		if layer == "" {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		for _, declaration := range file.Decls {
			method, ok := declaration.(*ast.FuncDecl)
			if !ok || method.Recv == nil || !method.Name.IsExported() || method.Body == nil {
				continue
			}
			hasContext, instrumented := false, false
			for _, param := range method.Type.Params.List {
				if typ, ok := param.Type.(*ast.SelectorExpr); ok && typ.Sel.Name == "Context" {
					hasContext = true
				}
			}
			if !hasContext {
				continue
			}
			ast.Inspect(method.Body, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "StartOperation" {
						instrumented = true
						if len(call.Args) != 1 {
							t.Errorf("manual operation identity: %s.%s", path, method.Name.Name)
						}
					}
				}
				return true
			})
			counts[layer]++
			if !instrumented {
				missing++
				if missing <= 12 {
					t.Errorf("missing %s instrumentation: %s.%s", layer, path, method.Name.Name)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, layer := range []string{"executor", "adapter", "application", "mapper"} {
		if counts[layer] == 0 {
			t.Errorf("no %s methods inspected", layer)
		}
	}
	t.Logf("methods by layer: %v; missing: %d", counts, missing)
}
