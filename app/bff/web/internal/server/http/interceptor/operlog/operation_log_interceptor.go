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

package operlog

import (
	"context"
	"net/http"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	operlogv1 "github.com/leyramu/lersosa/api/system/service/operlog/v1"
	systemClient "github.com/leyramu/lersosa/app/bff/web/internal/client/system"
	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/security"
	pkgSnowflake "github.com/leyramu/lersosa/pkg/utils/snowflake"
)

// OperationLogInterceptor 将公共日志采集接入操作日志服务。
type OperationLogInterceptor struct {
	collector *log.AuditLogger
}

func NewOperationLogInterceptor(client *systemClient.OperLogClient, logger log.Logger) (*OperationLogInterceptor, func()) {
	collector := log.NewAuditLogger(log.AuditWriterFunc(func(ctx context.Context, record *log.AuditRecord) error {
		return client.Save(ctx, &operlogv1.OperLogSaveRequest{
			OperId: pkgSnowflake.GenerateInt64(), Title: record.Title, BusinessType: record.BusinessType,
			Method: record.Method, RequestMethod: record.RequestMethod, OperatorType: record.OperatorType,
			OperName: record.OperName, OperUrl: record.OperURL, OperIp: record.OperIP,
			Status: record.Status, ErrorMsg: record.ErrorMsg, CostTime: record.CostTime,
			OperTime: timestamppb.New(time.Now().UTC()),
		})
	}), func(ctx context.Context) (int64, int64, string, bool) {
		principal, authenticated := security.PrincipalFromContext(ctx)
		if !authenticated {
			return 0, 0, "", false
		}
		return principal.UserID, principal.TenantID, principal.Username, true
	}, logger)
	return &OperationLogInterceptor{collector: collector}, collector.Close
}

func (interceptor *OperationLogInterceptor) Filter(next http.Handler) http.Handler {
	return log.AuditHTTPFilter(interceptor.collector)(next)
}
