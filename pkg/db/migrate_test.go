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

package db

import (
	"os"
	"strings"
	"testing"

	atlaspostgres "ariga.io/atlas/sql/postgres"
	atlasschema "ariga.io/atlas/sql/schema"
	entschema "entgo.io/ent/dialect/sql/schema"
	"entgo.io/ent/schema/field"

	entmigrate "github.com/leyramu/lersosa/pkg/db/ent/migrate"
)

func TestBusinessBooleanColumnsUseIsPrefix(t *testing.T) {
	for _, table := range entmigrate.Tables {
		for _, column := range table.Columns {
			if column.Type == field.TypeBool && column.Name != "del_flag" && !strings.HasPrefix(column.Name, "is_") {
				t.Errorf("%s.%s: business boolean column must use is_ prefix", table.Name, column.Name)
			}
		}
	}
}

func TestClientIdentityDoesNotStoreTransportFlag(t *testing.T) {
	for _, table := range TablesBySchema("system_svc") {
		if table.Name != "sys_client" {
			continue
		}
		fields := make(map[string]bool)
		for _, column := range table.Columns {
			fields[column.Name] = true
		}
		if fields["client_flag"] {
			t.Fatal("client_flag is a per-request JWE, not a stored client identity")
		}
		for _, name := range []string{"client_id", "client_key", "client_secret"} {
			if !fields[name] {
				t.Fatalf("client identity lost %s", name)
			}
		}
		return
	}
	t.Fatal("system client schema is missing")
}

func TestUserTrigramAndPaginationIndexes(t *testing.T) {
	for _, table := range TablesBySchema("system_svc") {
		if table.Name != "sys_user" {
			continue
		}
		trigram, page := false, false
		for _, index := range table.Indexes {
			if index.Name == "idx_sys_user_user_name_trgm" && index.Annotation != nil && index.Annotation.Type == "GIN" && index.Annotation.OpClass == "public.gin_trgm_ops" {
				trigram = true
			}
			if index.Name == "idx_sys_user_tenant_page" {
				page = true
			}
		}
		if !trigram || !page {
			t.Fatalf("missing user trigram/pagination indexes: trigram=%v page=%v", trigram, page)
		}
		return
	}
	t.Fatal("missing user table")
}

func TestDictDataIndexesUseTypeID(t *testing.T) {
	for _, table := range TablesBySchema("system_svc") {
		if table.Name != "sys_dict_data" {
			continue
		}
		count := 0
		for _, index := range table.Indexes {
			if index.Name != "uniq_dict_data_tenant_type_value" && index.Name != "idx_dict_data_tenant_type_sort" && index.Name != "idx_dict_data_tenant_type_status" {
				continue
			}
			count++
			if len(index.Columns) != 3 || index.Columns[0].Name != "tenant_id" || index.Columns[1].Name != "dict_type_id" {
				t.Errorf("%s must index the tenant and dictionary type ID", index.Name)
			}
		}
		if count != 3 {
			t.Fatalf("expected 3 ID-based dictionary indexes, got %d", count)
		}
		return
	}
	t.Fatal("missing dictionary data table")
}

func TestBuiltinAndTenantSettingsHaveSeparateUniqueKeys(t *testing.T) {
	for _, table := range TablesBySchema("system_svc") {
		if table.Name != "sys_config" && table.Name != "sys_dict_type" && table.Name != "sys_dict_data" {
			continue
		}
		global, tenant := false, false
		for _, index := range table.Indexes {
			if !index.Unique || index.Annotation == nil {
				continue
			}
			global = global || index.Annotation.Where == "is_builtin = true"
			tenant = tenant || index.Annotation.Where == "is_builtin = false"
		}
		if !global || !tenant {
			t.Fatalf("%s lost builtin/tenant uniqueness boundary", table.Name)
		}
	}
}

func TestTrigramClassComparisonKeepsQualifiedDDL(t *testing.T) {
	class := &atlaspostgres.IndexOpClass{Name: "gin_trgm_ops"}
	other := &atlaspostgres.IndexOpClass{Name: "jsonb_path_ops"}
	current := &atlasschema.Schema{Tables: []*atlasschema.Table{{Indexes: []*atlasschema.Index{{Parts: []*atlasschema.IndexPart{{Attrs: []atlasschema.Attr{class}}, {Attrs: []atlasschema.Attr{other}}}}}}}}
	next := entschema.DiffFunc(func(_, _ *atlasschema.Schema) ([]atlasschema.Change, error) {
		if class.Name != "public.gin_trgm_ops" || other.Name != "jsonb_path_ops" {
			t.Fatalf("unexpected class normalization: %s, %s", class.Name, other.Name)
		}
		return nil, nil
	})
	if _, err := qualifyTrigramOpClasses(next).Diff(current, &atlasschema.Schema{}); err != nil {
		t.Fatal(err)
	}
}

func TestSearchIndexUpgradeSQLMatchesEntMetadata(t *testing.T) {
	content, err := os.ReadFile("../../docs/sql/patches/2026-10-28-pg-trgm-pagination.sql")
	if err != nil {
		t.Fatal(err)
	}
	script := string(content)
	count := 0
	for _, schema := range []string{"system_svc", "resource_svc", "stellar_svc", "generated_svc", "ai_svc"} {
		for _, table := range TablesBySchema(schema) {
			for _, index := range table.Indexes {
				if !strings.HasSuffix(index.Name, "_trgm") && !strings.HasSuffix(index.Name, "_tenant_page") && index.Name != "idx_sys_menu_page" {
					continue
				}
				columns := make([]string, len(index.Columns))
				for i, column := range index.Columns {
					columns[i] = `"` + column.Name + `"`
				}
				prefix := `CREATE INDEX CONCURRENTLY IF NOT EXISTS "` + index.Name + `" ON "` + schema + `"."` + table.Name + `" `
				definition := "(" + strings.Join(columns, ", ") + ");"
				if strings.HasSuffix(index.Name, "_trgm") {
					definition = "USING GIN (" + columns[0] + " public.gin_trgm_ops);"
				}
				if !strings.Contains(script, prefix+definition) {
					t.Errorf("upgrade SQL differs from Ent index %s", index.Name)
				}
				count++
			}
		}
	}
	if count != 78 || strings.Count(script, "CREATE INDEX CONCURRENTLY IF NOT EXISTS") != count {
		t.Fatalf("expected 78 matching indexes, got %d", count)
	}
}

func TestTablesBySchemaRetainsOnlyLocalForeignKeys(t *testing.T) {
	for _, schemaName := range []string{"system_svc", "resource_svc", "ai_svc", "stellar_svc"} {
		local := make(map[string]*entschema.Table)
		for _, table := range TablesBySchema(schemaName) {
			local[table.Name] = table
			if table.Schema != schemaName {
				t.Errorf("table %s schema = %q, want %q", table.Name, table.Schema, schemaName)
			}
		}
		for _, original := range entmigrate.Tables {
			table := local[original.Name]
			if table == nil {
				continue
			}
			want := 0
			for _, fk := range original.ForeignKeys {
				if local[fk.RefTable.Name] != nil {
					want++
				}
			}
			if len(table.ForeignKeys) != want {
				t.Errorf("%s foreign keys = %d, want %d local references", table.Name, len(table.ForeignKeys), want)
			}
			for _, fk := range table.ForeignKeys {
				if fk.RefTable != local[fk.RefTable.Name] {
					t.Errorf("%s foreign key %s points outside selected migration graph", table.Name, fk.Symbol)
				}
			}
		}
	}
}

func TestTablesBySchemaDoesNotShareMutableMigrationMetadata(t *testing.T) {
	for _, original := range entmigrate.Tables {
		for _, table := range TablesBySchema(entmigrate.SchemaForTable(original.Name)) {
			if table.Name != original.Name {
				continue
			}
			for i, column := range table.Columns {
				if column == original.Columns[i] {
					t.Fatalf("%s shares column %s with generated metadata", table.Name, column.Name)
				}
			}
			for i, index := range table.Indexes {
				if index == original.Indexes[i] {
					t.Fatalf("%s shares index %s with generated metadata", table.Name, index.Name)
				}
			}
			for _, column := range table.PrimaryKey {
				found := false
				for _, candidate := range table.Columns {
					found = found || column == candidate
				}
				if !found {
					t.Fatalf("%s primary key is outside its cloned columns", table.Name)
				}
			}
		}
	}
}

func TestTablesBySchemaIncludesStellarDiscoveryStatusID(t *testing.T) {
	for _, table := range TablesBySchema("stellar_svc") {
		if table.Name != "stellar_discovery" {
			continue
		}
		for _, column := range table.Columns {
			if column.Name == "status_id" {
				return
			}
		}
		t.Fatal("stellar_discovery migration table must include status_id")
	}
	t.Fatal("stellar_discovery migration table not found")
}

func TestTablesBySchemaUsesGeneratedSchemaMetadata(t *testing.T) {
	assertTableInSchema(t, "sys_oss", "resource_svc")
	for _, table := range TablesBySchema("system_svc") {
		if table.Name == "sys_oss" {
			t.Fatal("sys_oss must not be selected for system_svc")
		}
	}
}

func TestEveryMigrationTableHasGeneratedSchemaMetadata(t *testing.T) {
	for _, table := range entmigrate.Tables {
		if schemaName := entmigrate.SchemaForTable(table.Name); schemaName == "" {
			t.Errorf("migration table %q has no generated schema metadata", table.Name)
		}
	}
}

func assertTableInSchema(t *testing.T, tableName, schemaName string) {
	t.Helper()
	for _, table := range TablesBySchema(schemaName) {
		if table.Name == tableName {
			return
		}
	}
	t.Fatalf("table %q not found in schema %q", tableName, schemaName)
}

func TestMigrationDoesNotInferSchemaFromTableName(t *testing.T) {
	content, err := os.ReadFile("migrate.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	forbidden := []string{
		"schemaByTableName",
		"strings.HasPrefix(tableName",
		`tableName == "sys_oss"`,
	}
	for _, marker := range forbidden {
		if strings.Contains(source, marker) {
			t.Errorf("migrate.go must not infer schema using static table-name marker %q", marker)
		}
	}
}

func TestVectorIndexesAreDeclaredInEntSchema(t *testing.T) {
	want := map[string]string{
		"ai_knowledge": "idx_ai_knowledge_embedding_hnsw",
	}
	for _, table := range TablesBySchema("ai_svc") {
		name, expected := want[table.Name]
		if !expected {
			continue
		}
		for _, index := range table.Indexes {
			if index.Name != name {
				continue
			}
			if index.Annotation == nil || index.Annotation.Type != "hnsw" || index.Annotation.OpClass != "vector_cosine_ops" || len(index.Columns) != 1 || index.Columns[0].Name != "embedding" {
				t.Fatalf("invalid native vector index %s: %+v", name, index.Annotation)
			}
			delete(want, table.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("vector indexes are still outside Ent schema: %v", want)
	}
}
