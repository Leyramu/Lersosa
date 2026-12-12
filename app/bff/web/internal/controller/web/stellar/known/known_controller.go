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

package known

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	gqlexecutor "github.com/99designs/gqlgen/graphql/executor"
	"google.golang.org/genproto/googleapis/api/httpbody"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/stellar/known/v1"
	"github.com/leyramu/lersosa/api/bff/web/stellar/known/v1/graphql/graph"
	"github.com/leyramu/lersosa/api/bff/web/stellar/known/v1/graphql/model"
	stellarknownv1 "github.com/leyramu/lersosa/api/stellar/service/known/v1"
	knownconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/stellar/known/convertor"
	knownexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/known"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/security"
	pkgTime "github.com/leyramu/lersosa/pkg/utils/time"
)

var _ graph.ResolverRoot = (*Controller)(nil)

type Controller struct {
	bffv1.UnimplementedKnownServer
	executor *knownexecutor.Executor

	schema *gqlexecutor.Executor
}

func NewController(executor *knownexecutor.Executor) *Controller {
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

func (c *Controller) StellarKnown(ctx context.Context, argId string) (*model.StellarKnown, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	id, err := graphqltransport.ParseID(argId, "invalid known id")
	if err != nil {
		return nil, err
	}
	return c.executor.GetKnown(ctx, &stellarknownv1.KnownGetRequest{KnownId: id})
}

func (c *Controller) StellarKnowns(ctx context.Context, argPage, argPageSize int32, argSourceCatalog, argSourceObjectID, argName, argTypeID *string, argPeriod, argDispersionMeasure, argRaDeg, argDecDeg, argGalacticLongitude, argGalacticLatitude *float64, argMetadata *string, argIsEnable *bool, argBeginTime, argEndTime *time.Time) (*model.StellarKnownPage, error) {
	if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
		return nil, err
	}
	TypeIDValue, err := graphqltransport.ParseIDPtr(argTypeID, "invalid known id")
	if err != nil {
		return nil, err
	}
	return c.executor.PageKnown(ctx, &stellarknownv1.KnownPageRequest{Page: argPage, PageSize: argPageSize, SourceCatalog: argSourceCatalog, SourceObjectId: argSourceObjectID, Name: argName, TypeId: TypeIDValue, Period: argPeriod, DispersionMeasure: argDispersionMeasure, RaDeg: argRaDeg, DecDeg: argDecDeg, GalacticLongitude: argGalacticLongitude, GalacticLatitude: argGalacticLatitude, Metadata: argMetadata, IsEnable: argIsEnable, BeginTime: pkgTime.ToTimestamp(argBeginTime), EndTime: pkgTime.ToTimestamp(argEndTime)})
}

func (c *Controller) SaveStellarKnown(ctx context.Context, argInput model.StellarKnownInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "saveStellarKnown", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		id, err := graphqltransport.ParseOptionalID(argInput.ID, "invalid known id")
		if err != nil {
			return false, err
		}
		TypeIDValue, err := graphqltransport.ParseIDPtr(argInput.TypeID, "invalid known id")
		if err != nil {
			return false, err
		}
		CreateDeptValue, err := graphqltransport.ParseIDPtr(argInput.CreateDept, "invalid known id")
		if err != nil {
			return false, err
		}
		CreateByValue, err := graphqltransport.ParseIDPtr(argInput.CreateBy, "invalid known id")
		if err != nil {
			return false, err
		}
		UpdateByValue, err := graphqltransport.ParseIDPtr(argInput.UpdateBy, "invalid known id")
		if err != nil {
			return false, err
		}
		record := knownconvertor.ToKnownSaveRequest(&argInput)
		record.KnownId = id
		record.TypeId = TypeIDValue
		record.CreateDept = CreateDeptValue
		record.CreateBy = CreateByValue
		record.UpdateBy = UpdateByValue
		err = c.executor.SaveKnown(ctx, record)
		return err == nil, err
	})
}

// ImportKnownObjects 接收模板原文件。
func (c *Controller) ImportKnownObjects(ctx context.Context, file model.KnownImportFileInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "importKnownObjects", func() (bool, error) {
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
		request := &stellarknownv1.KnownImportRequest{Payload: &stellarknownv1.KnownImportRequest_Metadata_{Metadata: &stellarknownv1.KnownImportRequest_Metadata{
			OriginalName: file.OriginalName,
			FileSize:     size,
		}}}
		err = c.executor.ImportKnown(ctx, request, content)
		return err == nil, err
	})
}

func (c *Controller) ModifyStellarKnown(ctx context.Context, argInput model.StellarKnownInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "modifyStellarKnown", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		var err error
		if argInput.ID == nil {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "missing known id")
		}
		id, err := graphqltransport.ParseID(*argInput.ID, "invalid known id")
		if err != nil {
			return false, err
		}
		TypeIDValue, err := graphqltransport.ParseIDPtr(argInput.TypeID, "invalid known id")
		if err != nil {
			return false, err
		}
		CreateDeptValue, err := graphqltransport.ParseIDPtr(argInput.CreateDept, "invalid known id")
		if err != nil {
			return false, err
		}
		CreateByValue, err := graphqltransport.ParseIDPtr(argInput.CreateBy, "invalid known id")
		if err != nil {
			return false, err
		}
		UpdateByValue, err := graphqltransport.ParseIDPtr(argInput.UpdateBy, "invalid known id")
		if err != nil {
			return false, err
		}
		record := knownconvertor.ToKnownModifyRequest(&argInput)
		record.KnownId = id
		record.TypeId = TypeIDValue
		record.CreateDept = CreateDeptValue
		record.CreateBy = CreateByValue
		record.UpdateBy = UpdateByValue
		err = c.executor.ModifyKnown(ctx, record)
		return err == nil, err
	})
}

func (c *Controller) RemoveStellarKnowns(ctx context.Context, argIds []string) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "removeStellarKnowns", func() (bool, error) {
		if err := graphqltransport.AuthorizeTenant(security.PrincipalFromContext(ctx)); err != nil {
			return false, err
		}
		ids, err := graphqltransport.ParseIDs(argIds, "invalid known id")
		if err != nil {
			return false, err
		}
		err = c.executor.RemoveKnown(ctx, &stellarknownv1.KnownRemoveRequest{Ids: ids})
		return err == nil, err
	})
}

func (
	c *Controller) Mutation() graph.MutationResolver {
	return c
}

func (
	c *Controller) Query() graph.QueryResolver {
	return c
}
