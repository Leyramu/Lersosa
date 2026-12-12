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

package edge

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/leyramu/lersosa/pkg/security"
)

type assertionNonces struct{}

func (assertionNonces) Consume(context.Context, string, time.Duration) (bool, error) {
	return true, nil
}

func TestOnlySignedAuthContextBecomesPrincipal(t *testing.T) {
	t.Setenv("LERSOSA_INTERNAL_SERVICE_TOKEN", "test-only-service-credential")
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	issuer, err := security.NewJWTIssuer(security.JWTConfig{Issuer: "auth-test", Audience: "lersosa-api", KeyID: "sig", PrivateKey: key, AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := security.NewGatewayAssertionVerifier(security.GatewayAssertionConfig{Issuer: "auth-test", VerificationKeys: map[string]*rsa.PublicKey{"sig": &key.PublicKey}, Nonces: assertionNonces{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []string{"valid", "bare-headers", "user-token", "health"} {
		t.Run(scenario, func(t *testing.T) {
			called := false
			handler := NewInterceptor(verifier).Filter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				if scenario != "health" {
					principal, ok := security.PrincipalFromContext(r.Context())
					if !ok || principal.UserID != 7 || principal.ClientID != 9 || principal.AccessToken != "" {
						t.Fatal("trusted context missing")
					}
					if _, ok := security.ServiceCredentialFromContext(r.Context()); !ok {
						t.Fatal("downstream service credential missing")
					}
					if r.Header.Get("Authorization") != "" || r.Header.Get(security.HeaderClientFlag) != "" || r.Header.Get(security.HeaderGatewayAssertion) != "" || r.Header.Get("X-Lersosa-Authenticated-User-Id") != "" {
						t.Fatal("external authentication headers were retained")
					}
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			request := httptest.NewRequest("POST", "/v1/system/user/graphql", nil)
			request.Header.Set("X-Lersosa-Authenticated-User-Id", "999")
			request.Header.Set("X-Lersosa-Authenticated-Tenant-Id", "8")
			request.Header.Set(security.HeaderClientFlag, "untrusted-client-flag")
			request.Header.Set("Authorization", "Bearer user-token")
			switch scenario {
			case "valid":
				raw, err := security.NewGatewayAssertionSigner(issuer).Sign(&security.Principal{UserID: 7, TenantID: 8, ClientID: 9}, security.GatewayRequest{Method: "POST", EscapedPath: request.URL.EscapedPath()})
				if err != nil {
					t.Fatal(err)
				}
				request.Header.Set(security.HeaderGatewayAssertion, raw)
			case "user-token":
				raw, _, _ := issuer.Issue(&security.Principal{UserID: 7, TenantID: 8, ClientID: 9}, "session")
				request.Header.Set(security.HeaderGatewayAssertion, raw)
			case "health":
				request.URL.Path = "/healthz"
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			allowed := scenario == "valid" || scenario == "health"
			if called != allowed || (allowed && response.Code != http.StatusNoContent) || (!allowed && response.Code != http.StatusUnauthorized) {
				t.Fatalf("unexpected authentication result: %d", response.Code)
			}
		})
	}
}

func TestConfigPathsAlwaysRequireTrustedAuthentication(t *testing.T) {
	for _, path := range []string{"/system/config/public", "/v1/system/config/graphql"} {
		handler := NewInterceptor(nil).Filter(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("untrusted request reached BFF") }))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("POST", path, nil))
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("config bypassed trusted context: %d", response.Code)
		}
	}
}
