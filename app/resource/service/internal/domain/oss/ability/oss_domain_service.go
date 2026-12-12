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

package ability

import (
	"context"

	"github.com/leyramu/lersosa/pkg/log"

	"github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/gateway"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/model"
)

// OssDomainService OSS领域服务。
type OssDomainService struct {
	ossGateway gateway.OssGateway
	log        *log.Helper
}

// NewOssDomainService 创建OSS领域服务。
func NewOssDomainService(ossGateway gateway.OssGateway, logger log.Logger) *OssDomainService {
	return &OssDomainService{ossGateway: ossGateway, log: log.NewHelper(logger)}
}

// SaveOss 保存OSS对象。
func (service *OssDomainService) SaveOss(ctx context.Context, aggregate *model.OssA) error {
	if aggregate == nil || aggregate.OssEntity == nil {
		return nil
	}
	if err := aggregate.Validate(); err != nil {
		return err
	}
	return service.ossGateway.Save(ctx, aggregate)
}

// ModifyOss 修改OSS对象。
func (service *OssDomainService) ModifyOss(ctx context.Context, entity *model.OssE) error {
	if entity == nil {
		return nil
	}
	if err := entity.Validate(); err != nil {
		return err
	}
	return service.ossGateway.Modify(ctx, entity.Clone())
}

// RemoveOss 删除OSS对象。
func (service *OssDomainService) RemoveOss(ctx context.Context, ids []*int64, keys map[string][]string, configs map[string]model.OssStorageConfigV) error {
	return service.ossGateway.Remove(ctx, ids, keys, configs)
}
