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

package gatewayimpl

import (
	"context"
	pkgConvertor "github.com/leyramu/lersosa/pkg/utils/convertor"

	"github.com/leyramu/lersosa/pkg/log"

	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/gateway"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/model"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
)

var _ gateway.OssConfigGateway = (*OssConfigGatewayImpl)(nil)

// OssConfigGatewayImpl OSS配置网关实现。
type OssConfigGatewayImpl struct {
	mapper *database.OssConfigMapper
	log    *log.Helper
}

// NewOssConfigGatewayImpl 创建OSS配置网关实现。
func NewOssConfigGatewayImpl(mapper *database.OssConfigMapper, logger log.Logger) gateway.OssConfigGateway {
	return &OssConfigGatewayImpl{mapper: mapper, log: log.NewHelper(logger)}
}

func (impl *OssConfigGatewayImpl) Get(ctx context.Context, id int64) (*model.OssConfigE, error) {
	data, err := impl.mapper.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return convertor.ToOssConfigE(data), nil
}

func (impl *OssConfigGatewayImpl) Save(ctx context.Context, entity *model.OssConfigE) error {
	return impl.mapper.Save(ctx, convertor.ToOssConfigDo(entity))
}

// Import 批量导入OSS配置。
func (impl *OssConfigGatewayImpl) Import(ctx context.Context, entities []*model.OssConfigE) error {
	return impl.mapper.Import(ctx, pkgConvertor.MapSlice(entities, convertor.ToOssConfigDo))
}

func (impl *OssConfigGatewayImpl) Modify(ctx context.Context, entity *model.OssConfigE) error {
	return impl.mapper.Modify(ctx, convertor.ToOssConfigDo(entity))
}

func (impl *OssConfigGatewayImpl) Remove(ctx context.Context, ids []*int64) error {
	return impl.mapper.Remove(ctx, ids)
}
