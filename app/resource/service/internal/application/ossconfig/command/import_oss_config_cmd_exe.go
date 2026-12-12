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
	"crypto/sha256"
	"encoding/hex"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/ability"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/model"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/convertor"
	"github.com/leyramu/lersosa/pkg/idempotency"
	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"
	"github.com/leyramu/lersosa/pkg/security"
	"github.com/leyramu/lersosa/pkg/tx"
	"github.com/leyramu/lersosa/pkg/utils/excelutil"
	"github.com/leyramu/lersosa/pkg/utils/snowflake"
	"io"
	"strconv"
	"strings"
)

// ImportOssConfigCmdExe OSS配置模板导入执行器。
type ImportOssConfigCmdExe struct {
	domainService *ability.OssConfigDomainService
	txManager     *tx.EntManager
	idempotency   *idempotency.Manager
	log           *log.Helper
}

// NewImportOssConfigCmdExe 创建OSS配置模板导入执行器。
func NewImportOssConfigCmdExe(domainService *ability.OssConfigDomainService, txManager *tx.EntManager, manager *idempotency.Manager, logger log.Logger) *ImportOssConfigCmdExe {
	return &ImportOssConfigCmdExe{domainService: domainService, txManager: txManager, idempotency: manager, log: log.NewHelper(logger)}
}

// ExecuteVoid 解码文件并在事务内执行独立OSS配置导入。
func (exe *ImportOssConfigCmdExe) ExecuteVoid(ctx context.Context, cmd *dto.ImportOssConfigCmd) (_result0 error) {
	ctx, operation := observability.StartOperation(ctx)
	defer operation.End(&_result0)
	scope, err := security.ResolveDataScope(ctx)
	if err != nil {
		return err
	}
	digest := sha256.New()
	entities, err := excelutil.ImportExcel(io.TeeReader(cmd.File, digest), func(values map[string]string) (*model.OssConfigE, error) {
		if values["id"] == "" {
			values["id"] = strconv.FormatInt(snowflake.GenerateInt64(), 10)
		}
		switch strings.ToLower(values["ishttps"]) {
		case "":
			values["ishttps"] = "false"
		case "启用", "enabled", "是", "yes":
			values["ishttps"] = "true"
		case "停用", "disabled", "否", "no":
			values["ishttps"] = "false"
		}
		switch strings.ToLower(values["isdefault"]) {
		case "":
			values["isdefault"] = "false"
		case "启用", "enabled", "是", "yes":
			values["isdefault"] = "true"
		case "停用", "disabled", "否", "no":
			values["isdefault"] = "false"
		}
		switch strings.ToLower(values["isenable"]) {
		case "":
			values["isenable"] = "true"
		case "启用", "enabled", "是", "yes":
			values["isenable"] = "true"
		case "停用", "disabled", "否", "no":
			values["isenable"] = "false"
		}

		return convertor.ToOssConfigEFromExcel(values)
	})
	if err != nil {
		return err
	}
	_, _, err = idempotency.ExecuteJSON(exe.idempotency, ctx, "import-ossconfig:"+strconv.FormatInt(scope.TenantID, 10)+":"+hex.EncodeToString(digest.Sum(nil)), idempotency.ExecutionOptions{}, func(execCtx context.Context) (struct{}, error) {
		return struct{}{}, exe.txManager.WithinTransaction(execCtx, func(txCtx context.Context) error { return exe.domainService.ImportOssConfigs(txCtx, entities) })
	})
	return err
}
