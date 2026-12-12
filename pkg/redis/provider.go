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

package redis

import (
	"github.com/goforj/wire"
	goRedis "github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/leyramu/lersosa/pkg/log"
)

// Config 描述 Redis 客户端需要的最小配置能力。
type Config interface {
	GetAddr() string
	GetPassword() string
	GetReadTimeout() *durationpb.Duration
	GetWriteTimeout() *durationpb.Duration
}

// NewClient 初始化并提供 Redis 客户端。
func NewClient(config Config, logger log.Logger) (*goRedis.Client, error) {
	logVal := log.NewHelper(logger)
	if config.GetAddr() == "" {
		return nil, nil
	}
	var readTimeout durationpb.Duration
	if config.GetReadTimeout() != nil {
		readTimeout = *config.GetReadTimeout()
	}
	var writeTimeout durationpb.Duration
	if config.GetWriteTimeout() != nil {
		writeTimeout = *config.GetWriteTimeout()
	}
	if err := InitRedisClient(
		config.GetAddr(),
		config.GetPassword(),
		readTimeout.AsDuration(),
		writeTimeout.AsDuration(),
	); err != nil {
		return nil, err
	}
	logVal.Debug("redis client initialized successfully")
	return GetRedisClient(), nil
}

// ProviderSet Redis 通用基础设施提供者。
var ProviderSet = wire.NewSet(
	wire.Bind(new(goRedis.Cmdable), new(*goRedis.Client)),
	NewClient,
	NewStore,
)
