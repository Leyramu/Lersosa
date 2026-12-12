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

package service_test

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"buf.build/go/protovalidate"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v3/middleware/validate"
	kratosgrpc "github.com/go-kratos/kratos/v3/transport/grpc"
	_ "github.com/lib/pq"
	"google.golang.org/protobuf/proto"

	v1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	ossadapter "github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/rpc"
	ossapplication "github.com/leyramu/lersosa/app/resource/service/internal/application/oss/service"
	ossdb "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database"
	ossstore "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database/ent"
	pkgDB "github.com/leyramu/lersosa/pkg/db"
	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/security"
)

// pageQueryCounter 统计进入数据库的 SQL 次数，用于验证分页在应用层完成
type pageQueryCounter struct {
	dialect.Driver
	queries atomic.Int32
}

func (d *pageQueryCounter) Query(ctx context.Context, query string, args, rows any) error {
	d.queries.Add(1)
	return d.Driver.Query(ctx, query, args, rows)
}

// validateRequest 将请求断言为原型消息后交给 protovalidate 校验，断言失败返回错误而非 panic
func validateRequest(request any) error {
	message, ok := request.(proto.Message)
	if !ok {
		return fmt.Errorf("validate: request %T is not a proto message", request)
	}
	return protovalidate.Validate(message)
}

// TestPageOssGRPCPostgresIDFilter 验证 OSS 分页过滤在真实 PostgreSQL 上只产生一条 SQL
func TestPageOssGRPCPostgresIDFilter(t *testing.T) {
	dsn := os.Getenv("LERSOSA_GRAPHQL_TEST_POSTGRES")
	if dsn == "" {
		t.Skip("set LERSOSA_GRAPHQL_TEST_POSTGRES to a dedicated test database on the running PostgreSQL")
	}
	address, err := url.Parse(dsn)
	if err != nil || address.Scheme != "postgres" || address.Host != "127.0.0.1:5432" || address.Path != "/lersosa_graphql_verify_20261023" || address.Query().Get("search_path") != "resource_svc" {
		t.Fatal("requires the dedicated localhost GraphQL verification database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS resource_svc`); err != nil {
		t.Fatal(err)
	}
	driver := entsql.OpenDB(dialect.Postgres, db)
	if err := pkgDB.MigrateEntSchema(ctx, pkgEnt.NewClient(pkgEnt.Driver(driver)), "resource_svc"); err != nil {
		t.Fatal(err)
	}
	// Fixtures are inserted only into the guarded disposable database, independently of tenant hooks.
	const first = int64(1000000000000000)
	if _, err := db.ExecContext(ctx, `INSERT INTO resource_svc.sys_oss
		(oss_id, tenant_id, object_key, file_name, original_name, file_suffix, url, create_time, update_time)
		SELECT $1::bigint+i, CASE WHEN i < 100 THEN 42 ELSE 43 END, 'file-'||i, 'file.png', 'file.png', 'png', '/file.png', now(), now()
		FROM generate_series(0, 100) AS i ON CONFLICT DO NOTHING`, first); err != nil {
		t.Fatal(err)
	}
	counter := &pageQueryCounter{Driver: driver}
	entClient := pkgEnt.NewClient(pkgEnt.Driver(counter))
	pkgDB.ApplyTenantIsolation(entClient)
	mapper := ossdb.NewOssMapper(ossstore.NewOssStore(entClient), nil, log.DefaultLogger)
	ossService := ossapplication.NewOssServiceImpl(mapper, nil, nil, nil, nil, log.DefaultLogger)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := kratosgrpc.NewServer(kratosgrpc.Listener(listener), kratosgrpc.Middleware(security.ServerMiddleware(nil,
		security.WithTrustedServices(map[string]string{"page-test": "test-only"})), validate.Validator(validateRequest)))
	v1.RegisterOssServer(server, ossadapter.NewOssAdapter(ossService, log.DefaultLogger))
	go func() {
		if err := server.Start(context.Background()); err != nil {
			t.Errorf("start RPC server: %v", err)
		}
	}()
	t.Cleanup(func() { _ = server.Stop(context.Background()); _ = listener.Close() })
	connection, err := kratosgrpc.NewClient(ctx, kratosgrpc.WithEndpoint(listener.Addr().String()), kratosgrpc.WithHealthCheck(false),
		kratosgrpc.WithMiddleware(security.ClientMiddleware()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	client := v1.NewOssClient(connection)
	trusted := security.WithServiceCredential(security.WithPrincipal(ctx, &security.Principal{UserID: 7, TenantID: 42}), "page-test", "test-only")
	for _, n := range []int{10, 100} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			ids := make([]int64, n)
			counter.queries.Store(0)
			started := time.Now()
			for i := range ids {
				ids[i] = first + int64(i)
				if _, err := client.GetOss(trusted, &v1.OssGetRequest{OssId: ids[i]}); err != nil {
					t.Fatal(err)
				}
			}
			before := time.Since(started)
			if counter.queries.Load() != int32(n) {
				t.Fatalf("single-get SQL=%d", counter.queries.Load())
			}
			counter.queries.Store(0)
			started = time.Now()
			reply, err := client.PageOss(trusted, &v1.OssPageRequest{PageNum: 1, PageSize: int32(n), OssIds: ids})
			if err != nil || reply.GetTotal() != int32(n) || len(reply.GetRows()) != n || counter.queries.Load() != 1 {
				t.Fatalf("page=%v SQL=%d error=%v", reply, counter.queries.Load(), err)
			}
			t.Logf("N=%d native RPC=%d->1 SQL=%d->1 elapsed=%s->%s", n, n, n, before, time.Since(started))
		})
	}
	filtered := func(request *v1.OssPageRequest, total int32, count int) {
		t.Helper()
		reply, err := client.PageOss(trusted, request)
		if err != nil || reply.GetTotal() != total || len(reply.GetRows()) != count {
			t.Fatalf("page=%v error=%v", reply, err)
		}
	}
	filtered(&v1.OssPageRequest{PageNum: 1, PageSize: 10}, 100, 10)
	filtered(&v1.OssPageRequest{PageNum: 1, PageSize: 10, OssIds: []int64{first, first + 100, first + 999}}, 1, 1)
	filtered(&v1.OssPageRequest{PageNum: 1, PageSize: 10, OssIds: []int64{first}, Service: new("rustfs")}, 0, 0)
	filtered(&v1.OssPageRequest{PageNum: 2, PageSize: 1, OssIds: []int64{first, first + 1, first + 2}}, 3, 1)
	queries := counter.queries.Load()
	for _, ids := range [][]int64{{0}, {1}, {-1}, make([]int64, 101)} {
		if _, err := client.PageOss(trusted, &v1.OssPageRequest{PageNum: 1, PageSize: 100, OssIds: ids}); err == nil || counter.queries.Load() != queries {
			t.Fatalf("invalid API ID filter reached SQL: %v", ids)
		}
	}
	if _, err := client.PageOss(ctx, &v1.OssPageRequest{PageNum: 1, PageSize: 10}); err == nil || counter.queries.Load() != queries {
		t.Fatal("anonymous request reached SQL")
	}
}
