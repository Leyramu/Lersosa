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

package typeexecutor

import (
	"context"
	"io"

	"google.golang.org/protobuf/proto"

	"github.com/leyramu/lersosa/api/bff/web/stellar/type/v1/graphql/model"
	stellartypev1 "github.com/leyramu/lersosa/api/stellar/service/type/v1"
	typeconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/stellar/type/convertor"
	stellarclient "github.com/leyramu/lersosa/app/bff/web/internal/client/stellar"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/observability"
	pkgSnowflake "github.com/leyramu/lersosa/pkg/utils/snowflake"
)

type Executor struct {
	client *stellarclient.TypeClient
}

func NewExecutor(client *stellarclient.TypeClient) *Executor {
	return &Executor{client: client}
}

func (e *Executor) GetType(ctx context.Context, request *stellartypev1.TypeGetRequest) (_result0 *model.StellarType, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if request.GetTypeId() <= 0 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid stellar type id")
	}

	reply, err := e.client.GetType(ctx, request)
	if err != nil {
		return nil, err
	}
	return typeconvertor.ToStellarTypeFromGet(reply), nil
}

func (e *Executor) PageType(ctx context.Context, request *stellartypev1.TypePageRequest) (_result0 *model.StellarTypePage, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if request.GetPage() < 1 || request.GetPageSize() < 1 || request.GetPageSize() > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}
	allRows, ok := proto.Clone(request).(*stellartypev1.TypePageRequest)
	if !ok {
		return nil, graphqltransport.NewError("INTERNAL", "unexpected request type")
	}
	allRows.Page, allRows.PageSize = 1, 0
	reply, err := e.client.PageType(ctx, allRows)
	if err != nil {
		return nil, err
	}
	rows := reply.GetRows()
	reply.Total = int32(len(rows))
	start := int64(request.GetPage()-1) * int64(request.GetPageSize())
	if start >= int64(len(rows)) {
		reply.Rows = []*stellartypev1.TypePageReply_Type{}
		return typeconvertor.ToStellarTypePage(reply), nil
	}
	end := min(start+int64(request.GetPageSize()), int64(len(rows)))
	reply.Rows = rows[int(start):int(end)]
	return typeconvertor.ToStellarTypePage(reply), nil
}

func (e *Executor) SaveType(ctx context.Context, request *stellartypev1.TypeSaveRequest) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	prepared, ok := proto.Clone(request).(*stellartypev1.TypeSaveRequest)
	if !ok {
		return graphqltransport.NewError("INTERNAL", "unexpected request type")
	}
	if prepared.TypeId == 0 {
		prepared.TypeId = pkgSnowflake.GenerateInt64()
	}

	request = prepared

	if request.GetTypeId() < 0 || request.GetTypeCode() == "" || request.GetTypeName() == "" {
		return graphqltransport.NewError("BAD_USER_INPUT", "invalid stellar type")
	}
	_, err := e.client.SaveType(ctx, request)
	return err
}

// ImportType 传递模板原文件。
func (e *Executor) ImportType(ctx context.Context, request *stellartypev1.TypeImportRequest, file io.Reader) (_result0 error) {
	ctx, operation := observability.StartOperation(ctx)
	defer operation.End(&_result0)
	_, err := e.client.ImportType(ctx, request, file)
	return err
}

func (e *Executor) ModifyType(ctx context.Context, request *stellartypev1.TypeModifyRequest) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	if _, err := e.GetType(ctx, &stellartypev1.TypeGetRequest{TypeId: request.GetTypeId()}); err != nil {
		return err
	}
	if request.GetTypeId() <= 0 || request.GetTypeCode() == "" || request.GetTypeName() == "" {
		return graphqltransport.NewError("BAD_USER_INPUT", "invalid stellar type")
	}
	_, err := e.client.ModifyType(ctx, request)
	return err
}

func (e *Executor) RemoveType(ctx context.Context, request *stellartypev1.TypeRemoveRequest) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	for _, id := range request.GetIds() {
		if _, err := e.GetType(ctx, &stellartypev1.TypeGetRequest{TypeId: id}); err != nil {
			return err
		}
	}

	if len(request.GetIds()) == 0 {
		return graphqltransport.NewError("BAD_USER_INPUT", "missing stellar type ids")
	}
	_, err := e.client.RemoveType(ctx, request)
	return err
}
