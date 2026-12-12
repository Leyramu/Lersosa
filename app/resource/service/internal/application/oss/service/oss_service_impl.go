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

package service

import (
	"context"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/api"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/dto/co"
	"github.com/leyramu/lersosa/app/resource/service/internal/application/oss/command"
	"github.com/leyramu/lersosa/app/resource/service/internal/application/oss/command/query"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/ability"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database"
	configDB "github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
	pkgIdempotency "github.com/leyramu/lersosa/pkg/idempotency"
	pkgTx "github.com/leyramu/lersosa/pkg/tx"
)

var _ api.OssServiceI = (*OssServiceImpl)(nil)

// OssServiceImpl OSS应用服务。
type OssServiceImpl struct {
	prepareSaveQryExe   *query.PrepareSaveOssQryExe
	prepareRemoveQryExe *query.PrepareRemoveOssQryExe
	pageOssQryExe       *query.PageOssQryExe
	getOssQryExe        *query.GetOssQryExe
	saveOssCmdExe       *command.SaveOssCmdExe
	modifyOssCmdExe     *command.ModifyOssCmdExe
	removeOssCmdExe     *command.RemoveOssCmdExe
	log                 *log.Helper
}

// NewOssServiceImpl 构造OSS应用服务。
func NewOssServiceImpl(mapper *database.OssMapper, domainService *ability.OssDomainService, txManager *pkgTx.EntManager, idempotencyManager *pkgIdempotency.Manager, configMapper *configDB.OssConfigMapper, logger log.Logger) api.OssServiceI {
	return &OssServiceImpl{
		prepareSaveQryExe:   query.NewPrepareSaveOssQryExe(mapper, configMapper),
		prepareRemoveQryExe: query.NewPrepareRemoveOssQryExe(mapper, configMapper, logger),
		pageOssQryExe:       query.NewPageOssQryExe(mapper, logger),
		getOssQryExe:        query.NewGetOssQryExe(mapper, logger),
		saveOssCmdExe:       command.NewSaveOssCmdExe(domainService, txManager, idempotencyManager, logger),
		modifyOssCmdExe:     command.NewModifyOssCmdExe(mapper, domainService, txManager, logger),
		removeOssCmdExe:     command.NewRemoveOssCmdExe(domainService, txManager, logger),
		log:                 log.NewHelper(logger),
	}
}

func (service *OssServiceImpl) PageOss(ctx context.Context, qry *dto.PageOssQry) (_result0 []*co.OssPageCo, _result1 int32, _result2 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result2)

	return service.pageOssQryExe.Execute(ctx, qry)
}

func (service *OssServiceImpl) GetOss(ctx context.Context, qry *dto.GetOssQry) (_result0 *co.OssGetCo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return service.getOssQryExe.Execute(ctx, qry)
}

func (service *OssServiceImpl) SaveOss(ctx context.Context, cmd *dto.SaveOssCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	exists, config, err := service.prepareSaveQryExe.Execute(ctx, dto.NewPrepareSaveOssQry(cmd.OssID, cmd.Service, cmd.Content))
	if err != nil {
		return err
	}
	return service.saveOssCmdExe.ExecuteVoid(ctx, cmd, config, exists)
}
func (service *OssServiceImpl) ModifyOss(ctx context.Context, cmd *dto.ModifyOssCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	return service.modifyOssCmdExe.ExecuteVoid(ctx, cmd)
}

func (service *OssServiceImpl) RemoveOss(ctx context.Context, cmd *dto.RemoveOssCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	keys, configs, err := service.prepareRemoveQryExe.Execute(ctx, dto.NewPrepareRemoveOssQry(cmd.OssIDs))
	if err != nil {
		return err
	}
	return service.removeOssCmdExe.ExecuteVoid(ctx, cmd, keys, configs)
}
