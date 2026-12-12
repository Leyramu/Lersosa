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
	"encoding/json"
	"strconv"

	gqlexecutor "github.com/99designs/gqlgen/graphql/executor"
	"google.golang.org/genproto/googleapis/api/httpbody"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/resource/ossconfig/v1"
	"github.com/leyramu/lersosa/api/bff/web/resource/ossconfig/v1/graphql/graph"
	"github.com/leyramu/lersosa/api/bff/web/resource/ossconfig/v1/graphql/model"
	resourceossconfigv1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"
	ossconfigconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/resource/ossconfig/convertor"
	ossconfigexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/resource/ossconfig"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/security"
)

var _ graph.ResolverRoot = (*Controller)(nil)

type Controller struct {
	bffv1.UnimplementedOssConfigServer
	executor *ossconfigexecutor.Executor
	schema   *gqlexecutor.Executor
}

func NewController(executor *ossconfigexecutor.Executor) *Controller {
	c := &Controller{executor: executor}
	c.schema = graphqltransport.NewGQLGenExecutor(graph.NewExecutableSchema(graph.Config{Resolvers: c}), 1000)
	return c
}

func (c *Controller) ExecuteGraphQL(ctx context.Context, request *httpbody.HttpBody) (*httpbody.HttpBody, error) {
	if graphqltransport.IsMultipart(request) {
		var fields map[string]any
		decoded, err := graphqltransport.DecodeBody(ctx, request, &fields)
		if err != nil {
			return nil, err
		}
		ctx = decoded
		data, err := json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		request = &httpbody.HttpBody{ContentType: "application/json", Data: data}
	}
	return graphqltransport.ExecuteGQLGen(ctx, c.schema, request)
}

func (c *Controller) OssConfig(ctx context.Context, argId string) (*model.OssConfig, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	id, err := graphqltransport.ParseID(argId, "invalid OSS config id")
	if err != nil {
		return nil, err
	}
	return c.executor.GetOssConfig(ctx, &resourceossconfigv1.OssConfigGetRequest{OssConfigId: id})
}

func (c *Controller) OssConfigs(ctx context.Context, argPage, argPageSize int32, argConfigKey, argBucketName *string, argIsEnable *bool, argService *string, argIsDefault *bool) (*model.OssConfigPage, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	configKey, bucketName, service := "", "", ""
	if argConfigKey != nil {
		configKey = *argConfigKey
	}
	if argBucketName != nil {
		bucketName = *argBucketName
	}
	if argService != nil {
		service = *argService
	}
	return c.executor.PageOssConfig(ctx, &resourceossconfigv1.OssConfigPageRequest{PageNum: int64(argPage), PageSize: int64(argPageSize), ConfigKey: configKey, BucketName: bucketName, IsEnable: argIsEnable, Service: service, IsDefault: argIsDefault})
}

func (c *Controller) DefaultOssConfig(ctx context.Context) (*model.OssConfig, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	return c.executor.GetDefaultOssConfig(ctx, &resourceossconfigv1.OssConfigGetDefaultRequest{})
}

func (c *Controller) SaveOssConfig(ctx context.Context, argInput model.OssConfigInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "saveOssConfig", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		id, err := graphqltransport.ParseOptionalID(argInput.ID, "invalid OSS config id")
		if err != nil {
			return false, err
		}
		record := ossconfigconvertor.ToOssConfigSaveRequest(&argInput)
		record.OssConfigId = id
		err = c.executor.SaveOssConfig(ctx, record)
		return err == nil, err
	})
}

// ImportOssConfigs 接收模板原文件。
func (c *Controller) ImportOssConfigs(ctx context.Context, file model.OssConfigImportFileInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "importOssConfigs", func() (bool, error) {
		if err := graphqltransport.Authorize(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		size, err := strconv.ParseInt(file.FileSize, 10, 64)
		if err != nil || size <= 0 || size > 5*1024*1024 || file.OriginalName == "" {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "invalid Excel file metadata")
		}
		content, err := graphqltransport.OpenFile(ctx)
		if err != nil {
			return false, graphqltransport.NewError("BAD_USER_INPUT", err.Error())
		}
		defer func() { _ = content.Close() }()
		request := &resourceossconfigv1.OssConfigImportRequest{Payload: &resourceossconfigv1.OssConfigImportRequest_Metadata_{Metadata: &resourceossconfigv1.OssConfigImportRequest_Metadata{
			OriginalName: file.OriginalName,
			FileSize:     size,
		}}}
		err = c.executor.ImportOssConfig(ctx, request, content)
		return err == nil, err
	})
}

func (c *Controller) ModifyOssConfig(ctx context.Context, argInput model.OssConfigInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "modifyOssConfig", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		if argInput.ID == nil {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "missing OSS config id")
		}
		id, err := graphqltransport.ParseID(*argInput.ID, "invalid OSS config id")
		if err != nil {
			return false, err
		}
		record := ossconfigconvertor.ToOssConfigModifyRequest(&argInput)
		record.OssConfigId = id
		err = c.executor.ModifyOssConfig(ctx, record)
		return err == nil, err
	})
}

func (c *Controller) RemoveOssConfigs(ctx context.Context, argIds []string) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "removeOssConfigs", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		rows := make([]*resourceossconfigv1.OssConfigRemoveRequest_OssConfig, len(argIds))
		for i, value := range argIds {
			id, err := graphqltransport.ParseID(value, "invalid OSS config id")
			if err != nil {
				return false, err
			}
			rows[i] = &resourceossconfigv1.OssConfigRemoveRequest_OssConfig{OssConfigId: id}
		}
		err := c.executor.RemoveOssConfig(ctx, &resourceossconfigv1.OssConfigRemoveRequest{OssConfigs: rows})
		return err == nil, err
	})
}

func (c *Controller) Mutation() graph.MutationResolver {
	return c
}

func (c *Controller) Query() graph.QueryResolver {
	return c
}
