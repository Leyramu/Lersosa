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

package http

import (
	genWeb "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"
	"go.opentelemetry.io/otel"

	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/log/requestlog"

	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
	edgeInterceptor "github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/edge"
	operLogInterceptor "github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/operlog"
	timeoutInterceptor "github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor/timeout"

	aiWeb "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai"
	resourceWeb "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource"
	stellarWeb "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar"
	systemWeb "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system"
)

// NewHTTPServer 创建 BFF HTTP 服务。
func NewHTTPServer(
	cfg *conf.Bootstrap_Server,
	ai *aiWeb.Controllers,
	resource *resourceWeb.Controllers,
	stellar *stellarWeb.Controllers,
	system *systemWeb.Controllers,
	gen *genWeb.Controllers,
	edge *edgeInterceptor.Interceptor,
	operationLog *operLogInterceptor.OperationLogInterceptor,
	timeout *timeoutInterceptor.Interceptor,
	logger log.Logger,
) (*kratoshttp.Server, error) {
	policy, err := graphqltransport.NewExecutionPolicy(cfg.GetGraphql())
	if err != nil {
		return nil, err
	}
	policy.Observer = graphqltransport.NewTelemetry(otel.GetTracerProvider(), otel.GetMeterProvider())
	filters := []kratoshttp.FilterFunc{
		graphqltransport.BodyLimitFilter,
		edge.Filter,
		graphqltransport.PolicyFilter(policy),
		operationLog.Filter,
		timeout.Filter,
	}
	opts := []kratoshttp.ServerOption{
		kratoshttp.ResponseEncoder(graphqltransport.EncodeResponse),
		kratoshttp.Timeout(0),
		kratoshttp.Filter(filters...),
		kratoshttp.Middleware(
			tracing.Server(),
			recovery.Recovery(),
			requestlog.Server(logger),
		),
	}

	if cfg.Http.Network != "" {
		opts = append(opts, kratoshttp.Network(cfg.Http.Network))
	}
	if cfg.Http.Addr != "" {
		opts = append(opts, kratoshttp.Address(cfg.Http.Addr))
	}
	srv := kratoshttp.NewServer(opts...)

	ai.RegisterHTTP(srv)
	resource.RegisterHTTP(srv)
	stellar.RegisterHTTP(srv)
	system.RegisterHTTP(srv)
	gen.RegisterHTTP(srv)

	return srv, nil
}
