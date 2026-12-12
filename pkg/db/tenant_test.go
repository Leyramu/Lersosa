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
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v3/transport"

	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	"github.com/leyramu/lersosa/pkg/db/ent/knowledgeingestiontask"
	pkgSecurity "github.com/leyramu/lersosa/pkg/security"
)

type authDataTransport struct {
	transport.Transporter
	operation string
}

func (tr authDataTransport) Operation() string { return tr.operation }

func tenantTraverser(t *testing.T) pkgEnt.Traverser {
	t.Helper()
	guard, ok := TenantQueryInterceptor().(pkgEnt.Traverser)
	if !ok {
		t.Fatal("tenant query interceptor does not implement pkgEnt.Traverser")
	}
	return guard
}

func TestPublicAuthDataScopeDoesNotAuthorizeBusinessTables(t *testing.T) {
	for _, fixture := range []struct {
		method string
		query  func(*pkgEnt.Client) pkgEnt.Query
		allow  bool
	}{
		{"Login", func(c *pkgEnt.Client) pkgEnt.Query { return c.User.Query() }, true},
		{"Refresh", func(c *pkgEnt.Client) pkgEnt.Query { return c.User.Query() }, true},
		{"TenantList", func(c *pkgEnt.Client) pkgEnt.Query { return c.Tenant.Query() }, true},
		{"TenantList", func(c *pkgEnt.Client) pkgEnt.Query { return c.User.Query() }, false},
		{"Login", func(c *pkgEnt.Client) pkgEnt.Query { return c.Oss.Query() }, false},
		{"Login", func(c *pkgEnt.Client) pkgEnt.Query { return c.Session.Query() }, false},
	} {
		client := pkgEnt.NewClient()
		query := fixture.query(client)
		ctx := transport.NewServerContext(context.Background(), authDataTransport{operation: "/gateway.auth.v1.proto.Auth/" + fixture.method})
		_, err := pkgSecurity.ServerMiddleware(nil)(func(ctx context.Context, _ any) (any, error) {
			return nil, tenantTraverser(t).Traverse(ctx, query)
		})(ctx, nil)
		if (err == nil) != fixture.allow {
			t.Fatalf("%s %T: allowed=%v err=%v", fixture.method, query, fixture.allow, err)
		}
	}
}

func TestGlobalQueriesRejectMissingScopeAndCredentialLookupCannotReadBusinessData(t *testing.T) {
	client := pkgEnt.NewClient()
	guard := tenantTraverser(t)
	if err := guard.Traverse(context.Background(), client.TenantPackage.Query()); err == nil {
		t.Fatal("global query without a data scope was permitted")
	}
	const operation = "/envoy.service.auth.v3.Authorization/Check"
	ctx := transport.NewServerContext(context.Background(), authDataTransport{operation: operation})
	_, err := pkgSecurity.ServerMiddleware(nil, pkgSecurity.WithAuthorizer(pkgSecurity.NewAuthorizer(nil, []string{operation})))(func(ctx context.Context, _ any) (any, error) {
		if err := guard.Traverse(ctx, client.SystemClient.Query()); err != nil {
			return nil, err
		}
		if err := guard.Traverse(ctx, client.TenantPackage.Query()); err == nil {
			t.Fatal("gateway credential lookup read business data")
		}
		return nil, nil
	})(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPublicRegistrationDoesNotAcceptAnAuditActor(t *testing.T) {
	ctx := transport.NewServerContext(context.Background(), authDataTransport{operation: "/gateway.auth.v1.proto.Auth/Register"})
	_, err := pkgSecurity.ServerMiddleware(nil)(func(ctx context.Context, _ any) (any, error) {
		ctx, err := pkgSecurity.ForAuthenticationTenant(ctx, 42)
		if err != nil {
			return nil, err
		}
		mutation := pkgEnt.NewClient().User.Create().SetCreateBy(99).Mutation()
		return TenantMutationHook()(pkgEnt.MutateFunc(func(_ context.Context, mutation pkgEnt.Mutation) (pkgEnt.Value, error) {
			if _, set := mutation.Field(createByField); set {
				t.Fatal("unauthenticated registration supplied a trusted audit actor")
			}
			return nil, nil
		})).Mutate(ctx, mutation)
	})(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIngestionTaskQueriesAreBoundToTheClaimedDocument(t *testing.T) {
	driver := &scopeQueryDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	ApplyTenantIsolation(client)
	ctx, err := pkgSecurity.ForIngestionTask(context.Background(), 42, 8, 99)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Knowledge.Query().All(ctx)
	if !errors.Is(err, errScopeQueryCaptured) {
		t.Fatal(err)
	}
	found := false
	for _, arg := range driver.args {
		found = found || arg == int64(99)
	}
	if !found || !strings.Contains(driver.query, `"document_id" =`) {
		t.Fatalf("claimed task did not constrain document: %s %v", driver.query, driver.args)
	}
	if err := tenantTraverser(t).Traverse(ctx, client.User.Query()); err == nil {
		t.Fatal("ingestion task accessed account data")
	}
}

func TestPlatformAccountQueriesKeepTheZeroTenantPredicate(t *testing.T) {
	driver := &scopeQueryDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	ApplyTenantIsolation(client)
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, Roles: []string{"superadmin"}})
	_, err := client.User.Query().All(ctx)
	if !errors.Is(err, errScopeQueryCaptured) || !strings.Contains(driver.query, `"tenant_id" =`) {
		t.Fatalf("platform account lost its concrete zero-tenant constraint: %s %v", driver.query, err)
	}
	if len(driver.args) != 1 || driver.args[0] != int64(0) {
		t.Fatalf("platform account query became global: %v", driver.args)
	}
}

func TestIngestionTaskMutationsCannotEscapeTheClaimedResource(t *testing.T) {
	ctx, err := pkgSecurity.ForIngestionTask(context.Background(), 42, 8, 99)
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct {
		name     string
		mutation func(*pkgEnt.Client) pkgEnt.Mutation
		allowed  bool
	}{
		{"implicit document", func(c *pkgEnt.Client) pkgEnt.Mutation { return c.Knowledge.Create().Mutation() }, true},
		{"matching document", func(c *pkgEnt.Client) pkgEnt.Mutation { return c.Knowledge.Create().SetDocumentID(99).Mutation() }, true},
		{"foreign document", func(c *pkgEnt.Client) pkgEnt.Mutation { return c.Knowledge.Create().SetDocumentID(100).Mutation() }, false},
		{"account", func(c *pkgEnt.Client) pkgEnt.Mutation { return c.User.Create().Mutation() }, false},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			driver := &scopeCountDriver{count: 1}
			client := pkgEnt.NewClient(pkgEnt.Driver(driver))
			ApplyTenantIsolation(client)
			called := false
			next := pkgEnt.MutateFunc(func(_ context.Context, mutation pkgEnt.Mutation) (pkgEnt.Value, error) {
				called = true
				if id, _ := mutation.Field("document_id"); id != int64(99) {
					t.Fatalf("task did not bind its document: %v", id)
				}
				return nil, nil
			})
			_, err := TenantMutationHook()(next).Mutate(ctx, fixture.mutation(client))
			if fixture.allowed != (err == nil && called) {
				t.Fatalf("task mutation allowed=%v called=%v err=%v", fixture.allowed, called, err)
			}
		})
	}
	driver := &scopeQueryDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	ApplyTenantIsolation(client)
	if _, err := client.KnowledgeIngestionTask.Delete().Exec(ctx); err == nil || driver.query != "" {
		t.Fatal("claimed task was allowed to delete queue records")
	}
}

func TestIngestionTaskUpdateSQLContainsItsClaimedTaskAndTenant(t *testing.T) {
	driver := &scopeQueryDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	ApplyTenantIsolation(client)
	ctx, err := pkgSecurity.ForIngestionTask(context.Background(), 42, 8, 99)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.KnowledgeIngestionTask.Update().Where(knowledgeingestiontask.IDEQ(100)).SetStatus("completed").Save(ctx)
	if !errors.Is(err, errScopeQueryCaptured) {
		t.Fatal(err)
	}
	for _, wanted := range []int64{42, 8, 100} {
		found := false
		for _, arg := range driver.args {
			found = found || arg == wanted
		}
		if !found {
			t.Fatalf("task update omitted scope %d: %s %v", wanted, driver.query, driver.args)
		}
	}
}

type scopeQueryDriver struct {
	dialect.Driver
	query string
	args  []any
}

var errScopeQueryCaptured = errors.New("captured scoped query")

func TestBuiltinQueriesExposeOnlyBuiltinAndCurrentTenantRows(t *testing.T) {
	driver := &scopeQueryDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	ApplyTenantIsolation(client)
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42, Roles: []string{"admin"}})
	for _, query := range []func() error{
		func() error { _, err := client.SystemConfig.Query().All(ctx); return err },
		func() error { _, err := client.DictType.Query().All(ctx); return err },
		func() error { _, err := client.DictData.Query().All(ctx); return err },
	} {
		if err := query(); !errors.Is(err, errScopeQueryCaptured) {
			t.Fatal(err)
		}
		if !strings.Contains(driver.query, `"is_builtin"`) || !strings.Contains(driver.query, " OR ") || !strings.Contains(driver.query, `"tenant_id" =`) {
			t.Fatalf("shared visibility lost builtin/current tenant boundary: %s", driver.query)
		}
	}
}

func TestTenantAdministratorCannotCreateBuiltinSettings(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42, Roles: []string{"admin"}})
	client := pkgEnt.NewClient()
	for _, mutation := range []pkgEnt.Mutation{
		client.SystemConfig.Create().SetIsBuiltin(true).Mutation(),
		client.DictType.Create().SetIsBuiltin(true).Mutation(),
		client.DictData.Create().SetIsBuiltin(true).Mutation(),
	} {
		called := false
		next := pkgEnt.MutateFunc(func(context.Context, pkgEnt.Mutation) (pkgEnt.Value, error) { called = true; return nil, nil })
		if _, err := TenantMutationHook()(next).Mutate(ctx, mutation); err == nil || called {
			t.Fatalf("ordinary administrator created builtin %s: called=%v err=%v", mutation.Type(), called, err)
		}
	}
}

func TestTenantAdministratorCannotModifyOrDeleteBuiltinSettings(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42, Roles: []string{"admin"}})
	driver := &scopeCountDriver{count: 1}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	ApplyTenantIsolation(client)
	for _, mutation := range []pkgEnt.Mutation{
		client.SystemConfig.UpdateOneID(99).Mutation(),
		client.DictType.UpdateOneID(99).Mutation(),
		client.DictData.UpdateOneID(99).Mutation(),
	} {
		for _, op := range []pkgEnt.Op{pkgEnt.OpUpdateOne, pkgEnt.OpDeleteOne} {
			mutation.(interface{ SetOp(pkgEnt.Op) }).SetOp(op)
			called := false
			next := pkgEnt.MutateFunc(func(context.Context, pkgEnt.Mutation) (pkgEnt.Value, error) { called = true; return nil, nil })
			if _, err := TenantMutationHook()(next).Mutate(ctx, mutation); err == nil || called {
				t.Fatalf("ordinary administrator mutated builtin %s: called=%v err=%v", mutation.Type(), called, err)
			}
		}
	}
}

func TestPlatformAdministratorCanModifyBuiltinSettings(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42, Roles: []string{"superadmin"}})
	client := pkgEnt.NewClient()
	for _, mutation := range []pkgEnt.Mutation{
		client.SystemConfig.UpdateOneID(99).Mutation(), client.DictType.UpdateOneID(99).Mutation(), client.DictData.UpdateOneID(99).Mutation(),
	} {
		called := false
		next := pkgEnt.MutateFunc(func(context.Context, pkgEnt.Mutation) (pkgEnt.Value, error) { called = true; return nil, nil })
		if _, err := TenantMutationHook()(next).Mutate(ctx, mutation); err != nil || !called {
			t.Fatalf("platform administrator rejected: called=%v err=%v", called, err)
		}
	}
}

func TestTenantDictionaryEntryMayReferenceASharedBuiltinType(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42, Roles: []string{"admin"}})
	driver := &scopeCountDriver{count: 1}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	ApplyTenantIsolation(client)
	mutation := client.DictData.Create().SetID(100).SetDictTypeID(99).SetIsBuiltin(false).Mutation()
	called := false
	next := pkgEnt.MutateFunc(func(_ context.Context, current pkgEnt.Mutation) (pkgEnt.Value, error) {
		called = true
		if tenant, _ := current.Field("tenant_id"); tenant != int64(42) {
			t.Fatalf("tenant override lost ownership: %v", tenant)
		}
		return nil, nil
	})
	if _, err := TenantMutationHook()(next).Mutate(ctx, mutation); err != nil || !called {
		t.Fatalf("shared type reference rejected: called=%v err=%v", called, err)
	}
	if !strings.Contains(driver.query, " OR ") || !strings.Contains(driver.query, `"is_builtin"`) {
		t.Fatalf("relation lookup did not include shared builtin types: %s", driver.query)
	}
}

type scopeCountRows struct {
	entsql.ColumnScanner
	count int
	read  bool
}

func (rows *scopeCountRows) Next() bool {
	if rows.read {
		return false
	}
	rows.read = true
	return true
}
func (*scopeCountRows) Close() error                            { return nil }
func (*scopeCountRows) Columns() ([]string, error)              { return []string{"count"}, nil }
func (*scopeCountRows) ColumnTypes() ([]*sql.ColumnType, error) { return nil, nil }
func (*scopeCountRows) Err() error                              { return nil }
func (*scopeCountRows) NextResultSet() bool                     { return false }
func (rows *scopeCountRows) Scan(dest ...any) error {
	target, ok := dest[0].(*int64)
	if !ok {
		return errors.New("unexpected count scan destination")
	}
	*target = int64(rows.count)
	return nil
}

type scopeCountDriver struct {
	scopeQueryDriver
	count int
}

func (driver *scopeCountDriver) Query(_ context.Context, query string, args, result any) error {
	driver.query = query
	driver.args, _ = args.([]any)
	rows, ok := result.(*entsql.Rows)
	if !ok {
		return errors.New("unexpected ent query result")
	}
	rows.ColumnScanner = &scopeCountRows{count: driver.count}
	return nil
}

func TestTenantAssociationRequiresVisibleRelatedRows(t *testing.T) {
	for _, count := range []int{0, 1} {
		driver := &scopeCountDriver{count: count}
		client := pkgEnt.NewClient(pkgEnt.Driver(driver))
		ApplyTenantIsolation(client)
		ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42})
		mutation := client.User.Update().AddRoleIDs(99).Mutation()
		called := false
		next := pkgEnt.MutateFunc(func(context.Context, pkgEnt.Mutation) (pkgEnt.Value, error) {
			called = true
			return nil, nil
		})
		_, err := TenantMutationHook()(next).Mutate(ctx, mutation)
		if count == 0 {
			if err == nil || called {
				t.Fatal("association to invisible role reached mutation")
			}
		} else if err != nil || !called {
			t.Fatalf("visible role rejected: %v", err)
		}
		if !strings.Contains(driver.query, "tenant_id") {
			t.Fatalf("related row lookup lacks tenant predicate: %s", driver.query)
		}
	}
}

func TestTenantRelationTableQueryRejectsMissingContext(t *testing.T) {
	client := pkgEnt.NewClient()
	guard := tenantTraverser(t)
	if err := guard.Traverse(context.Background(), client.UserRole.Query()); err == nil {
		t.Fatal("direct relation query without scope was permitted")
	}
}

func (driver *scopeQueryDriver) Dialect() string { return dialect.Postgres }
func (driver *scopeQueryDriver) Query(_ context.Context, query string, args, _ any) error {
	driver.query = query
	driver.args, _ = args.([]any)
	return errScopeQueryCaptured
}

func (driver *scopeQueryDriver) Exec(ctx context.Context, query string, args, result any) error {
	return driver.Query(ctx, query, args, result)
}

type scopeQueryTransaction struct{ *scopeQueryDriver }

func (*scopeQueryTransaction) Commit() error   { return nil }
func (*scopeQueryTransaction) Rollback() error { return nil }
func (driver *scopeQueryDriver) Tx(context.Context) (dialect.Tx, error) {
	return &scopeQueryTransaction{driver}, nil
}

func TestOwnDataFiltersActualEntQueries(t *testing.T) {
	for _, entity := range []string{"session", "message", "user"} {
		t.Run(entity, func(t *testing.T) {
			driver := &scopeQueryDriver{}
			client := pkgEnt.NewClient(pkgEnt.Driver(driver))
			ApplyTenantIsolation(client)
			ctx := pkgSecurity.ForOwnData(pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42}))
			var err error
			switch entity {
			case "session":
				_, err = client.Session.Query().All(ctx)
			case "message":
				_, err = client.Message.Query().All(ctx)
			case "user":
				_, err = client.User.Query().All(ctx)
			}
			if !errors.Is(err, errScopeQueryCaptured) {
				t.Fatal(err)
			}
			actorFiltered := false
			for _, arg := range driver.args {
				if arg == int64(7) {
					actorFiltered = true
				}
			}
			if !actorFiltered || !strings.Contains(driver.query, "user_id") {
				t.Fatalf("owner filter absent: %s %v", driver.query, driver.args)
			}
		})
	}
}

func TestOwnedSessionCannotAssignAnotherOwner(t *testing.T) {
	ctx := pkgSecurity.ForOwnData(pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42}))
	mutation := pkgEnt.NewClient().Session.Create().SetUserID(99).Mutation()
	called := false
	next := pkgEnt.MutateFunc(func(context.Context, pkgEnt.Mutation) (pkgEnt.Value, error) { called = true; return nil, nil })
	if _, err := TenantMutationHook()(next).Mutate(ctx, mutation); err == nil || called {
		t.Fatal("foreign session owner accepted")
	}
}

func TestAuditActorCannotBeSuppliedByBusinessInput(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 7, TenantID: 42})
	mutation := pkgEnt.NewClient().Role.Create().SetCreateBy(99).Mutation()
	next := pkgEnt.MutateFunc(func(_ context.Context, m pkgEnt.Mutation) (pkgEnt.Value, error) {
		if actor, _ := m.Field("create_by"); actor != int64(7) {
			t.Fatalf("spoofed audit actor=%v", actor)
		}
		return nil, nil
	})
	if _, err := TenantMutationHook()(next).Mutate(ctx, mutation); err != nil {
		t.Fatal(err)
	}
}

func TestTenantRegistryQueryDoesNotReceiveTenantPredicate(t *testing.T) {
	query := pkgEnt.NewClient().Tenant.Query()
	applyTenantQueryFilter(query, 101)

	predicates := reflect.ValueOf(query).Elem().FieldByName("predicates")
	if got := predicates.Len(); got != 0 {
		t.Fatalf("tenant registry predicate count = %d, want 0", got)
	}
}

func TestTenantScopeKeepsIsolationForSuperAdmin(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{
		UserID:   1,
		TenantID: 101,
		Roles:    []string{"superadmin"},
	})

	if scope, err := pkgSecurity.ResolveDataScope(ctx); err != nil || scope.Platform || scope.TenantID != 101 {
		t.Fatalf("scope = %+v, err = %v; want tenant 101", scope, err)
	}
}

func TestTenantScopeKeepsIsolationForOrdinaryAdmin(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{
		UserID:   1,
		TenantID: 101,
		Roles:    []string{"admin"},
	})

	if scope, err := pkgSecurity.ResolveDataScope(ctx); err != nil || scope.TenantID != 101 {
		t.Fatalf("scope = %+v, err = %v; want tenant 101", scope, err)
	}
}

func TestTenantQueryRejectsMissingContext(t *testing.T) {
	client := pkgEnt.NewClient()
	guard := tenantTraverser(t)
	for _, query := range []pkgEnt.Query{client.Oss.Query(), client.StellarTrainingRun.Query()} {
		if err := guard.Traverse(context.Background(), query); err == nil {
			t.Fatalf("tenant query %T with no scope was permitted", query)
		}
	}
}

func TestTenantMutationRejectsMissingOrForeignScope(t *testing.T) {
	for _, fixture := range []struct {
		name   string
		ctx    context.Context
		tenant int64
	}{
		{"missing", context.Background(), 0},
		{"foreign", pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 1, TenantID: 42}), 99},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			mutation := pkgEnt.NewClient().Oss.Create().SetTenantID(fixture.tenant).Mutation()
			called := false
			next := pkgEnt.MutateFunc(func(context.Context, pkgEnt.Mutation) (pkgEnt.Value, error) { called = true; return nil, nil })
			if _, err := TenantMutationHook()(next).Mutate(fixture.ctx, mutation); err == nil || called {
				t.Fatalf("invalid tenant write reached mutator: called=%v err=%v", called, err)
			}
		})
	}
}

func TestTenantMutationInjectsTenant(t *testing.T) {
	ctx := pkgSecurity.WithPrincipal(context.Background(), &pkgSecurity.Principal{UserID: 1, TenantID: 42})
	mutation := pkgEnt.NewClient().Oss.Create().Mutation()
	next := pkgEnt.MutateFunc(func(_ context.Context, m pkgEnt.Mutation) (pkgEnt.Value, error) {
		if got, _ := m.Field("tenant_id"); got != int64(42) {
			t.Fatalf("tenant_id=%v", got)
		}
		return nil, nil
	})
	if _, err := TenantMutationHook()(next).Mutate(ctx, mutation); err != nil {
		t.Fatal(err)
	}
}

func TestAuditFieldsMatchGeneratedSchemaMetadata(t *testing.T) {
	for _, typeName := range []string{"Role", "User", "Dept", "Menu", "Oss", "Session"} {
		if !pkgEnt.SecurityHasField(typeName, createByField) {
			t.Fatalf("%s schema must declare create_by", typeName)
		}
	}
}
