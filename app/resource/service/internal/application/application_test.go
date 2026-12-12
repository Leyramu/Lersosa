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

package application_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	ossdto "github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto"
	configdto "github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	ossquery "github.com/leyramu/lersosa/app/resource/service/internal/application/oss/command/query"
	ossservice "github.com/leyramu/lersosa/app/resource/service/internal/application/oss/service"
	ossability "github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/ability"
	ossmodel "github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/model"

	ossdb "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database"
	ossstore "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database/ent"
	ossconfigdb "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
	ossconfigstore "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database/ent"
	pkgDB "github.com/leyramu/lersosa/pkg/db"
	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	"github.com/leyramu/lersosa/pkg/security"
)

type nativeBatchDriver struct {
	dialect.Driver
	statement string
	arguments []any
}

var errNativeBatchCaptured = errors.New("batch SQL captured")

type removalGateway struct {
	ids   []*int64
	calls int
}

func (*removalGateway) Save(context.Context, *ossmodel.OssA) error {
	return errors.New("unexpected upload")
}
func (*removalGateway) Modify(context.Context, *ossmodel.OssE) error {
	return errors.New("unexpected modification")
}
func (g *removalGateway) Remove(_ context.Context, ids []*int64, keys map[string][]string, configs map[string]ossmodel.OssStorageConfigV) error {
	g.calls++
	g.ids = ids
	if len(keys) != 0 || len(configs) != 0 {
		return errors.New("failed lookup must not produce cleanup facts")
	}
	return nil
}

func TestOssServiceReadsConfigurationWithoutQueryHandlers(t *testing.T) {
	driver := &nativeBatchDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	pkgDB.ApplyTenantIsolation(client)
	mapper := ossdb.NewOssMapper(ossstore.NewOssStore(client), nil, nil)
	configMapper := ossconfigdb.NewOssConfigMapper(ossconfigstore.NewOssConfigStore(client), nil, nil)
	qry := ossquery.NewPrepareSaveOssQryExe(mapper, configMapper)
	ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 7, TenantID: 42})
	if _, _, err := qry.Execute(ctx, ossdto.NewPrepareSaveOssQry(0, "invalid-service", strings.NewReader("content"))); err == nil || driver.statement != "" {
		t.Fatal("invalid storage service reached database")
	}
	service := ossservice.NewOssServiceImpl(mapper, nil, nil, nil, configMapper, nil)
	cmd := &ossdto.SaveOssCmd{Service: "rustfs", Content: strings.NewReader("content")}
	if err := service.SaveOss(ctx, cmd); !errors.Is(err, errNativeBatchCaptured) {
		t.Fatalf("configuration failure was not propagated before upload: %v", err)
	}
	projection, _, _ := strings.Cut(driver.statement, " FROM ")
	for _, field := range []string{"secret_key", "access_key", "bucket_name", "endpoint"} {
		if !strings.Contains(projection, field) {
			t.Fatalf("missing internal configuration field %s: %s", field, projection)
		}
	}
	for _, field := range []string{"remark", "create_by", "update_by"} {
		if strings.Contains(projection, field) {
			t.Fatalf("unnecessary configuration field %s: %s", field, projection)
		}
	}
	if !strings.Contains(driver.statement, "is_default") || !strings.Contains(driver.statement, "is_enable") {
		t.Fatalf("lost usable default constraints: %s", driver.statement)
	}
	if reflect.TypeFor[configdto.GetDefaultOssConfigQry]().NumField() != 0 {
		t.Fatal("empty Proto query must not carry internal service selector")
	}
}

func TestOssRemovalStillDeletesRecordsWhenStorageLookupFails(t *testing.T) {
	driver := &nativeBatchDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	pkgDB.ApplyTenantIsolation(client)
	mapper := ossdb.NewOssMapper(ossstore.NewOssStore(client), nil, nil)
	writer := &removalGateway{}
	service := ossservice.NewOssServiceImpl(mapper, ossability.NewOssDomainService(writer, nil), nil, nil, nil, nil)
	ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 7, TenantID: 42})
	if err := service.RemoveOss(ctx, &ossdto.RemoveOssCmd{OssIDs: []int64{1000000000000001}}); err != nil {
		t.Fatal(err)
	}
	if writer.calls != 1 || len(writer.ids) != 1 || *writer.ids[0] != 1000000000000001 {
		t.Fatalf("database removal was skipped after read failure: %+v", writer)
	}
}

func (*nativeBatchDriver) Dialect() string { return dialect.Postgres }
func (d *nativeBatchDriver) Query(_ context.Context, statement string, args, _ any) error {
	d.statement = statement
	d.arguments = args.([]any)
	return errNativeBatchCaptured
}

func TestAllOriginalMapperListsFilterIDsInEnt(t *testing.T) {
	driver := &nativeBatchDriver{}
	client := pkgEnt.NewClient(pkgEnt.Driver(driver))
	pkgDB.ApplyTenantIsolation(client)
	cases := []struct {
		name   string
		mapper any
	}{
		{"oss_config", ossconfigdb.NewOssConfigMapper(ossconfigstore.NewOssConfigStore(client), nil, nil)},
		{"oss", ossdb.NewOssMapper(ossstore.NewOssStore(client), nil, nil)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list := reflect.ValueOf(tc.mapper).MethodByName("List")
			typ := list.Type()
			if typ.NumIn() == 0 {
				t.Fatal("missing original List")
			}
			args := make([]reflect.Value, typ.NumIn())
			ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 7, TenantID: 42, Roles: []string{"superadmin"}})
			args[0] = reflect.ValueOf(ctx)
			for i := 1; i < len(args)-1; i++ {
				args[i] = reflect.Zero(typ.In(i))
			}
			args[len(args)-1] = reflect.ValueOf([]int64{1000000000000001, 1000000000000002})
			driver.statement = ""
			driver.arguments = nil
			var result []reflect.Value
			if typ.IsVariadic() {
				result = list.CallSlice(args)
			} else {
				result = list.Call(args)
			}
			if value := result[len(result)-1].Interface(); value == nil || !errors.Is(value.(error), errNativeBatchCaptured) {
				t.Fatalf("batch did not reach Ent: %v", value)
			}
			if !strings.Contains(driver.statement, " IN (") {
				t.Fatalf("missing ID-set predicate: %s", driver.statement)
			}
			for _, id := range []int64{1000000000000001, 1000000000000002} {
				found := false
				for _, arg := range driver.arguments {
					if value, ok := arg.(int64); ok && value == id {
						found = true
					}
				}
				if !found {
					t.Fatalf("missing ID %d in %v", id, driver.arguments)
				}
			}
			// Tenant-bearing tables must retain their ordinary isolation predicate.
			entity := strings.TrimSuffix(reflect.TypeOf(tc.mapper).Elem().Name(), "Mapper")
			if entity == "Config" {
				entity = pkgEnt.TypeSystemConfig
			}
			if entity == "Document" {
				entity = pkgEnt.TypeKnowledgeDocument
			}
			if pkgEnt.SecurityTenantRequired(entity) && !strings.Contains(driver.statement, "\"tenant_id\" =") {
				t.Fatalf("batch bypassed tenant scope: %s", driver.statement)
			}
		})
	}
}

func TestSaveExecutorsOnlyUseMapperForIDStateReads(t *testing.T) {
	root := filepath.Join("..", "application")
	targets := []string{
		filepath.Join(root, "oss", "command", "save_oss_cmd_exe.go"),
		filepath.Join(root, "ossconfig", "command", "save_oss_config_cmd_exe.go"),
	}
	for _, target := range targets {
		t.Run(filepath.ToSlash(target), func(t *testing.T) {
			content, err := os.ReadFile(target)
			if err != nil {
				t.Fatalf("read %s: %v", target, err)
			}
			source := string(content)
			forbidden := []string{
				".mapper.Save(",
				".mapper.Modify(",
				".mapper.Remove(",
			}
			for _, marker := range forbidden {
				if strings.Contains(source, marker) {
					t.Fatalf("%s must not write through mapper marker %q", target, marker)
				}
			}
		})
	}
}

func TestOssWriteExecutorsDoNotReadOrPublishQueries(t *testing.T) {
	for _, name := range []string{"save_oss_cmd_exe.go", "remove_oss_cmd_exe.go"} {
		content, err := os.ReadFile(filepath.Join("oss", "command", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{"gatewayimpl/database", "pkg/event", "command/query", "OssStorageConfigQuery", "mapper.Get(", "mapper.ListByIDs("} {
			if strings.Contains(string(content), marker) {
				t.Errorf("%s: write executor still contains read dependency %s", name, marker)
			}
		}
	}
}

func TestPageExecutorsPaginateInApplicationAfterListQuery(t *testing.T) {
	root := filepath.Join("..", "application")
	targets := []string{
		filepath.Join(root, "oss", "command", "query", "page_oss_qry_exe.go"),
		filepath.Join(root, "ossconfig", "command", "query", "page_oss_config_qry_exe.go"),
	}
	for _, target := range targets {
		t.Run(filepath.ToSlash(target), func(t *testing.T) {
			content, err := os.ReadFile(target)
			if err != nil {
				t.Fatalf("read %s: %v", target, err)
			}
			source := string(content)
			required := []string{".mapper.List(", "paginate", "len(rows)"}
			for _, marker := range required {
				if !strings.Contains(source, marker) {
					t.Fatalf("%s must query with List and paginate in application; missing %q", target, marker)
				}
			}
			if strings.Contains(source, ".mapper.Page(") {
				t.Fatalf("%s must not call mapper Page", target)
			}
		})
	}
}
