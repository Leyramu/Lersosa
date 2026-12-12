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

package command

import (
	"context"
	"strconv"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/ability"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
	pkgException "github.com/leyramu/lersosa/pkg/exception/app"
	pkgIdempotency "github.com/leyramu/lersosa/pkg/idempotency"
	pkgTx "github.com/leyramu/lersosa/pkg/tx"
)

// SaveOssConfigCmdExe OSS配置保存命令执行器。
type SaveOssConfigCmdExe struct {
	mapper        *database.OssConfigMapper
	domainService *ability.OssConfigDomainService
	txManager     *pkgTx.EntManager
	idempotency   *pkgIdempotency.Manager
	log           *log.Helper
}

// NewSaveOssConfigCmdExe 创建OSS配置保存命令执行器。
func NewSaveOssConfigCmdExe(mapper *database.OssConfigMapper, domainService *ability.OssConfigDomainService, txManager *pkgTx.EntManager, idempotencyManager *pkgIdempotency.Manager, logger log.Logger) *SaveOssConfigCmdExe {
	return &SaveOssConfigCmdExe{mapper: mapper, domainService: domainService, txManager: txManager, idempotency: idempotencyManager, log: log.NewHelper(logger)}
}

// ExecuteVoid 执行OSS配置保存命令。
func (exe *SaveOssConfigCmdExe) ExecuteVoid(ctx context.Context, cmd *dto.SaveOssConfigCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	entity := convertor.ToOssConfigEFromSaveOssConfigCmd(cmd)
	isDuplicate, isReplay, err := pkgIdempotency.ExecuteJSON(exe.idempotency, ctx, "save-oss-config:"+strconv.FormatInt(entity.ID, 10), pkgIdempotency.ExecutionOptions{}, func(execCtx context.Context) (bool, error) {
		existed, err := exe.mapper.Get(execCtx, entity.ID)
		if err != nil {
			return false, err
		}
		if existed != nil {
			return false, nil
		}
		if err := exe.txManager.WithinTransaction(execCtx, func(txCtx context.Context) error {
			return exe.domainService.SaveOssConfig(txCtx, entity)
		}); err != nil {
			return false, err
		}
		return true, nil
	})
	if err != nil {
		return err
	}

	if isReplay {
		return pkgException.Conflict("请求已存在")
	}

	if !isDuplicate {
		return pkgException.Conflict("OSS配置已存在")
	}

	return nil
}
