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

package query

import (
	"context"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto/co"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
)

// GetDefaultOssConfigQryExe 默认OSS配置查询执行器。
type GetDefaultOssConfigQryExe struct {
	mapper *database.OssConfigMapper
	log    *log.Helper
}

// NewGetDefaultOssConfigQryExe 创建默认OSS配置查询执行器。
func NewGetDefaultOssConfigQryExe(mapper *database.OssConfigMapper, logger log.Logger) *GetDefaultOssConfigQryExe {
	return &GetDefaultOssConfigQryExe{mapper: mapper, log: log.NewHelper(logger)}
}

// Execute 执行默认OSS配置查询。
func (exe *GetDefaultOssConfigQryExe) Execute(ctx context.Context, qry *dto.GetDefaultOssConfigQry) (_result0 *co.OssConfigGetCo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	row, err := exe.mapper.GetDefault(ctx)
	if err != nil {
		return nil, err
	}
	return convertor.ToOssConfigGetCoFromDO(row), nil
}
