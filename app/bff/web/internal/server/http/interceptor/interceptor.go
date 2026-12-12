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

package interceptor

import (
	"github.com/goforj/wire"

	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
	"github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/edge"
	"github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/operlog"
	"github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/timeout"
	pkgRedis "github.com/leyramu/lersosa/pkg/redis"
	pkgSecurity "github.com/leyramu/lersosa/pkg/security"
)

// ProviderSet HTTP 拦截规则及其依赖的提供者。
var ProviderSet = wire.NewSet(
	wire.FieldsOf(new(*conf.Bootstrap_Data), "Redis"),
	wire.Bind(new(pkgRedis.Config), new(*conf.Bootstrap_Data_Redis)),
	pkgRedis.ProviderSet,
	wire.Struct(new(pkgSecurity.RedisNonceStore), "Store"),
	wire.Bind(new(pkgSecurity.EdgeNonceStore), new(*pkgSecurity.RedisNonceStore)),
	wire.FieldsOf(new(*conf.Bootstrap_Server), "Edge", "Http"),
	wire.Bind(new(pkgSecurity.GatewayAssertionSettings), new(*conf.Bootstrap_Server_Edge)),
	pkgSecurity.NewConfiguredGatewayAssertionVerifier,
	wire.Bind(new(pkgSecurity.EdgeRequestAuthenticator), new(*pkgSecurity.GatewayAssertionVerifier)),
	edge.NewInterceptor,
	operlog.NewOperationLogInterceptor,
	wire.Bind(new(timeout.Settings), new(*conf.Bootstrap_Server_HTTP)),
	timeout.NewInterceptor,
)
