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

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/api"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto/co"
	"github.com/leyramu/lersosa/app/resource/service/internal/application/ossconfig/command"
	"github.com/leyramu/lersosa/app/resource/service/internal/application/ossconfig/command/query"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/ability"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
	pkgIdempotency "github.com/leyramu/lersosa/pkg/idempotency"
	pkgTx "github.com/leyramu/lersosa/pkg/tx"
)

var _ api.OssConfigServiceI = (*OssConfigServiceImpl)(nil)

// OssConfigServiceImpl OSS配置应用服务。
type OssConfigServiceImpl struct {
	pageOssConfigQryExe       *query.PageOssConfigQryExe
	getOssConfigQryExe        *query.GetOssConfigQryExe
	getDefaultOssConfigQryExe *query.GetDefaultOssConfigQryExe
	saveOssConfigCmdExe       *command.SaveOssConfigCmdExe
	importOssConfigCmdExe     *command.ImportOssConfigCmdExe
	modifyOssConfigCmdExe     *command.ModifyOssConfigCmdExe
	removeOssConfigCmdExe     *command.RemoveOssConfigCmdExe
	log                       *log.Helper
}

// NewOssConfigServiceImpl 构造OSS配置应用服务。
func NewOssConfigServiceImpl(mapper *database.OssConfigMapper, domainService *ability.OssConfigDomainService, txManager *pkgTx.EntManager, idempotencyManager *pkgIdempotency.Manager, logger log.Logger) api.OssConfigServiceI {
	return &OssConfigServiceImpl{
		pageOssConfigQryExe:       query.NewPageOssConfigQryExe(mapper, logger),
		getOssConfigQryExe:        query.NewGetOssConfigQryExe(mapper, logger),
		getDefaultOssConfigQryExe: query.NewGetDefaultOssConfigQryExe(mapper, logger),
		saveOssConfigCmdExe:       command.NewSaveOssConfigCmdExe(mapper, domainService, txManager, idempotencyManager, logger),
		importOssConfigCmdExe:     command.NewImportOssConfigCmdExe(domainService, txManager, idempotencyManager, logger),
		modifyOssConfigCmdExe:     command.NewModifyOssConfigCmdExe(mapper, domainService, txManager, logger),
		removeOssConfigCmdExe:     command.NewRemoveOssConfigCmdExe(domainService, txManager, logger),
		log:                       log.NewHelper(logger),
	}
}

func (service *OssConfigServiceImpl) PageOssConfig(ctx context.Context, qry *dto.PageOssConfigQry) (_result0 []*co.OssConfigPageCo, _result1 int32, _result2 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result2)

	return service.pageOssConfigQryExe.Execute(ctx, qry)
}

func (service *OssConfigServiceImpl) GetOssConfig(ctx context.Context, qry *dto.GetOssConfigQry) (_result0 *co.OssConfigGetCo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return service.getOssConfigQryExe.Execute(ctx, qry)
}

func (service *OssConfigServiceImpl) GetDefaultOssConfig(ctx context.Context, qry *dto.GetDefaultOssConfigQry) (_result0 *co.OssConfigGetCo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return service.getDefaultOssConfigQryExe.Execute(ctx, qry)
}

func (service *OssConfigServiceImpl) SaveOssConfig(ctx context.Context, cmd *dto.SaveOssConfigCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	return service.saveOssConfigCmdExe.ExecuteVoid(ctx, cmd)
}

// ImportOssConfig 导入OSS配置模板文件。
func (service *OssConfigServiceImpl) ImportOssConfig(ctx context.Context, cmd *dto.ImportOssConfigCmd) (_result0 error) {
	ctx, operation := observability.StartOperation(ctx)
	defer operation.End(&_result0)
	return service.importOssConfigCmdExe.ExecuteVoid(ctx, cmd)
}

func (service *OssConfigServiceImpl) ModifyOssConfig(ctx context.Context, cmd *dto.ModifyOssConfigCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	return service.modifyOssConfigCmdExe.ExecuteVoid(ctx, cmd)
}

func (service *OssConfigServiceImpl) RemoveOssConfig(ctx context.Context, cmd *dto.RemoveOssConfigCmd) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	return service.removeOssConfigCmdExe.ExecuteVoid(ctx, cmd)
}
