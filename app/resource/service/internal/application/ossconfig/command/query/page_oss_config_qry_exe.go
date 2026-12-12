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
	"sort"
	"strings"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto/co"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database/dataobject"
	pkgConvertor "github.com/leyramu/lersosa/pkg/utils/convertor"
)

// PageOssConfigQryExe OSS配置分页查询执行器。
type PageOssConfigQryExe struct {
	mapper *database.OssConfigMapper
	log    *log.Helper
}

// NewPageOssConfigQryExe 创建OSS配置分页查询执行器。
func NewPageOssConfigQryExe(mapper *database.OssConfigMapper, logger log.Logger) *PageOssConfigQryExe {
	return &PageOssConfigQryExe{mapper: mapper, log: log.NewHelper(logger)}
}

// Execute 执行OSS配置分页查询。
func (exe *PageOssConfigQryExe) Execute(ctx context.Context, qry *dto.PageOssConfigQry) (_result0 []*co.OssConfigPageCo, _result1 int32, _result2 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result2)

	rows, err := exe.mapper.List(ctx, OssConfigDoFromPageQry(qry), qry.IDs...)
	if err != nil {
		return nil, 0, err
	}
	total := int32(len(rows))
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i] == nil {
			return false
		}
		if rows[j] == nil {
			return true
		}
		return rows[i].ID > rows[j].ID
	})
	rows = paginateOssConfigRows(rows, qry.PageNum, qry.PageSize)
	return pkgConvertor.MapSliceWithFilter(rows, convertor.ToOssConfigPageCoFromDO), total, nil
}

// OssConfigDoFromPageQry 转换OSS配置分页查询条件。
func OssConfigDoFromPageQry(source *dto.PageOssConfigQry) *dataobject.OssConfigDo {
	condition := &dataobject.OssConfigDo{
		ConfigKey:      strings.TrimSpace(source.ConfigKey),
		BucketName:     strings.TrimSpace(source.BucketName),
		IsEnableFilter: source.IsEnable,
		Service:        strings.TrimSpace(source.Service),
	}
	if source.IsDefault != nil {
		condition.IsDefault = *source.IsDefault
	}
	return condition
}

func paginateOssConfigRows(rows []*dataobject.OssConfigDo, pageNum, pageSize int64) []*dataobject.OssConfigDo {
	if pageSize <= 0 {
		return rows
	}
	if pageNum < 1 {
		pageNum = 1
	}
	offset := int((pageNum - 1) * pageSize)
	if offset >= len(rows) {
		return nil
	}
	end := min(offset+int(pageSize), len(rows))
	return rows[offset:end]
}
