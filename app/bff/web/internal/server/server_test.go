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

package server

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"

	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
)

func TestWebBFFDoesNotOwnAuthForwarding(t *testing.T) {
	internalRoot := filepath.Clean(filepath.Join(".."))
	for _, relative := range []string{
		"executor/auth/auth_executor.go",
		"controller/web/auth_controller.go",
	} {
		if _, err := os.Stat(filepath.Join(internalRoot, filepath.FromSlash(relative))); !os.IsNotExist(err) {
			t.Fatalf("legacy Auth forwarding path still exists: %s", relative)
		}
	}
	configPath := filepath.Join("..", "..", "configs", "config.yaml")
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(config), "\n    auth:") {
		t.Fatal("Web BFF must not configure Auth gRPC for token validation")
	}
	assertGatewayVerification(t, configPath)
	if strings.Contains(string(config), "${") {
		t.Fatal("development config must not depend on unresolved environment placeholders")
	}
	if strings.Contains(string(config), "\n    client_key:") {
		t.Fatal("client_key must not be configured as browser client identity")
	}
}

func TestGatewayRoutesApisToClientBFFs(t *testing.T) {
	higressRoot := filepath.Clean(filepath.Join("..", "..", "..", "..", "..", "docker", "higress"))
	routeFiles := readIngressFiles(t, filepath.Join(higressRoot, "data", "ingresses"))
	joined := strings.Join(routeFiles, "\n---\n")

	if strings.Contains(joined, "route-ui-api") {
		t.Fatal("legacy route-ui-api must be removed; API routes must be organized by client BFF")
	}
	if strings.Contains(joined, "route-auth-api") {
		t.Fatal("legacy route-auth-api must be removed; Auth route must not compete with generic API route")
	}
	if !strings.Contains(joined, "name: route-api-web") {
		t.Fatal("web client API route is missing")
	}
	if !strings.Contains(joined, "higress.io/destination: lersosa-bff-web.dns") {
		t.Fatal("web client API route must target lersosa-bff-web.dns")
	}
	if strings.Contains(joined, "higress.io/match-request-headers: X-Lersosa-Client-Flag") {
		t.Fatal("dynamic encrypted credentials must not select an API route")
	}
	for _, forbidden := range []string{
		"lersosa-system.dns",
		"lersosa-resource.dns",
		"lersosa-stellar.dns",
		"lersosa-ai.dns",
	} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("public Gateway API routes must not target backend service directly: %s", forbidden)
		}
	}
}

func TestGatewayProjectsDomainGraphQLPathsToWebBFF(t *testing.T) {
	higressRoot := filepath.Clean(filepath.Join("..", "..", "..", "..", "..", "docker", "higress"))
	route, err := os.ReadFile(filepath.Join(higressRoot, "data", "ingresses", "route-api-web.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(route)
	for _, required := range []string{
		"path: /api(/|$)(.*)",
		"higress.io/rewrite-target: /$2",
		"higress.io/destination: lersosa-bff-web.dns",
	} {
		if !strings.Contains(source, required) {
			t.Fatalf("domain GraphQL route projection missing %q", required)
		}
	}
}

func TestGatewayHasClientRouteProjection(t *testing.T) {
	higressRoot := filepath.Clean(filepath.Join("..", "..", "..", "..", "..", "docker", "higress"))
	data, err := os.ReadFile(filepath.Join(higressRoot, "data", "client-routes", "web.yaml"))
	if err != nil {
		t.Fatalf("web client route projection is missing: %v", err)
	}
	source := string(data)
	for _, required := range []string{
		"upstream: lersosa-bff-web.dns",
		"public_api_prefix: /api",
	} {
		if !strings.Contains(source, required) {
			t.Fatalf("web client route projection missing %q", required)
		}
	}
	if strings.Contains(source, "${") {
		t.Fatal("Higress route projection must not contain an unresolved environment placeholder")
	}
}

func TestGatewayTranscodesPublicAuthHTTPToInternalGRPC(t *testing.T) {
	higressRoot := filepath.Clean(filepath.Join("..", "..", "..", "..", "..", "docker", "higress"))

	route, err := os.ReadFile(filepath.Join(higressRoot, "data", "ingresses", "route-auth.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	routeSource := string(route)
	for _, required := range []string{
		"higress.io/destination: lersosa-auth.dns",
		"higress.io/backend-protocol: \"GRPC\"",
		"path: /api/v1/auth\n            pathType: Prefix",
	} {
		if !strings.Contains(routeSource, required) {
			t.Fatalf("Auth Gateway route missing %q", required)
		}
	}
	if strings.Contains(routeSource, "rewrite-target") {
		t.Fatal("Auth Gateway route must preserve the public path for gRPC JSON transcoding")
	}

	bridge, err := os.ReadFile(filepath.Join(higressRoot, "data", "mcpbridges", "default.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	bridgeSource := string(bridge)
	authRegistry := bridgeSource[strings.Index(bridgeSource, "- name: lersosa-auth"):]
	if !strings.Contains(authRegistry, "port: 9002") {
		t.Fatal("Higress Auth registry must target the internal gRPC port 9002")
	}

	filter, err := os.ReadFile(filepath.Join(higressRoot, "data", "envoyfilters", "higress-auth-grpc-json-transcoder.yaml"))
	if err != nil {
		t.Fatalf("Auth gRPC JSON transcoder filter is missing: %v", err)
	}
	filterSource := string(filter)
	for _, required := range []string{
		"envoy.filters.http.grpc_json_transcoder",
		"proto_descriptor_bin:",
		"gateway.auth.v1.proto.Auth",
		"match_incoming_request_route: true",
	} {
		if !strings.Contains(filterSource, required) {
			t.Fatalf("Auth transcoder filter missing %q", required)
		}
	}
	if info, err := os.Stat(filepath.Join(higressRoot, "data", "grpc", "auth-gateway.pb")); err != nil || info.Size() == 0 {
		t.Fatalf("Auth protobuf descriptor is missing or empty: %v", err)
	}
}

func TestDeployedGatewayTranscodesAuthToGRPC(t *testing.T) {
	repositoryRoot := filepath.Clean(filepath.Join("..", "..", "..", "..", ".."))
	for _, relative := range []string{
		"deploy/platform/higress/gateway-api/httproute-bff-web.yaml",
		"deploy/platform/higress/istio-api/virtualservice-bff-web.yaml",
	} {
		content, err := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(relative)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(content), "port: 9002") && !strings.Contains(string(content), "number: 9002") {
			t.Errorf("%s must route Auth traffic to gRPC port 9002", relative)
		}
		if strings.Contains(string(content), "8002") {
			t.Errorf("%s still routes Auth traffic to the removed HTTP port", relative)
		}
	}

	filterPath := filepath.Join(repositoryRoot, "deploy", "platform", "higress", "auth-grpc-transcoder.yaml")
	filter, err := os.ReadFile(filterPath)
	if err != nil {
		t.Fatalf("deployed Auth transcoder is missing: %v", err)
	}
	for _, required := range []string{
		"envoy.filters.http.grpc_json_transcoder",
		"proto_descriptor_bin:",
		"gateway.auth.v1.proto.Auth",
		"match_incoming_request_route: true",
	} {
		if !strings.Contains(string(filter), required) {
			t.Fatalf("deployed Auth transcoder missing %q", required)
		}
	}

	filterSource := string(filter)
	const descriptorMarker = "proto_descriptor_bin:"
	_, after, ok := strings.Cut(filterSource, descriptorMarker)
	if !ok {
		t.Fatal("deployed Auth transcoder does not embed a protobuf descriptor")
	}
	descriptorLine, _, _ := strings.Cut(after, "\n")
	deployedDescriptor, err := base64.StdEncoding.DecodeString(strings.TrimSpace(descriptorLine))
	if err != nil {
		t.Fatalf("deployed Auth protobuf descriptor is not valid base64: %v", err)
	}
	localDescriptor, err := os.ReadFile(filepath.Join(repositoryRoot, "docker", "higress", "data", "grpc", "auth-gateway.pb"))
	if err != nil {
		t.Fatalf("local Auth protobuf descriptor is missing: %v", err)
	}
	if !bytes.Equal(deployedDescriptor, localDescriptor) {
		t.Fatal("deployed Auth protobuf descriptor is stale; run docker/higress/generate.ps1")
	}
}

func TestGatewayVerificationConfigurationStaysInConfigurationLayer(t *testing.T) {
	mainSource, err := os.ReadFile(filepath.Join("..", "..", "cmd", "server", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainSource), `configenv.NewSource("LERSOSA_")`) {
		t.Fatal("Kratos must load deployment environment configuration")
	}
	assertGatewayVerification(t, filepath.Join("..", "..", "configs", "config.yaml"))
}

func assertGatewayVerification(t *testing.T, path string) {
	t.Helper()
	cfg := config.New(config.WithSource(file.NewSource(path)))
	t.Cleanup(func() { _ = cfg.Close() })
	if err := cfg.Load(); err != nil {
		t.Fatal(err)
	}
	var bootstrap conf.Bootstrap
	if err := cfg.Scan(&bootstrap); err != nil {
		t.Fatal(err)
	}
	gateway := bootstrap.GetServer().GetEdge()
	if gateway.GetIssuer() != "lersosa-auth" || len(gateway.GetVerificationKeyFiles()) == 0 {
		t.Fatal("BFF must configure Auth signature verification public keys")
	}
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(source), "client_flags:") || strings.Contains(string(source), "client_secret:") {
		t.Fatal("BFF must not own client credentials")
	}
}

func readIngressFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, string(data))
	}
	return files
}

func TestWebBFFHasNoModelLayer(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "model")); !os.IsNotExist(err) {
		t.Fatal("BFF request types must use API protobuf, not internal/model")
	}
}
