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

package ossconfig

import (
	"context"
	"io"

	"github.com/leyramu/lersosa/api/bff/web/resource/ossconfig/v1/graphql/model"
	resourceossconfigv1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"
	ossconfigconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/resource/ossconfig/convertor"
	resourceclient "github.com/leyramu/lersosa/app/bff/web/internal/client/resource"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/observability"
)

type Executor struct {
	client *resourceclient.OssConfigClient
}

func NewExecutor(client *resourceclient.OssConfigClient) *Executor {
	return &Executor{client: client}
}

func (e *Executor) GetOssConfig(ctx context.Context, request *resourceossconfigv1.OssConfigGetRequest) (_result0 *model.OssConfig, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if request.GetOssConfigId() <= 0 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid OSS config id")
	}

	reply, err := e.client.GetOssConfig(ctx, request)
	if err != nil {
		return nil, err
	}
	return ossconfigconvertor.ToOssConfigFromGet(reply), nil
}

func (e *Executor) PageOssConfig(ctx context.Context, request *resourceossconfigv1.OssConfigPageRequest) (_result0 *model.OssConfigPage, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if request.GetPageNum() < 1 || request.GetPageSize() < 1 || request.GetPageSize() > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}

	reply, err := e.client.PageOssConfig(ctx, request)
	if err != nil {
		return nil, err
	}
	return ossconfigconvertor.ToOssConfigPage(reply), nil
}

func (e *Executor) SaveOssConfig(ctx context.Context, request *resourceossconfigv1.OssConfigSaveRequest) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	if request.GetOssConfigId() < 0 || request.GetConfigKey() == "" || request.GetBucketName() == "" || request.GetEndpoint() == "" {
		return graphqltransport.NewError("BAD_USER_INPUT", "invalid OSS config")
	}
	_, err := e.client.SaveOssConfig(ctx, request)
	return err
}

// ImportOssConfig 传递模板原文件。
func (e *Executor) ImportOssConfig(ctx context.Context, request *resourceossconfigv1.OssConfigImportRequest, file io.Reader) (_result0 error) {
	ctx, operation := observability.StartOperation(ctx)
	defer operation.End(&_result0)
	_, err := e.client.ImportOssConfig(ctx, request, file)
	return err
}

func (e *Executor) ModifyOssConfig(ctx context.Context, request *resourceossconfigv1.OssConfigModifyRequest) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	if _, err := e.GetOssConfig(ctx, &resourceossconfigv1.OssConfigGetRequest{OssConfigId: request.GetOssConfigId()}); err != nil {
		return err
	}

	if request.GetOssConfigId() <= 0 || request.GetConfigKey() == "" || request.GetBucketName() == "" || request.GetEndpoint() == "" {
		return graphqltransport.NewError("BAD_USER_INPUT", "invalid OSS config")
	}
	_, err := e.client.ModifyOssConfig(ctx, request)
	return err
}

func (e *Executor) RemoveOssConfig(ctx context.Context, request *resourceossconfigv1.OssConfigRemoveRequest) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	for _, row := range request.GetOssConfigs() {
		if row == nil {
			return graphqltransport.NewError("BAD_USER_INPUT", "invalid OSS config id")
		}
		if _, err := e.GetOssConfig(ctx, &resourceossconfigv1.OssConfigGetRequest{OssConfigId: row.GetOssConfigId()}); err != nil {
			return err
		}
	}

	if len(request.GetOssConfigs()) == 0 {
		return graphqltransport.NewError("BAD_USER_INPUT", "missing OSS config ids")
	}
	_, err := e.client.RemoveOssConfig(ctx, request)
	return err
}

func (e *Executor) GetDefaultOssConfig(ctx context.Context, request *resourceossconfigv1.OssConfigGetDefaultRequest) (_result0 *model.OssConfig, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	reply, err := e.client.GetDefaultOssConfig(ctx, request)
	if err != nil {
		return nil, err
	}
	return ossconfigconvertor.ToOssConfigFromDefault(reply), nil
}
