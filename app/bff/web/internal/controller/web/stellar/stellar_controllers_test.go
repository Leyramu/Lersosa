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

package stellar

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"

	candidatecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/candidate"
	knowncontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/known"
	typecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/type"
)

func TestRegisterHTTPIncludesTypeGraphQLRoute(t *testing.T) {
	server := kratoshttp.NewServer()

	(&Controllers{Type: typecontroller.NewController(nil)}).RegisterHTTP(server)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/stellar/type/graphql", strings.NewReader(`{"query":"{ missing }"}`))
	request.Header.Set("Content-Type", "application/json")
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"errors"`) {
		t.Fatalf("stellar type GraphQL route: status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestRegisterHTTPIncludesCandidateGraphQLRoute(t *testing.T) {
	server := kratoshttp.NewServer()
	(&Controllers{Candidate: candidatecontroller.NewController(nil)}).RegisterHTTP(server)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/stellar/candidate/graphql", strings.NewReader(`{"query":"{ missing }"}`))
	request.Header.Set("Content-Type", "application/json")
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"errors"`) {
		t.Fatalf("candidate GraphQL route: status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestRegisterHTTPDoesNotExposeUnmanagedUploadRoute(t *testing.T) {
	server := kratoshttp.NewServer()
	(&Controllers{Candidate: candidatecontroller.NewController(nil)}).RegisterHTTP(server)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/stellar/candidate/upload", strings.NewReader("{"))
	request.Header.Set("Content-Type", "application/json")
	server.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("unmanaged candidate upload route remains: body=%s", response.Body.String())
	}
}

func TestRegisterHTTPIncludesFrontendStellarGraphQLRoutes(t *testing.T) {
	server := kratoshttp.NewServer()
	controllers := &Controllers{
		Candidate: candidatecontroller.NewController(nil),
		Known:     knowncontroller.NewController(nil),
	}
	controllers.RegisterHTTP(server)
	for _, domain := range []string{"candidate", "known"} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/v1/stellar/"+domain+"/graphql", strings.NewReader(`{"query":"{ missing }"}`))
		request.Header.Set("Content-Type", "application/json")
		server.ServeHTTP(response, request)
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"errors"`) {
			t.Fatalf("%s GraphQL route: status=%d body=%s", domain, response.Code, response.Body.String())
		}
	}
	for _, domain := range []string{"info", "match", "review", "status", "discovery", "history"} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/v1/stellar/"+domain+"/graphql", strings.NewReader(`{"query":"{ missing }"}`))
		request.Header.Set("Content-Type", "application/json")
		server.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("old function-domain route %s still active: %d", domain, response.Code)
		}
	}
}

func TestRegisterHTTPDoesNotExposeRemovedWorkflowRoutes(t *testing.T) {
	server := kratoshttp.NewServer()
	(&Controllers{}).RegisterHTTP(server)
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/v1/stellar/workflow/data/page"},
		{http.MethodPost, "/v1/stellar/workflow/data/save"},
		{http.MethodPost, "/v1/stellar/workflow/data/modify"},
		{http.MethodPost, "/v1/stellar/workflow/data/remove"},
		{http.MethodPost, "/v1/stellar/workflow/screening/mark"},
		{http.MethodPost, "/v1/stellar/workflow/review/mark"},
		{http.MethodPost, "/v1/stellar/workflow/match/generate"},
		{http.MethodPost, "/v1/stellar/workflow/verify/final"},
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(route.method, route.path, strings.NewReader(`[`))
		request.Header.Set("Content-Type", "application/json")
		server.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("removed workflow route %s is still active: status=%d", route.path, response.Code)
		}
	}
}
