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
	"context"
	"fmt"
	"net/url"
	"strings"

	atlaspostgres "ariga.io/atlas/sql/postgres"
	atlasschema "ariga.io/atlas/sql/schema"
	entschema "entgo.io/ent/dialect/sql/schema"

	"github.com/leyramu/lersosa/pkg/db/ent"
	entmigrate "github.com/leyramu/lersosa/pkg/db/ent/migrate"
)

const publicSchema = "public"

// MigrateEntSchemaBySearchPath migrates only the tables that belong to the first schema in the DSN search_path.
func MigrateEntSchemaBySearchPath(ctx context.Context, client *ent.Client, dsn string, opts ...entschema.MigrateOption) error {
	schemaName := SchemaNameFromSearchPath(dsn)
	if schemaName == "" {
		schemaName = publicSchema
	}
	return MigrateEntSchema(ctx, client, schemaName, opts...)
}

// MigrateEntSchema migrates only the tables that belong to schemaName.
func MigrateEntSchema(ctx context.Context, client *ent.Client, schemaName string, opts ...entschema.MigrateOption) error {
	schemaName = normalizeSchemaName(schemaName)
	if schemaName == "" {
		schemaName = publicSchema
	}
	tables, err := migrationTablesBySchema(schemaName)
	if err != nil {
		return err
	}
	if len(tables) == 0 {
		return fmt.Errorf("db migrate: no ent tables found for schema %q", schemaName)
	}
	opts = append([]entschema.MigrateOption{
		entschema.WithSchemaName(schemaName),
		entmigrate.WithForeignKeys(false),
		entschema.WithDiffHook(qualifyTrigramOpClasses),
	}, opts...)
	return entmigrate.Create(ctx, client.Schema, tables, opts...)
}

// Atlas inspects the operator name without its extension schema. Keep the
// comparison consistent with the qualified DDL required by service search_path.
func qualifyTrigramOpClasses(next entschema.Differ) entschema.Differ {
	return entschema.DiffFunc(func(current, desired *atlasschema.Schema) ([]atlasschema.Change, error) {
		for _, table := range current.Tables {
			for _, index := range table.Indexes {
				for _, part := range index.Parts {
					for _, attribute := range part.Attrs {
						if class, ok := attribute.(*atlaspostgres.IndexOpClass); ok && class.Name == "gin_trgm_ops" {
							class.Name = "public.gin_trgm_ops"
						}
					}
				}
			}
		}
		return next.Diff(current, desired)
	})
}

// TablesBySchema returns independent migration tables with only same-schema foreign keys.
// Unknown schemas or invalid generated metadata return no tables.
func TablesBySchema(schemaName string) []*entschema.Table {
	tables, _ := migrationTablesBySchema(schemaName)
	return tables
}

func migrationTablesBySchema(schemaName string) ([]*entschema.Table, error) {
	schemaName = normalizeSchemaName(schemaName)
	if schemaName == "" {
		schemaName = publicSchema
	}
	// Copy the complete graph first so references resolve to cloned tables and columns.
	clones, err := entschema.CopyTables(entmigrate.Tables)
	if err != nil {
		return nil, fmt.Errorf("db migrate: copy ent schema metadata: %w", err)
	}
	for i, table := range clones {
		original := entmigrate.Tables[i]
		// Ent CopyTables does not copy these table attributes.
		table.Schema = original.Schema
		table.Comment, table.View, table.Pos = original.Comment, original.View, original.Pos
		tableSchema := normalizeSchemaName(table.Schema)
		if tableSchema == "" {
			tableSchema = normalizeSchemaName(entmigrate.SchemaForTable(table.Name))
		}
		if tableSchema == "" {
			tableSchema = publicSchema
		}
		table.Schema = tableSchema
	}
	tables := make([]*entschema.Table, 0)
	for _, table := range clones {
		if table.Schema != schemaName {
			continue
		}
		local := table.ForeignKeys[:0]
		for _, fk := range table.ForeignKeys {
			if fk.RefTable.Schema == schemaName {
				local = append(local, fk)
			}
		}
		table.ForeignKeys = local
		tables = append(tables, table)
	}
	return tables, nil
}

// SchemaNameFromSearchPath extracts the first concrete schema name from lib/pq keyword DSNs or URL DSNs.
func SchemaNameFromSearchPath(dsn string) string {
	if schemaName := schemaFromURL(dsn); schemaName != "" {
		return schemaName
	}
	if schemaName := schemaFromKeywordDSN(dsn); schemaName != "" {
		return schemaName
	}
	return ""
}

func schemaFromURL(dsn string) string {
	u, err := url.Parse(strings.TrimSpace(dsn))
	if err != nil || u == nil || u.Scheme == "" {
		return ""
	}
	if schemaName := firstSearchPathSchema(u.Query().Get("search_path")); schemaName != "" {
		return schemaName
	}
	if options := u.Query().Get("options"); options != "" {
		return schemaFromOptions(options)
	}
	return ""
}

func schemaFromKeywordDSN(dsn string) string {
	fields := strings.Fields(dsn)
	for i, field := range fields {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = trimDSNValue(value)
		switch key {
		case "search_path":
			return firstSearchPathSchema(value)
		case "options":
			if schemaName := schemaFromOptions(value); schemaName != "" {
				return schemaName
			}
		}
		if strings.EqualFold(key, "-c") && i+1 < len(fields) {
			if optKey, optValue, ok := strings.Cut(fields[i+1], "="); ok && strings.EqualFold(optKey, "search_path") {
				return firstSearchPathSchema(optValue)
			}
		}
	}
	return ""
}

func schemaFromOptions(options string) string {
	fields := strings.Fields(options)
	for i, field := range fields {
		if strings.EqualFold(field, "-c") && i+1 < len(fields) {
			if key, value, ok := strings.Cut(fields[i+1], "="); ok && strings.EqualFold(key, "search_path") {
				return firstSearchPathSchema(value)
			}
		}
		if strings.HasPrefix(strings.ToLower(field), "-csearch_path=") {
			return firstSearchPathSchema(strings.TrimPrefix(field, "-csearch_path="))
		}
	}
	return ""
}

func firstSearchPathSchema(searchPath string) string {
	for part := range strings.SplitSeq(searchPath, ",") {
		schemaName := normalizeSchemaName(part)
		if schemaName != "" && schemaName != "$user" {
			return schemaName
		}
	}
	return ""
}

func normalizeSchemaName(schemaName string) string {
	return strings.Trim(trimDSNValue(schemaName), `"`)
}

func trimDSNValue(value string) string {
	return strings.Trim(strings.TrimSpace(value), `'"`)
}
