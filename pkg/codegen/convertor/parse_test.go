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
	"testing"
)

func writeSource(t *testing.T, name, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDeriveACLModelDisambiguatesBatchReplyByPageContract(t *testing.T) {
	path := writeSource(t, "reply.go", `package sample
type OssGetReply struct { OssId int64 }
type OssBatchGetReply struct { Rows []*OssGetReply }
type OssPageReply struct { Rows []*OssGetReply; Total int32 }
`)
	model, err := deriveACLModel(filepath.Dir(path))
	if err != nil || model != "Oss" {
		t.Fatalf("model=%q err=%v", model, err)
	}
}

func TestParseStructAccumulatesFirstAndFilenameMatch(t *testing.T) {
	path := writeSource(t, "target.go", `package sample
type First struct { Common string; Before int }
type Target struct { Common int64; After *string }
type Last struct { Ignore bool }
`)
	got, err := ParseStruct(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Target" || got.PkgName != "sample" {
		t.Fatalf("identity = %q/%q", got.PkgName, got.Name)
	}
	if len(got.Fields) != 4 || got.Fields[0].Name != "Common" || got.Fields[3].Name != "After" {
		t.Fatalf("field order = %#v", got.Fields)
	}
	if got.FieldMap["Common"].Type != "int64" || got.FieldMap["Before"].Type != "int" {
		t.Fatalf("field map = %#v", got.FieldMap)
	}
}

func TestParseStructFallsBackToFirstAndKeepsEmptyPackage(t *testing.T) {
	first := writeSource(t, "other.go", "package sample\ntype One struct { A int }\ntype Two struct { B bool }\n")
	got, err := ParseStruct(first)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "One" || len(got.Fields) != 1 || got.Fields[0].Name != "A" {
		t.Fatalf("first struct = %#v", got)
	}
	empty := writeSource(t, "empty.go", "package empty\nconst value = 1\n")
	got, err = ParseStruct(empty)
	if err != nil {
		t.Fatal(err)
	}
	if got.PkgName != "empty" || got.Name != "" || len(got.Fields) != 0 || got.FieldMap == nil {
		t.Fatalf("empty struct result = %#v", got)
	}
}

func TestParseAllStructsIncludesEveryExplicitFieldName(t *testing.T) {
	path := writeSource(t, "source.go", `package sample
type First struct { A, B int; Embedded; Tags []string }
type Second struct { Value map[string]any }
`)
	got, err := ParseAllStructs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "First" || got[1].Name != "Second" {
		t.Fatalf("structs = %#v", got)
	}
	if len(got[0].Fields) != 3 || got[0].Fields[0].Name != "A" || got[0].Fields[1].Name != "B" || got[0].Fields[2].Type != "[]string" {
		t.Fatalf("first fields = %#v", got[0].Fields)
	}
	if got[1].Fields[0].Type != "map[string]any" {
		t.Fatalf("second fields = %#v", got[1].Fields)
	}
}

func TestFindStructMissingNameReturnsEmpty(t *testing.T) {
	path := writeSource(t, "source.go", "package sample\ntype First struct { A int }\n")
	got, err := FindStruct(path, "Missing")
	if err != nil || got.Name != "" || got.FieldMap != nil {
		t.Fatalf("missing result = %#v, %v", got, err)
	}
	got, err = FindStruct(path, "First")
	if err != nil || got.Name != "First" || got.Fields[0].Name != "A" {
		t.Fatalf("found result = %#v, %v", got, err)
	}
}

func TestParseFunctionsReturnInputErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.go")
	bad := writeSource(t, "bad.go", "package sample\ntype Broken struct {\n")
	for _, path := range []string{missing, bad} {
		if _, err := ParseStruct(path); err == nil {
			t.Fatalf("ParseStruct(%s) returned no error", path)
		}
		if _, err := ParseAllStructs(path); err == nil {
			t.Fatalf("ParseAllStructs(%s) returned no error", path)
		}
		if _, err := FindStruct(path, "X"); err == nil {
			t.Fatalf("FindStruct(%s) returned no error", path)
		}
	}
}
