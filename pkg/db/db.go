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
	"fmt"
	"sync"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/XSAM/otelsql"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"

	"github.com/leyramu/lersosa/pkg/db/ent"
)

// EntClient Ent 客户端.
type EntClient struct {
	client     *ent.Client
	sqlDB      *sql.DB
	once       sync.Once
	err        error
	migrateErr error
}

// InitEntClient 初始化全局 Ent 客户端.
func (entClient *EntClient) InitEntClient(driverName, dsn string, maxOpen, maxIdle int, connMaxLifetime time.Duration) error {
	return entClient.initEntClient(driverName, dsn, maxOpen, maxIdle, connMaxLifetime, true)
}

func (entClient *EntClient) initEntClient(driverName, dsn string, maxOpen, maxIdle int, connMaxLifetime time.Duration, migrate bool) error {
	entClient.once.Do(func() {
		attributes := otelsql.WithAttributes(
			semconv.DBSystemKey.String(driverName),
		)
		spanOptions := otelsql.WithSpanOptions(
			otelsql.SpanOptions{DisableErrSkip: true},
		)

		// 创建带 OTel 的数据库连接
		dbConn, err := otelsql.Open(driverName, dsn, attributes, spanOptions)
		if err != nil {
			entClient.err = err
			return
		}

		// 配置连接池
		if maxOpen > 0 {
			dbConn.SetMaxOpenConns(maxOpen)
		}
		if maxIdle > 0 {
			dbConn.SetMaxIdleConns(maxIdle)
		}
		if connMaxLifetime > 0 {
			dbConn.SetConnMaxLifetime(connMaxLifetime)
		}

		// 创建 Ent Driver
		drv := entsql.OpenDB(driverName, dbConn)

		// 创建 Ent Client
		entClient.client = ent.NewClient(ent.Driver(drv))
		entClient.sqlDB = dbConn

		// 启用租户隔离
		ApplyTenantIsolation(entClient.client)

		if !migrate {
			return
		}

		ctx := context.Background()
		schemaName := SchemaNameFromSearchPath(dsn)
		if schemaName == "ai_svc" {
			if _, err = dbConn.ExecContext(ctx, "CREATE EXTENSION IF NOT EXISTS vector"); err != nil {
				entClient.err = fmt.Errorf("db migrate: enable pgvector: %w", err)
				return
			}
		}

		// 迁移 Ent Schema
		entClient.migrateErr = MigrateEntSchemaBySearchPath(ctx, entClient.client, dsn)
		if entClient.migrateErr != nil {
			return
		}
	})

	if entClient.err != nil {
		return entClient.err
	}

	return entClient.migrateErr
}

// GetEntClient 获取全局 Ent 客户端.
func (entClient *EntClient) GetEntClient() *ent.Client {
	if entClient.client == nil {
		panic("Ent 客户端初始化失败")
	}
	return entClient.client
}

// GetSQLDB returns the SQL pool shared with the Ent client.
func (entClient *EntClient) GetSQLDB() *sql.DB {
	if entClient.sqlDB == nil {
		panic("SQL 客户端初始化失败")
	}
	return entClient.sqlDB
}

var entClientSingleton = &EntClient{}

// InitEntClient 初始化 Ent 客户端.
func InitEntClient(driverName, dsn string, maxOpen, maxIdle int, connMaxLifetime time.Duration) error {
	return entClientSingleton.InitEntClient(driverName, dsn, maxOpen, maxIdle, connMaxLifetime)
}

// GetEntClient 获取 Ent 客户端.
func GetEntClient() *ent.Client {
	return entClientSingleton.GetEntClient()
}

// GetSQLDB 获取与 Ent 共用的数据库连接池.
func GetSQLDB() *sql.DB {
	return entClientSingleton.GetSQLDB()
}
