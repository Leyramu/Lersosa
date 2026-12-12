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

package oss

import (
	"context"
	"strconv"

	gqlexecutor "github.com/99designs/gqlgen/graphql/executor"
	"google.golang.org/genproto/googleapis/api/httpbody"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/resource/oss/v1"
	"github.com/leyramu/lersosa/api/bff/web/resource/oss/v1/graphql/graph"
	"github.com/leyramu/lersosa/api/bff/web/resource/oss/v1/graphql/model"
	resourceossv1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	ossconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/resource/oss/convertor"
	ossexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/resource/oss"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/security"
)

var _ graph.ResolverRoot = (*Controller)(nil)

type Controller struct {
	bffv1.UnimplementedOssServer
	executor *ossexecutor.Executor
	schema   *gqlexecutor.Executor
}

func NewController(executor *ossexecutor.Executor) *Controller {
	c := &Controller{executor: executor}
	c.schema = graphqltransport.NewGQLGenExecutor(graph.NewExecutableSchema(graph.Config{Resolvers: c}), 1000)
	return c
}

func (c *Controller) ExecuteGraphQL(ctx context.Context, request *httpbody.HttpBody) (*httpbody.HttpBody, error) {
	return graphqltransport.ExecuteGQLGen(ctx, c.schema, request)
}

func (c *Controller) Oss(ctx context.Context, argId string) (*model.Oss, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	id, err := graphqltransport.ParseID(argId, "invalid OSS id")
	if err != nil {
		return nil, err
	}
	return c.executor.GetOss(ctx, &resourceossv1.OssGetRequest{OssId: id})
}

func (c *Controller) Osses(ctx context.Context, argPage, argPageSize int32, argObjectKey, argFileName, argOriginalName, argFileSuffix, argUrl, argContentType *string, argIsEnable *bool, argService *string) (*model.OssPage, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	return c.executor.PageOss(ctx, &resourceossv1.OssPageRequest{PageNum: argPage, PageSize: argPageSize, ObjectKey: argObjectKey, FileName: argFileName, OriginalName: argOriginalName, FileSuffix: argFileSuffix, Url: argUrl, ContentType: argContentType, IsEnable: argIsEnable, Service: argService})
}

func (c *Controller) ModifyOss(ctx context.Context, argInput model.OssModifyInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "modifyOss", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		id, err := graphqltransport.ParseID(argInput.ID, "invalid OSS id")
		if err != nil {
			return false, err
		}
		fileSize, err := strconv.ParseInt(argInput.FileSize, 10, 64)
		if err != nil || fileSize < 0 {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "invalid file size")
		}
		record := ossconvertor.ToOssModifyRequest(&argInput)
		record.OssId = id
		record.FileSize = fileSize
		err = c.executor.ModifyOss(ctx, record)
		return err == nil, err
	})
}

func (c *Controller) RemoveOsses(ctx context.Context, argIds []string) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "removeOsses", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		rows := make([]*resourceossv1.OssRemoveRequest_Oss, len(argIds))
		for i, value := range argIds {
			id, err := graphqltransport.ParseID(value, "invalid OSS id")
			if err != nil {
				return false, err
			}
			rows[i] = &resourceossv1.OssRemoveRequest_Oss{OssId: id}
		}
		err := c.executor.RemoveOss(ctx, &resourceossv1.OssRemoveRequest{Osses: rows})
		return err == nil, err
	})
}

func (c *Controller) Mutation() graph.MutationResolver {
	return c
}

func (c *Controller) Query() graph.QueryResolver {
	return c
}
