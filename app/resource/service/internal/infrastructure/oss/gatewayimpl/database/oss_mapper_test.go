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

package database

import (
	"context"
	"errors"
	"strings"
	"testing"

	"entgo.io/ent/dialect"

	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database/dataobject"
	store "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database/ent"
	pkgDB "github.com/leyramu/lersosa/pkg/db"
	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	"github.com/leyramu/lersosa/pkg/security"
)

type batchQueryDriver struct {
	dialect.Driver
	query string
	args  []any
}

var errBatchQueryCaptured = errors.New("captured batch query")

func (*batchQueryDriver) Dialect() string { return dialect.Postgres }
func (d *batchQueryDriver) Query(_ context.Context, query string, args, _ any) error {
	d.query = query
	d.args, _ = args.([]any)
	return errBatchQueryCaptured
}

func TestPageIDSetUsesEntDataScope(t *testing.T) {
	for _, platform := range []bool{false, true} {
		driver := &batchQueryDriver{}
		client := pkgEnt.NewClient(pkgEnt.Driver(driver))
		pkgDB.ApplyTenantIsolation(client)
		mapper := &OssMapper{store: store.NewOssStore(client)}
		ctx := security.WithPrincipal(context.Background(), &security.Principal{UserID: 7, TenantID: 42, Roles: []string{"superadmin"}})
		if platform {
			var err error
			ctx, err = security.ForPlatformData(ctx)
			if err != nil {
				t.Fatal(err)
			}
		}
		_, err := mapper.List(ctx, &dataobject.OssDo{Service: "rustfs"}, []int64{1, 2})
		if !errors.Is(err, errBatchQueryCaptured) {
			t.Fatal(err)
		}
		if strings.Contains(driver.query, `"tenant_id" =`) == platform {
			t.Fatalf("platform=%v: unexpected tenant predicate: %s %v", platform, driver.query, driver.args)
		}
		if !strings.Contains(driver.query, `"oss_id" IN`) {
			t.Fatalf("batch lost its ID restriction: %s", driver.query)
		}
		if !strings.Contains(driver.query, `"service" =`) {
			t.Fatalf("ID set bypassed the other filters: %s", driver.query)
		}
		if _, err := mapper.List(context.Background(), nil, []int64{1}); err == nil || errors.Is(err, errBatchQueryCaptured) {
			t.Fatalf("anonymous batch reached the database: %v", err)
		}
	}
}

func TestEnableAndAuditFieldsReachMutations(t *testing.T) {
	client := pkgEnt.NewClient()
	data := &dataobject.OssDo{ID: 1, IsEnable: false, Remark: new("audit")}
	create := client.Oss.Create()
	applyOssDoOnCreate(create, data)
	enabled, set := create.Mutation().IsEnable()
	if !set || enabled {
		t.Fatal("disabled flag was not explicitly persisted")
	}
	version, set := create.Mutation().Version()
	if !set || version != 0 {
		t.Fatal("required initial version is missing")
	}
	remark, set := create.Mutation().Remark()
	if !set || remark != "audit" {
		t.Fatal("common audit remark is missing")
	}
	update := client.Oss.UpdateOneID(1)
	applyOssDoOnUpdate(update, data)
	enabled, set = update.Mutation().IsEnable()
	if !set || enabled {
		t.Fatal("update lost disabled flag")
	}
	remark, set = update.Mutation().Remark()
	if !set || remark != "audit" {
		t.Fatal("update lost common audit remark")
	}
}
