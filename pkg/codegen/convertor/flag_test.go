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

func TestServiceConversionConfigExcludesProtocolGeneration(t *testing.T) {
	config := reflect.TypeFor[Config]()
	for _, name := range []string{"PbPairs", "PbAggregate", "Custom"} {
		if _, exists := config.FieldByName(name); exists {
			t.Errorf("service conversion configuration exposes forbidden protocol generation hook %s", name)
		}
	}
	if _, exists := reflect.TypeFor[CompositionSource]().FieldByName("Converter"); exists {
		t.Fatal("composition sources must not reference other converters")
	}
}

func TestFlagConversionPreservesFalse(t *testing.T) {
	got := BuildConversion(Field{Name: "IsEnable", Type: "bool"}, Field{Name: "IsEnable", Type: "*bool"}, "src", PolicyOptions{})
	if got != "new(src.IsEnable)" {
		t.Fatalf("boolean pointer conversion must preserve false: %s", got)
	}
}

func TestSingleEdgeNameMatchesDestinationType(t *testing.T) {
	path := filepath.Join(t.TempDir(), "post.go")
	if err := os.WriteFile(path, []byte("package ent\ntype PostEdges struct { Dept *Dept }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ fieldType, want string }{
		{"string", "ptrutil.From(postDeptName(src))"},
		{"*string", "postDeptName(src)"},
	} {
		t.Run(tc.fieldType, func(t *testing.T) {
			funcs := []ConvertorFunc{{FuncName: "ToPostDoFromEnt"}}
			ApplyEntEdgeMappings(path, StructInfo{Name: "Post"}, StructInfo{Fields: []Field{{Name: "DeptName", Type: tc.fieldType}}}, funcs, EntEdgeRules{SingleNames: true})
			if len(funcs[0].Mappings) != 1 || funcs[0].Mappings[0].Conversion != tc.want {
				t.Fatalf("edge name mappings: %#v", funcs[0].Mappings)
			}
		})
	}
}
