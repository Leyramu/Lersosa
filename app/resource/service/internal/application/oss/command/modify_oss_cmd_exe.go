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
	"errors"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/ability"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database"
	pkgTx "github.com/leyramu/lersosa/pkg/tx"
)

// ModifyOssCmdExe OSS修改命令执行器。
type ModifyOssCmdExe struct {
	mapper        *database.OssMapper
	domainService *ability.OssDomainService
	txManager     *pkgTx.EntManager
	log           *log.Helper
}

// NewModifyOssCmdExe 创建OSS修改命令执行器。
func NewModifyOssCmdExe(mapper *database.OssMapper, domainService *ability.OssDomainService, txManager *pkgTx.EntManager, logger log.Logger) *ModifyOssCmdExe {
	return &ModifyOssCmdExe{mapper: mapper, domainService: domainService, txManager: txManager, log: log.NewHelper(logger)}
}

// ExecuteVoid 执行OSS修改命令。
func (exe *ModifyOssCmdExe) ExecuteVoid(ctx context.Context, cmd *dto.ModifyOssCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	entity := convertor.ToOssAFromModifyOssCmd(cmd).OssEntity
	return exe.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if cmd.IsEnable == nil {
			current, err := exe.mapper.Get(txCtx, entity.ID)
			if err != nil {
				return err
			}
			if current == nil {
				return errors.New("OSS不存在")
			}
			entity.IsEnable = current.IsEnable
		}
		return exe.domainService.ModifyOss(txCtx, entity)
	})
}
