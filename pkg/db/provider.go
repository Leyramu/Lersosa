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
	"database/sql"

	"github.com/goforj/wire"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/leyramu/lersosa/pkg/db/ent"
	"github.com/leyramu/lersosa/pkg/log"

	_ "github.com/lib/pq"
)

// EntConfig 描述 Ent 客户端需要的最小配置能力。
type EntConfig interface {
	GetDriver() string
	GetSource() string
	GetMaxOpenConns() int32
	GetMaxIdleConns() int32
	GetConnMaxLifetime() *durationpb.Duration
}

// NewEntClient 初始化并提供 Ent 客户端。
func NewEntClient(config EntConfig, logger log.Logger) (*ent.Client, error) {
	return newEntClient(config, logger, true)
}

// NewEntClientWithoutMigration 初始化只负责运行时读写的 Ent 客户端。
func NewEntClientWithoutMigration(config EntConfig, logger log.Logger) (*ent.Client, error) {
	return newEntClient(config, logger, false)
}

func newEntClient(config EntConfig, logger log.Logger, migrate bool) (*ent.Client, error) {
	logVal := log.NewHelper(logger)
	var connMaxLifetime durationpb.Duration
	if config.GetConnMaxLifetime() != nil {
		connMaxLifetime = *config.GetConnMaxLifetime()
	}
	if err := entClientSingleton.initEntClient(
		config.GetDriver(),
		config.GetSource(),
		int(config.GetMaxOpenConns()),
		int(config.GetMaxIdleConns()),
		connMaxLifetime.AsDuration(),
		migrate,
	); err != nil {
		return nil, err
	}
	logVal.Debug("ent db client initialized successfully")
	return GetEntClient(), nil
}

// NewSQLDB provides the SQL pool initialized by NewEntClient.
func NewSQLDB(_ *ent.Client) *sql.DB {
	return GetSQLDB()
}

// ProviderSet 数据库通用基础设施提供者。
var ProviderSet = wire.NewSet(
	NewEntClient,
	NewSQLDB,
)
