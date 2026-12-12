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

package convertor

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPascalCaseAndLowerFirst(t *testing.T) {
	if PascalCase("user_role") != "UserRole" || PascalCase("") != "" {
		t.Fatal("PascalCase result changed")
	}
	if LowerFirst("UserRole") != "userRole" || LowerFirst("") != "" {
		t.Fatal("LowerFirst result changed")
	}
}

func TestSingularize(t *testing.T) {
	for input, want := range map[string]string{"roles": "role", "policies": "policy", "status": "statu", "s": "s"} {
		if got := Singularize(input); got != want {
			t.Fatalf("Singularize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestUniqueImportsAndBuildImports(t *testing.T) {
	imports := []string{"example.com/a", "example.com/b", "example.com/a"}
	if got := UniqueImports(imports); !reflect.DeepEqual(got, []string{"example.com/a", "example.com/b"}) {
		t.Fatalf("unique imports = %#v", got)
	}
	if got := BuildImports(imports); !reflect.DeepEqual(got, []string{"\"example.com/a\"", "\"example.com/b\""}) {
		t.Fatalf("built imports = %#v", got)
	}
	if got := ExtractPkgAlias("example.com/foo/bar"); got != "bar" {
		t.Fatalf("package alias = %q", got)
	}
}

func TestFindModuleRootAndModuleName(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := FindModuleRoot(nested); got != root {
		t.Fatalf("module root = %q, want %q", got, root)
	}
	if got := ModuleName(root); got != "example.com/demo" {
		t.Fatalf("module name = %q", got)
	}
	missing := t.TempDir()
	if got := FindModuleRoot(missing); got != "" {
		t.Fatalf("missing module root = %q", got)
	}
	if got := ModuleName(missing); got != "" {
		t.Fatalf("missing module name = %q", got)
	}
}
