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
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/model"
	ossdb "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database"
	configdb "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
	ossentity "github.com/leyramu/lersosa/pkg/oss/entity"
)

type PrepareSaveOssQryExe struct {
	files   *ossdb.OssMapper
	configs *configdb.OssConfigMapper
}

func NewPrepareSaveOssQryExe(files *ossdb.OssMapper, configs *configdb.OssConfigMapper) *PrepareSaveOssQryExe {
	return &PrepareSaveOssQryExe{files: files, configs: configs}
}
func (exe *PrepareSaveOssQryExe) Execute(ctx context.Context, cmd *dto.PrepareSaveOssQry) (_result0 bool, _result1 model.OssStorageConfigV, _result2 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result2)

	if cmd.OssID != 0 {
		row, err := exe.files.Get(ctx, cmd.OssID)
		if err != nil || row != nil {
			return row != nil, model.OssStorageConfigV{}, err
		}
	}
	if cmd.Content == nil {
		return false, model.OssStorageConfigV{}, nil
	}
	if cmd.Service != "" {
		if _, err := ossentity.ParseType(cmd.Service); err != nil {
			return false, model.OssStorageConfigV{}, err
		}
	}
	config, err := exe.configs.ReadStorageConfig(ctx, cmd.Service)
	return false, config, err
}
