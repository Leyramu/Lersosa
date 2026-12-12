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
	"slices"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/leyramu/lersosa/pkg/db/ent/dictdata"
	"github.com/leyramu/lersosa/pkg/db/ent/dicttype"
	"github.com/leyramu/lersosa/pkg/db/ent/message"
	"github.com/leyramu/lersosa/pkg/db/ent/session"
	"github.com/leyramu/lersosa/pkg/db/ent/sessionknowledgedocument"
	"github.com/leyramu/lersosa/pkg/db/ent/systemconfig"
	"github.com/leyramu/lersosa/pkg/db/ent/user"
	pkgSecurity "github.com/leyramu/lersosa/pkg/security"

	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
)

const (
	tenantIDField = "tenant_id"
	createByField = "create_by"
)

type tenantWhereMutation interface {
	WhereP(...func(*entsql.Selector))
}

// ApplyTenantIsolation installs tenant query and mutation guards on the Ent client.
func ApplyTenantIsolation(client *pkgEnt.Client) {
	if client == nil {
		return
	}
	client.Intercept(TenantQueryInterceptor())
	client.Use(TenantMutationHook())
}

// TenantQueryInterceptor appends tenant_id = current tenant to tenant-scoped queries.
func TenantQueryInterceptor() pkgEnt.Interceptor {
	return pkgEnt.TraverseFunc(func(ctx context.Context, query pkgEnt.Query) error {
		scope, err := pkgSecurity.ResolveDataScope(ctx)
		if err != nil {
			return err
		}
		if scope.CredentialLookup {
			if pkgEnt.SecurityQueryEntity(query) != pkgEnt.TypeSystemClient {
				return fmt.Errorf("credential lookup cannot access business data")
			}
			return nil
		}
		if scope.AuthenticationOperation != "" {
			if err := authorizeAuthenticationData(scope, pkgEnt.SecurityQueryEntity(query), 0); err != nil {
				return err
			}
		}
		if scope.IngestionTaskID > 0 {
			field, id, err := ingestionTaskResource(scope, pkgEnt.SecurityQueryEntity(query), 0)
			if err != nil {
				return err
			}
			if !pkgEnt.SecurityApplyQueryPredicate(query, ingestionTaskPredicate(field, id)) {
				return fmt.Errorf("query cannot enforce the claimed task resource")
			}
		}
		if !isTenantScopedQuery(query) {
			return nil
		}
		if !scope.Platform && (scope.AuthenticationOperation == "" || scope.TenantID > 0) {
			applyTenantQueryFilter(query, scope.TenantID)
		}
		if scope.Own {
			applyOwnQueryFilter(query, scope.ActorID, scope.TenantID)
		}
		return nil
	})
}

// TenantMutationHook injects tenant id on create and guards update/delete mutations.
func TenantMutationHook() pkgEnt.Hook {
	return func(next pkgEnt.Mutator) pkgEnt.Mutator {
		return pkgEnt.MutateFunc(func(ctx context.Context, mutation pkgEnt.Mutation) (pkgEnt.Value, error) {
			tenantScoped := isTenantScopedEntity(mutation.Type())
			scope, err := pkgSecurity.ResolveDataScope(ctx)
			if err != nil {
				return nil, err
			}
			if scope.CredentialLookup {
				return nil, fmt.Errorf("credential lookup cannot mutate data")
			}
			if mutation.Type() == pkgEnt.TypeDictData && mutation.Op().Is(pkgEnt.OpCreate) {
				if builtin, set := mutation.Field("is_builtin"); set && builtin == true {
					if err := pkgSecurity.RequirePlatform(ctx); err != nil {
						return nil, err
					}
					data := mutation.(*pkgEnt.DictDataMutation)
					typeID, _ := data.DictTypeID()
					allowed, err := data.Client().DictType.Query().Where(dicttype.IDEQ(typeID), dicttype.IsBuiltinEQ(true)).Exist(ctx)
					if err != nil {
						return nil, err
					}
					if !allowed {
						return nil, fmt.Errorf("builtin dictionary entries require a builtin dictionary type")
					}
				}
			}
			if isSharedBuiltinEntity(mutation.Type()) && pkgSecurity.RequirePlatform(ctx) != nil {
				if builtin, set := mutation.Field("is_builtin"); set && builtin == true {
					return nil, fmt.Errorf("only platform administrators can manage builtin settings")
				}
				if mutation.Op().Is(pkgEnt.OpUpdate | pkgEnt.OpUpdateOne | pkgEnt.OpDelete | pkgEnt.OpDeleteOne) {
					guarded, ok := mutation.(interface {
						IDs(context.Context) ([]int64, error)
						Client() *pkgEnt.Client
						WhereP(...func(*entsql.Selector))
					})
					if !ok {
						return nil, fmt.Errorf("mutation cannot enforce builtin setting ownership")
					}
					ids, err := guarded.IDs(ctx)
					if err != nil {
						return nil, err
					}
					var builtin bool
					if len(ids) > 0 {
						switch mutation.Type() {
						case pkgEnt.TypeDictType:
							builtin, err = guarded.Client().DictType.Query().Where(dicttype.IDIn(ids...), dicttype.IsBuiltinEQ(true)).Exist(ctx)
						case pkgEnt.TypeDictData:
							builtin, err = guarded.Client().DictData.Query().Where(dictdata.IDIn(ids...), dictdata.IsBuiltinEQ(true)).Exist(ctx)
						case pkgEnt.TypeSystemConfig:
							builtin, err = guarded.Client().SystemConfig.Query().Where(systemconfig.IDIn(ids...), systemconfig.IsBuiltinEQ(true)).Exist(ctx)
						}
					}
					if err != nil {
						return nil, err
					}
					if builtin {
						return nil, fmt.Errorf("builtin settings cannot be changed by a tenant administrator")
					}
					guarded.WhereP(entsql.FieldEQ("is_builtin", false))
				}
			}
			if scope.AuthenticationOperation != "" {
				if err := authorizeAuthenticationData(scope, mutation.Type(), mutation.Op()); err != nil {
					return nil, err
				}
			}
			if scope.IngestionTaskID > 0 {
				if err := guardIngestionTaskMutation(mutation, scope); err != nil {
					return nil, err
				}
			}
			if !tenantScoped && !pkgEnt.SecurityHasField(mutation.Type(), createByField) {
				return next.Mutate(ctx, mutation)
			}
			tenantID := scope.TenantID
			if err := applyAuditActor(mutation, scope.ActorID); err != nil {
				return nil, err
			}
			if err := guardTenantRelations(ctx, mutation, scope); err != nil {
				return nil, err
			}
			if !tenantScoped {
				return next.Mutate(ctx, mutation)
			}
			if scope.Platform {
				if mutation.Op().Is(pkgEnt.OpCreate) {
					return nil, fmt.Errorf("select a target tenant before creating tenant-scoped data")
				}
				if scope.Own {
					if owner := ownMutationPredicate(mutation.Type(), scope.ActorID, scope.TenantID); owner != nil {
						guarded, ok := mutation.(tenantWhereMutation)
						if !ok {
							return nil, fmt.Errorf("mutation cannot enforce owner scope")
						}
						guarded.WhereP(owner)
					}
				}
				return next.Mutate(ctx, mutation)
			}
			if value, exists := mutation.Field(tenantIDField); exists && value != int64(0) && value != tenantID {
				return nil, fmt.Errorf("mutation tenant conflicts with the authorized data scope")
			}
			if mutation.Op().Is(pkgEnt.OpCreate) {
				if mutation.Type() == pkgEnt.TypeSession && scope.Own {
					if owner, set := mutation.Field("user_id"); set && owner != int64(0) && owner != scope.ActorID {
						return nil, fmt.Errorf("session owner conflicts with authorized own-data scope")
					}
					if err := mutation.SetField("user_id", scope.ActorID); err != nil {
						return nil, err
					}
				}
				if value, exists := mutation.Field(tenantIDField); pkgEnt.SecurityTenantRequired(mutation.Type()) && (!exists || value == int64(0)) {
					if err := mutation.SetField(tenantIDField, tenantID); err != nil {
						return nil, err
					}
				}
			}
			if mutation.Op().Is(pkgEnt.OpUpdate | pkgEnt.OpUpdateOne | pkgEnt.OpDelete | pkgEnt.OpDeleteOne) {
				if guarded, ok := mutation.(tenantWhereMutation); ok {
					guarded.WhereP(tenantEntityPredicate(mutation.Type(), tenantID))
					if scope.Own {
						if owner := ownMutationPredicate(mutation.Type(), scope.ActorID, scope.TenantID); owner != nil {
							guarded.WhereP(owner)
						}
					}
				} else {
					return nil, fmt.Errorf("tenant-scoped mutation cannot apply its data predicate")
				}
			}
			return next.Mutate(ctx, mutation)
		})
	}
}

func applyOwnQueryFilter(query pkgEnt.Query, actor, tenantID int64) {
	switch q := query.(type) {
	case *pkgEnt.UserQuery:
		q.Where(user.IDEQ(actor))
	case *pkgEnt.SessionQuery:
		q.Where(session.UserIDEQ(actor))
	case *pkgEnt.MessageQuery:
		q.Where(message.HasSessionWith(session.UserIDEQ(actor), session.TenantIDEQ(tenantID)))
	case *pkgEnt.SessionKnowledgeDocumentQuery:
		q.Where(sessionknowledgedocument.HasSessionWith(session.UserIDEQ(actor), session.TenantIDEQ(tenantID)))
	}
}

func ownMutationPredicate(entity string, actor, tenantID int64) func(*entsql.Selector) {
	switch entity {
	case pkgEnt.TypeUser:
		return user.IDEQ(actor)
	case pkgEnt.TypeSession:
		return session.UserIDEQ(actor)
	case pkgEnt.TypeMessage:
		return message.HasSessionWith(session.UserIDEQ(actor), session.TenantIDEQ(tenantID))
	case pkgEnt.TypeSessionKnowledgeDocument:
		return sessionknowledgedocument.HasSessionWith(session.UserIDEQ(actor), session.TenantIDEQ(tenantID))
	}
	return nil
}

func isTenantScopedQuery(query pkgEnt.Query) bool {
	return isTenantScopedEntity(pkgEnt.SecurityQueryEntity(query))
}

func isTenantScopedEntity(entity string) bool {
	if pkgEnt.SecurityTenantRequired(entity) {
		return true
	}
	if pkgEnt.SecurityCompositeID(entity) {
		for _, edge := range pkgEnt.SecurityEdges(entity) {
			if edge.Field != "" && pkgEnt.SecurityTenantRequired(edge.Target) && pkgEnt.SecurityEntitySchema(edge.Target) == pkgEnt.SecurityEntitySchema(entity) {
				return true
			}
		}
	}
	return false
}

func guardTenantRelations(ctx context.Context, mutation pkgEnt.Mutation, scope pkgSecurity.DataScope) error {
	for _, edge := range pkgEnt.SecurityEdges(mutation.Type()) {
		// Cross-service relationships retain domain RPC validation; do not read another service's tables.
		if !pkgEnt.SecurityTenantRequired(edge.Target) || pkgEnt.SecurityEntitySchema(edge.Target) != pkgEnt.SecurityEntitySchema(mutation.Type()) {
			continue
		}
		values := append(slices.Clone(mutation.AddedIDs(edge.Name)), mutation.RemovedIDs(edge.Name)...)
		if len(values) == 0 {
			continue
		}
		if scope.Platform {
			return fmt.Errorf("select a target tenant before changing tenant-scoped associations")
		}
		seen := make(map[int64]struct{}, len(values))
		ids := make([]int64, 0, len(values))
		for _, value := range values {
			id, ok := value.(int64)
			if !ok || id <= 0 {
				return fmt.Errorf("invalid related id for %s.%s", mutation.Type(), edge.Name)
			}
			if _, duplicate := seen[id]; !duplicate {
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
		owner, ok := mutation.(interface{ Client() *pkgEnt.Client })
		if !ok {
			return fmt.Errorf("mutation cannot enforce related data scope")
		}
		exists, err := owner.Client().SecurityRelatedIDsExist(ctx, edge.Target, ids)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("related %s is outside the authorized data scope", edge.Target)
		}
	}
	return nil
}

func applyAuditActor(mutation pkgEnt.Mutation, actor int64) error {
	if !pkgEnt.SecurityHasField(mutation.Type(), createByField) {
		return nil
	}
	if mutation.Op().Is(pkgEnt.OpCreate) {
		if pkgEnt.SecurityHasField(mutation.Type(), "update_by") {
			if err := mutation.ResetField("update_by"); err != nil {
				return err
			}
		}
		if actor <= 0 {
			return mutation.ResetField(createByField)
		}
		return mutation.SetField(createByField, actor)
	}
	if mutation.Op().Is(pkgEnt.OpUpdate | pkgEnt.OpUpdateOne) {
		if _, set := mutation.Field(createByField); set {
			return fmt.Errorf("record creator cannot be changed")
		}
		if actor > 0 && pkgEnt.SecurityHasField(mutation.Type(), "update_by") {
			return mutation.SetField("update_by", actor)
		}
		if pkgEnt.SecurityHasField(mutation.Type(), "update_by") {
			return mutation.ResetField("update_by")
		}
	}
	return nil
}

func tenantSQLPredicate(tenantID int64) func(*entsql.Selector) {
	return func(selector *entsql.Selector) {
		selector.Where(entsql.EQ(selector.C(tenantIDField), tenantID))
	}
}

func tenantEntityPredicate(entity string, tenantID int64) func(*entsql.Selector) {
	if isSharedBuiltinEntity(entity) {
		return func(selector *entsql.Selector) {
			selector.Where(entsql.Or(entsql.EQ(selector.C(tenantIDField), tenantID), entsql.EQ(selector.C("is_builtin"), true)))
		}
	}
	if pkgEnt.SecurityTenantRequired(entity) {
		return tenantSQLPredicate(tenantID)
	}
	return func(selector *entsql.Selector) {
		for _, edge := range pkgEnt.SecurityEdges(entity) {
			if edge.Field == "" || !pkgEnt.SecurityTenantRequired(edge.Target) || pkgEnt.SecurityEntitySchema(edge.Target) != pkgEnt.SecurityEntitySchema(entity) {
				continue
			}
			table := entsql.Table(edge.Table).Schema(pkgEnt.SecurityEntitySchema(edge.Target))
			selector.Where(entsql.In(selector.C(edge.Field), entsql.Select(table.C(edge.IDColumn)).From(table).Where(entsql.EQ(table.C(tenantIDField), tenantID))))
		}
	}
}

func isSharedBuiltinEntity(entity string) bool {
	return entity == pkgEnt.TypeDictType || entity == pkgEnt.TypeDictData || entity == pkgEnt.TypeSystemConfig
}

func applyTenantQueryFilter(query pkgEnt.Query, tenantID int64) {
	if isTenantScopedQuery(query) {
		pkgEnt.SecurityApplyQueryPredicate(query, tenantEntityPredicate(pkgEnt.SecurityQueryEntity(query), tenantID))
	}
}
