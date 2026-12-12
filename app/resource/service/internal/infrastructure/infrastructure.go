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

package infrastructure

import (
	"github.com/goforj/wire"

	"github.com/leyramu/lersosa/app/resource/service/internal/conf"
	ossGateway "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl"
	ossDatabase "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database"
	ossStore "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database/ent"
	ossConfigGateway "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl"
	ossConfigDatabase "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
	ossConfigStore "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database/ent"
	pkgCache "github.com/leyramu/lersosa/pkg/cache"
	pkgDB "github.com/leyramu/lersosa/pkg/db"
	pkgEvent "github.com/leyramu/lersosa/pkg/event"
	pkgIdempotency "github.com/leyramu/lersosa/pkg/idempotency"
	pkgOss "github.com/leyramu/lersosa/pkg/oss"
	pkgRedis "github.com/leyramu/lersosa/pkg/redis"
	pkgRegistry "github.com/leyramu/lersosa/pkg/registry"
	pkgTx "github.com/leyramu/lersosa/pkg/tx"
)

// CommonProviderSet Resource 服务通用基础设施提供者。
var CommonProviderSet = wire.NewSet(
	wire.FieldsOf(new(*conf.Bootstrap_Infrastructure), "Data", "Idempotency", "Registry"),
	wire.FieldsOf(new(*conf.Bootstrap_Infrastructure_Data), "Database", "Redis"),
	wire.Bind(new(pkgDB.EntConfig), new(*conf.Bootstrap_Infrastructure_Data_Database)),
	wire.Bind(new(pkgRedis.Config), new(*conf.Bootstrap_Infrastructure_Data_Redis)),
	wire.Bind(new(pkgIdempotency.Config), new(*conf.Bootstrap_Infrastructure_Idempotency)),
	wire.Bind(new(pkgRegistry.Config), new(*conf.Bootstrap_Infrastructure_Registry)),
	pkgRegistry.New,
	pkgDB.ProviderSet,
	pkgEvent.ProviderSet,
	pkgTx.ProviderSet,
	pkgRedis.ProviderSet,
	pkgCache.ProviderSet,
	wire.Bind(new(pkgIdempotency.Store), new(*pkgRedis.Store)),
	pkgOss.ProviderSet,
	pkgIdempotency.ProviderSet,
)

// OssProviderSet OSS 限界上下文基础设施提供者。
var OssProviderSet = wire.NewSet(
	ossStore.NewOssStore,
	ossDatabase.NewOssMapper,
	ossGateway.NewOssGatewayImpl,
)

// OssConfigProviderSet OSS 配置限界上下文基础设施提供者。
var OssConfigProviderSet = wire.NewSet(
	ossConfigStore.NewOssConfigStore,
	ossConfigDatabase.NewOssConfigMapper,
	ossConfigGateway.NewOssConfigGatewayImpl,
)

// ProviderSet 基础设施提供者。
var ProviderSet = wire.NewSet(
	CommonProviderSet,
	OssProviderSet,
	OssConfigProviderSet,
)
