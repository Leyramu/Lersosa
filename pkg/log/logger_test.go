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
	"bytes"
	"context"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestExtractModulePath(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		want     string
	}{
		{
			name:     "adapter client rpc",
			filePath: "D:/CodesProject/Go/Lersosa/app/system/service/internal/adapter/client/rpc/client_adapter_v1.go",
			want:     "system-service/adapter/client/rpc",
		},
		{
			name:     "domain client ability",
			filePath: "D:/CodesProject/Go/Lersosa/app/system/service/internal/domain/client/ability/client_domain_service.go",
			want:     "system-service/domain/client/ability",
		},
		{
			name:     "infrastructure gateway",
			filePath: "D:/CodesProject/Go/Lersosa/app/system/service/internal/infrastructure/client/gatewayimpl/client_gateway_impl.go",
			want:     "system-service/infrastructure/client/gatewayimpl",
		},
		{
			name:     "pkg module",
			filePath: "D:/CodesProject/Go/Lersosa/pkg/log/logger.go",
			want:     "pkg/log",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractModulePath(tt.filePath)
			if got != tt.want {
				t.Errorf("extractModulePath() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLogger_Output(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithOutput(&buf),
		WithColorful(false), // 测试时禁用彩色
		WithCaller(false),
	)

	helper := NewHelper(logger)
	helper.Info("test message")

	output := buf.String()
	if output == "" {
		t.Error("Expected output, got empty string")
	}

	t.Logf("Output: %s", output)
}

func TestLogger_WithModule(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithOutput(&buf),
		WithColorful(false),
		WithCaller(false),
	)

	helper := NewHelper(With(logger, "module", "test-module"))
	helper.Info("test with module")

	output := buf.String()
	if !strings.Contains(output, "[test-module]") {
		t.Fatalf("expected module in output, got %q", output)
	}
}

func TestHelperAutomaticallyIdentifiesModule(t *testing.T) {
	var output bytes.Buffer
	logger := NewLogger(WithOutput(&output), WithColorful(false), WithCaller(false))
	probe := &automaticModuleProbe{log: NewHelper(With(logger, "service.id", "node-1"))}
	probe.Write()
	if value := output.String(); !strings.Contains(value, "[pkg/log/automaticModuleProbe]") || !strings.Contains(value, "service.id=node-1") {
		t.Fatalf("module or existing fields lost: %s", value)
	}
}

type automaticModuleProbe struct{ log *Helper }

func (p *automaticModuleProbe) Write() { p.log.Info("automatic module") }

func TestHelperNilLoggerUsesDefault(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(NewLogger(WithOutput(&output), WithColorful(false), WithCaller(false)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	NewHelper(nil).Info("default logger")
	if !strings.Contains(output.String(), "default logger") {
		t.Fatal("nil logger did not use the configured default")
	}
}

func TestModuleFromCallingMethod(t *testing.T) {
	for _, tc := range []struct{ file, function, want string }{
		{"D:/CodesProject/Go/Lersosa/app/system/service/internal/application/user/command/query/get_user_qry_exe.go", "github.com/leyramu/lersosa/app/system/service/internal/application/user/command/query.(*GetUserQryExe).Execute", "system-service/application/user/command/query/GetUserQryExe"},
		{"D:/CodesProject/Go/Lersosa/app/bff/web/internal/executor/system/user/user_executor.go", "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/user.(*Executor).GetUser", "bff-web/executor/system/user/Executor"},
		{"D:/CodesProject/Go/Lersosa/app/auth/gateway/internal/application/auth/service/auth_service.go", "github.com/leyramu/lersosa/app/auth/gateway/internal/application/auth/service.(*AuthServiceImpl).Login", "auth-gateway/application/auth/service/AuthServiceImpl"},
		{"D:/CodesProject/Go/Lersosa/pkg/cache/manager.go", "github.com/leyramu/lersosa/pkg/cache.(*Manager).Load", "pkg/cache/Manager"},
	} {
		if got := moduleFromFrame(runtime.Frame{File: tc.file, Function: tc.function}); got != tc.want {
			t.Fatalf("module for %s = %s, want %s", tc.function, got, tc.want)
		}
	}
}

func TestHelper_Format(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithOutput(&buf),
		WithColorful(false),
		WithCaller(false),
	)

	helper := NewHelper(logger)
	helper.Infof("User %s logged in from %s", "admin", "192.168.1.1")

	output := buf.String()
	if !strings.Contains(output, "User admin logged in from 192.168.1.1") {
		t.Fatalf("expected formatted message, got %q", output)
	}
}

func TestLogger_StructuredFormat(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithOutput(&buf),
		WithColorful(false),
		WithCaller(false),
	)

	With(
		logger,
		"service.name", "system-service",
		"service.id", "node-1",
		"module", "application/user",
	).Log(
		context.Background(),
		slog.LevelInfo,
		"user loaded",
		"user.id", int64(42),
	)

	output := buf.String()
	for _, expected := range []string{
		"INFO ",
		"[system-service]",
		"[application/user]",
		"user loaded",
		"service.id=node-1",
		"user.id=42",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected %q in output %q", expected, output)
		}
	}
	if strings.Contains(output, "\x1b[") {
		t.Fatalf("color escape found in plain output %q", output)
	}
}

func TestLogger_ColorfulFormat(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithOutput(&buf),
		WithColorful(true),
		WithCaller(false),
	)

	logger.Error("request failed")

	if output := buf.String(); !strings.Contains(output, "\x1b[") {
		t.Fatalf("expected ANSI colors, got %q", output)
	}
}

func TestLogger_ConcurrentWrites(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(
		WithOutput(&buf),
		WithColorful(false),
		WithCaller(false),
	)

	const count = 64
	var group sync.WaitGroup
	group.Add(count)
	for index := range count {
		go func(value int) {
			defer group.Done()
			logger.Info("concurrent", "index", value)
		}(index)
	}
	group.Wait()

	if lines := strings.Count(buf.String(), "\n"); lines != count {
		t.Fatalf("expected %d complete lines, got %d", count, lines)
	}
}

func TestColorMode(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		logColor    string
		noColor     string
		want        string
	}{
		{name: "development default", want: "always"},
		{name: "production", environment: "prod", want: "never"},
		{name: "force color", environment: "prod", logColor: "always", want: "always"},
		{name: "disable color", logColor: "never", want: "never"},
		{name: "automatic", logColor: "auto", want: "auto"},
		{name: "no color convention", logColor: "always", noColor: "1", want: "never"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("LERSOSA_ENV", "")
			t.Setenv("APP_ENV", "")
			t.Setenv("ENV", test.environment)
			t.Setenv("LOG_COLOR", test.logColor)
			t.Setenv("NO_COLOR", test.noColor)

			if got := colorMode(); got != test.want {
				t.Fatalf("colorMode() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNewKratosLogger_UsesDevelopmentProfileByDefault(t *testing.T) {
	t.Setenv("LERSOSA_ENV", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("ENV", "")
	t.Setenv("LOG_COLOR", "")
	t.Setenv("NO_COLOR", "")

	logger := NewKratosLogger()
	handler, ok := logger.Handler().(*prettyHandler)
	if !ok {
		t.Fatalf("expected *prettyHandler, got %T", logger.Handler())
	}
	if !handler.config.Colorful {
		t.Fatal("development logger should enable colors")
	}
}

func TestNewKratosLogger_IsSlogLogger(t *testing.T) {
	logger := NewKratosLogger()
	if logger == nil {
		t.Fatal("expected slog logger")
	}
}
