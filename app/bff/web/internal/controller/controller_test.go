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

package controller

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"

	aicontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai"
	resourcecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource"
	stellarcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar"
	systemcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system"
)

func TestRegisterHTTPUsesWebV1Routes(t *testing.T) {
	for _, test := range []struct {
		name     string
		register func(*kratoshttp.Server)
		graphql  int
	}{
		{"ai", (&aicontroller.Controllers{}).RegisterHTTP, 3},
		{"resource", (&resourcecontroller.Controllers{}).RegisterHTTP, 2},
		{"stellar", (&stellarcontroller.Controllers{}).RegisterHTTP, 3},
		{"system", (&systemcontroller.Controllers{}).RegisterHTTP, 15},
	} {
		t.Run(test.name, func(t *testing.T) {
			apiRoot := filepath.Join("..", "..", "..", "..", "..", "api", "bff", "web", test.name)
			protos, err := filepath.Glob(filepath.Join(apiRoot, "*", "v1", "proto", "*.proto"))
			if err != nil {
				t.Fatal(err)
			}
			expected := make(map[string]bool)
			for _, path := range protos {
				source, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				for _, route := range regexp.MustCompile(`post:\s*"([^"]+/graphql)"`).FindAllStringSubmatch(string(source), -1) {
					expected[route[1]] = true
				}
			}
			schemas, err := filepath.Glob(filepath.Join(apiRoot, "*", "v1", "graphql", "schema.graphqls"))
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range schemas {
				resource := filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path))))
				endpoint := "/v1/" + test.name + "/" + resource + "/graphql"
				if !expected[endpoint] {
					t.Errorf("schema has no authoritative Proto route: %s", path)
				}
			}
			server := kratoshttp.NewServer()
			test.register(server)
			graphql := 0
			if err := server.WalkRoute(func(route kratoshttp.RouteInfo) error {
				if !strings.HasPrefix(route.Path, "/v1/") {
					t.Errorf("Web route must be versioned under /v1/: %s %s", route.Method, route.Path)
				}
				if strings.HasSuffix(route.Path, "/graphql") {
					if !expected[route.Path] {
						t.Errorf("registered route absent from Proto: %s", route.Path)
					}
					delete(expected, route.Path)
					graphql++
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if graphql != test.graphql {
				t.Fatalf("GraphQL routes: %d, want %d", graphql, test.graphql)
			}
			if len(expected) > 0 {
				t.Fatalf("Proto GraphQL routes missing from Kratos registration: %v", expected)
			}
		})
	}
}
