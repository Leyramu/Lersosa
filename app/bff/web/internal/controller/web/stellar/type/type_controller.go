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

package typecontroller

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	gqlexecutor "github.com/99designs/gqlgen/graphql/executor"
	"google.golang.org/genproto/googleapis/api/httpbody"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/stellar/type/v1"
	"github.com/leyramu/lersosa/api/bff/web/stellar/type/v1/graphql/graph"
	"github.com/leyramu/lersosa/api/bff/web/stellar/type/v1/graphql/model"
	stellartypev1 "github.com/leyramu/lersosa/api/stellar/service/type/v1"
	typeconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/stellar/type/convertor"
	typeexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/type"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/security"
	pkgTime "github.com/leyramu/lersosa/pkg/utils/time"
)

var _ graph.ResolverRoot = (*Controller)(nil)

type Controller struct {
	bffv1.UnimplementedTypeServer
	executor *typeexecutor.Executor

	schema *gqlexecutor.Executor
}

func NewController(executor *typeexecutor.Executor) *Controller {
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

func (c *Controller) StellarType(ctx context.Context, argId string) (*model.StellarType, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	id, err := graphqltransport.ParseID(argId, "invalid stellar type id")
	if err != nil {
		return nil, err
	}
	return c.executor.GetType(ctx, &stellartypev1.TypeGetRequest{TypeId: id})
}

func (c *Controller) StellarTypes(ctx context.Context, argPage, argPageSize int32, argTypeCode, argTypeName, argDescription, argColor *string, argSort *int32, argIsEnable *bool, argBeginTime, argEndTime *time.Time) (*model.StellarTypePage, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	return c.executor.PageType(ctx, &stellartypev1.TypePageRequest{Page: argPage, PageSize: argPageSize, TypeCode: argTypeCode, TypeName: argTypeName, Description: argDescription, Color: argColor, Sort: argSort, IsEnable: argIsEnable, BeginTime: pkgTime.ToTimestamp(argBeginTime), EndTime: pkgTime.ToTimestamp(argEndTime)})
}

func (c *Controller) SaveStellarType(ctx context.Context, argInput model.StellarTypeInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "saveStellarType", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		id, err := graphqltransport.ParseOptionalID(argInput.ID, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		createDept, err := graphqltransport.ParseIDPtr(argInput.CreateDept, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		createBy, err := graphqltransport.ParseIDPtr(argInput.CreateBy, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		updateBy, err := graphqltransport.ParseIDPtr(argInput.UpdateBy, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		record := typeconvertor.ToTypeSaveRequest(&argInput)
		record.TypeId = id
		record.CreateDept = createDept
		record.CreateBy = createBy
		record.UpdateBy = updateBy
		err = c.executor.SaveType(ctx, record)
		return err == nil, err
	})
}

// ImportStellarTypes 接收模板原文件。
func (c *Controller) ImportStellarTypes(ctx context.Context, file model.TypeImportFileInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "importStellarTypes", func() (bool, error) {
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
		request := &stellartypev1.TypeImportRequest{Payload: &stellartypev1.TypeImportRequest_Metadata_{Metadata: &stellartypev1.TypeImportRequest_Metadata{
			OriginalName: file.OriginalName,
			FileSize:     size,
		}}}
		err = c.executor.ImportType(ctx, request, content)
		return err == nil, err
	})
}

func (c *Controller) ModifyStellarType(ctx context.Context, argInput model.StellarTypeInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "modifyStellarType", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		if argInput.ID == nil {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "missing stellar type id")
		}
		id, err := graphqltransport.ParseID(*argInput.ID, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		createDept, err := graphqltransport.ParseIDPtr(argInput.CreateDept, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		createBy, err := graphqltransport.ParseIDPtr(argInput.CreateBy, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		updateBy, err := graphqltransport.ParseIDPtr(argInput.UpdateBy, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		record := typeconvertor.ToTypeModifyRequest(&argInput)
		record.TypeId = id
		record.CreateDept = createDept
		record.CreateBy = createBy
		record.UpdateBy = updateBy
		err = c.executor.ModifyType(ctx, record)
		return err == nil, err
	})
}

func (c *Controller) RemoveStellarTypes(ctx context.Context, argIds []string) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "removeStellarTypes", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		ids, err := graphqltransport.ParseIDs(argIds, "invalid stellar type id")
		if err != nil {
			return false, err
		}
		err = c.executor.RemoveType(ctx, &stellartypev1.TypeRemoveRequest{Ids: ids})
		return err == nil, err
	})
}

func (c *Controller) Mutation() graph.MutationResolver {
	return c
}

func (c *Controller) Query() graph.QueryResolver {
	return c
}
