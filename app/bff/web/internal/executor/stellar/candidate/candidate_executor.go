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

package candidate

import (
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"path/filepath"
	"strings"

	"github.com/leyramu/lersosa/api/bff/web/stellar/candidate/v1/graphql/model"
	ossv1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	v1 "github.com/leyramu/lersosa/api/stellar/service/candidate/v1"
	knownv1 "github.com/leyramu/lersosa/api/stellar/service/known/v1"
	typev1 "github.com/leyramu/lersosa/api/stellar/service/type/v1"
	candidateconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/stellar/candidate/convertor"
	resourceclient "github.com/leyramu/lersosa/app/bff/web/internal/client/resource"
	stellarclient "github.com/leyramu/lersosa/app/bff/web/internal/client/stellar"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/observability"
	"github.com/leyramu/lersosa/pkg/security"
	util "github.com/leyramu/lersosa/pkg/utils/convertor"
	"github.com/leyramu/lersosa/pkg/utils/snowflake"
)

type Executor struct {
	client      *stellarclient.CandidateClient
	knownClient *stellarclient.KnownClient
	typeClient  *stellarclient.TypeClient
	ossClient   *resourceclient.OssClient
}

func NewExecutor(client *stellarclient.CandidateClient, knownClient *stellarclient.KnownClient, typeClient *stellarclient.TypeClient, ossClient *resourceclient.OssClient) *Executor {
	return &Executor{client: client, knownClient: knownClient, typeClient: typeClient, ossClient: ossClient}
}

func (e *Executor) GetCandidate(ctx context.Context, request *v1.CandidateGetRequest) (_result0 *model.StellarCandidate, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	reply, err := e.client.GetCandidate(ctx, request)
	if err != nil {
		return nil, err
	}
	if reply.GetCandidate() == nil {
		return nil, graphqltransport.NewError("NOT_FOUND", "candidate not found")
	}
	types, files, err := e.readMetadata(ctx, []*v1.CandidateData{reply.GetCandidate()})
	if err != nil {
		return nil, err
	}
	data := reply.GetCandidate()
	return candidateconvertor.ToCandidate(data, types[data.GetTypeId()], files[data.GetOssId()]), nil
}

func (e *Executor) PageCandidate(ctx context.Context, request *v1.CandidatePageRequest, code string, includeTypes bool) (_result0 *model.StellarCandidatePage, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if request.GetPage() < 1 || request.GetPageSize() < 1 || request.GetPageSize() > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}

	filter := request.GetCandidates()
	if code != "" {
		pages, err := e.readTypes(ctx, &code)
		if err != nil {
			return nil, err
		}
		for _, page := range pages {
			for _, row := range page.GetRows() {
				if row != nil && row.GetTypeCode() == code {
					filter.TypeId = new(row.GetTypeId())
					break
				}
			}
			if filter.TypeId != nil {
				break
			}
		}
		if filter.TypeId == nil {
			return nil, graphqltransport.NewError("BAD_USER_INPUT", "stellar type not found: "+code)
		}
	}
	reply, err := e.client.PageCandidate(ctx, request)
	if err != nil {
		return nil, err
	}
	types, files, err := e.readMetadata(ctx, reply.GetCandidates())
	if err != nil {
		return nil, err
	}
	options := make([]*model.StellarCandidateType, 0)
	if includeTypes {
		options, err = e.ListTypes(ctx)
		if err != nil {
			return nil, err
		}
	}
	rows := util.MapSlice(reply.GetCandidates(), func(data *v1.CandidateData) *model.StellarCandidate {
		return candidateconvertor.ToCandidate(data, types[data.GetTypeId()], files[data.GetOssId()])
	})
	options = util.FilterSlice(options, func(row *model.StellarCandidateType) bool { return row.IsEnable })
	return candidateconvertor.ToCandidatePage(reply, rows, options), nil
}

func (e *Executor) GetMatches(ctx context.Context, request *v1.CandidateGetRequest) (_result0 *model.StellarCandidateMatches, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	data, err := e.getCandidate(ctx, request)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(data.GetMatches()))
	for _, match := range data.GetMatches() {
		if match == nil {
			return nil, graphqltransport.NewError("INTERNAL", "candidate match missing")
		}
		ids = append(ids, match.GetKnownId())
	}
	known, err := graphqltransport.RequestLoader(ctx, "stellar.candidate.known", e.batchKnown).LoadAll(ctx, ids)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.StellarCandidateMatch, 0, len(ids))
	for i, match := range data.GetMatches() {
		rows = append(rows, candidateconvertor.ToMatch(match, known[i]))
	}
	return candidateconvertor.ToCandidateMatches(data, rows), nil
}

func (e *Executor) PageDiscoveries(ctx context.Context, request *v1.CandidatePageRequest) (_result0 *model.StellarDiscoveryPage, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if request.GetPage() < 1 || request.GetPageSize() < 1 || request.GetPageSize() > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}
	reply, err := e.client.PageCandidate(ctx, request)
	if err != nil {
		return nil, err
	}
	return candidateconvertor.ToDiscoveryPage(reply), nil
}

func (e *Executor) PageHistories(ctx context.Context, request *v1.CandidatePageRequest) (_result0 *model.StellarHistoryPage, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if request.GetPage() < 1 || request.GetPageSize() < 1 || request.GetPageSize() > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}
	reply, err := e.client.PageCandidate(ctx, request)
	if err != nil {
		return nil, err
	}
	return candidateconvertor.ToHistoryPage(reply), nil
}

func (e *Executor) SaveCandidate(ctx context.Context, request *v1.CandidateSaveRequest, file *ossv1.OssSaveRequest_Metadata, content io.Reader) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	principal, _ := security.PrincipalFromContext(ctx)
	if request == nil || request.GetObservation() == nil || strings.TrimSpace(request.GetObservation().GetName()) == "" || file == nil || file.GetOriginalName() == "" || file.GetFileSize() <= 0 || content == nil {
		return graphqltransport.NewError("BAD_USER_INPUT", "missing candidate file or name")
	}
	ref, err := e.typeReference(ctx, "unknown")
	if err != nil {
		return err
	}
	file.OssId, request.InfoId, request.Id = snowflake.GenerateInt64(), snowflake.GenerateInt64(), snowflake.GenerateInt64()
	file.IsEnable = new(true)
	if file.FileName == "" {
		file.FileName = file.OriginalName
	}
	if file.FileSuffix == "" {
		file.FileSuffix = strings.TrimPrefix(filepath.Ext(file.OriginalName), ".")
	}
	if _, err := e.ossClient.SaveOss(ctx, &ossv1.OssSaveRequest{Payload: &ossv1.OssSaveRequest_Metadata_{Metadata: file}}, content); err != nil {
		return err
	}
	request.UserId, request.OssId, request.Type = principal.UserID, file.OssId, ref
	if request.Score == 0 {
		request.Score = rand.Float64()
	}
	if _, err := e.client.SaveCandidate(ctx, request); err != nil {
		if _, cleanupErr := e.ossClient.RemoveOss(ctx, &ossv1.OssRemoveRequest{Osses: []*ossv1.OssRemoveRequest_Oss{{OssId: file.OssId}}}); cleanupErr != nil {
			return errors.Join(err, cleanupErr)
		}
		return err
	}
	return nil
}

func (e *Executor) ModifyCandidate(ctx context.Context, request *v1.CandidateModifyRequest, typeCode string) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	switch {
	case request.GetScreening() != nil:
		action := request.GetScreening()
		code := "candidate"
		if action.Direction == "left" {
			code = "noise"
		} else if action.Direction != "right" {
			return graphqltransport.NewError("BAD_USER_INPUT", "invalid screening direction")
		}
		ref, err := e.typeReference(ctx, code)
		if err != nil {
			return err
		}
		action.Type = ref
	case request.GetReview() != nil && !request.GetReview().KeepType:
		ref, err := e.typeReference(ctx, typeCode)
		if err != nil {
			return err
		}
		request.GetReview().Type = ref
	case request.GetMatching() != nil:
		action := request.GetMatching()
		if action.Limit < 1 || action.Limit > 100 {
			return graphqltransport.NewError("BAD_USER_INPUT", "invalid match limit")
		}
		current, err := e.getCandidate(ctx, &v1.CandidateGetRequest{Id: request.GetId()})
		if err != nil {
			return err
		}
		typeID := current.GetTypeId()
		pages, err := graphqltransport.LoadAllPages("known reference query was truncated", func(page int32) (*knownv1.KnownPageReply, error) {
			return e.knownClient.PageKnown(ctx, &knownv1.KnownPageRequest{Page: page, PageSize: 100, TypeId: &typeID})
		})
		if err != nil {
			return err
		}
		for _, page := range pages {
			for _, known := range page.GetRows() {
				if known == nil || known.GetTypeId() != typeID {
					return graphqltransport.NewError("INTERNAL", "known reference row missing")
				}
				action.References = append(action.References, &v1.CandidateKnownReference{Id: known.GetKnownId(), TypeId: known.GetTypeId(), Period: known.Period, DispersionMeasure: known.DispersionMeasure, RaDeg: &known.RaDeg, DecDeg: &known.DecDeg})
			}
		}
	}
	_, err := e.client.ModifyCandidate(ctx, request)
	return err
}

func (e *Executor) RemoveCandidate(ctx context.Context, request *v1.CandidateRemoveRequest) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	_, err := e.client.RemoveCandidate(ctx, request)
	return err
}

func (e *Executor) getCandidate(ctx context.Context, request *v1.CandidateGetRequest) (*v1.CandidateData, error) {
	reply, err := e.client.GetCandidate(ctx, request)
	if err != nil {
		return nil, err
	}
	if reply.GetCandidate() == nil {
		return nil, graphqltransport.NewError("NOT_FOUND", "candidate not found")
	}
	return reply.GetCandidate(), nil
}

func (e *Executor) typeReference(ctx context.Context, code string) (*v1.CandidateTypeReference, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "stellar type code is required")
	}
	pages, err := e.readTypes(ctx, &code)
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		for _, row := range page.GetRows() {
			if row != nil && row.GetTypeCode() == code {
				return &v1.CandidateTypeReference{Id: row.GetTypeId(), Code: row.GetTypeCode()}, nil
			}
		}
	}
	return nil, graphqltransport.NewError("BAD_USER_INPUT", "stellar type not found: "+code)
}

func (e *Executor) readTypes(ctx context.Context, code *string) ([]*typev1.TypePageReply, error) {
	return graphqltransport.LoadAllPages("incomplete stellar type page", func(page int32) (*typev1.TypePageReply, error) {
		return e.typeClient.PageType(ctx, &typev1.TypePageRequest{Page: page, PageSize: 100, TypeCode: code})
	})
}

func (e *Executor) readMetadata(ctx context.Context, data []*v1.CandidateData) (map[int64]*typev1.TypePageReply_Type, map[int64]*ossv1.OssPageReply_Oss, error) {
	types := make(map[int64]*typev1.TypePageReply_Type)
	files := make(map[int64]*ossv1.OssPageReply_Oss)
	fileIDs := make([]int64, 0, len(data))
	typeIDs := make([]int64, 0, len(data))
	for _, row := range data {
		if row == nil || row.GetObservation() == nil {
			return nil, nil, graphqltransport.NewError("INTERNAL", "candidate observation missing")
		}
		typeIDs = append(typeIDs, row.GetTypeId())
		fileIDs = append(fileIDs, row.GetOssId())
	}
	loadedTypes, err := graphqltransport.RequestLoader(ctx, "stellar.candidate.types", e.batchTypes).LoadAll(ctx, typeIDs)
	if err != nil {
		return nil, nil, err
	}
	for _, typ := range loadedTypes {
		types[typ.GetTypeId()] = typ
	}

	loader := graphqltransport.RequestLoader(ctx, "stellar.candidate.oss", e.batchFiles)
	loaded, err := loader.LoadAll(ctx, fileIDs)
	if err != nil {
		return nil, nil, err
	}
	for _, file := range loaded {
		files[file.GetOssId()] = file
	}
	return types, files, nil
}

func (e *Executor) batchFiles(ctx context.Context, ids []int64) ([]*ossv1.OssPageReply_Oss, []error) {
	values, failures := make([]*ossv1.OssPageReply_Oss, len(ids)), make([]error, len(ids))
	var batchErr error
	indexed := make(map[int64]*ossv1.OssPageReply_Oss, len(ids))
	reply, err := e.ossClient.PageOss(ctx, &ossv1.OssPageRequest{PageNum: 1, PageSize: int32(len(ids)), OssIds: ids})
	batchErr = err
	if err == nil {
		for _, file := range reply.GetRows() {
			if file == nil {
				batchErr = graphqltransport.NewError("INTERNAL", "stellar file row missing")
				break
			}
			indexed[file.GetOssId()] = file
		}
	}
	for i, id := range ids {
		values[i], failures[i] = indexed[id], batchErr
		if batchErr == nil && values[i] == nil {
			failures[i] = graphqltransport.NewError("NOT_FOUND", "stellar file unavailable")
		}
	}
	return values, failures
}

func (e *Executor) batchTypes(ctx context.Context, ids []int64) ([]*typev1.TypePageReply_Type, []error) {
	values, failures := make([]*typev1.TypePageReply_Type, len(ids)), make([]error, len(ids))
	indexed := make(map[int64]*typev1.TypePageReply_Type, len(ids))
	reply, err := e.typeClient.PageType(ctx, &typev1.TypePageRequest{Page: 1, PageSize: int32(len(ids)), TypeIds: ids})
	if err == nil {
		for _, row := range reply.GetRows() {
			if row == nil {
				err = graphqltransport.NewError("INTERNAL", "stellar type row missing")
				break
			}
			indexed[row.GetTypeId()] = row
		}
	}
	for i, id := range ids {
		values[i], failures[i] = indexed[id], err
		if err == nil && values[i] == nil {
			failures[i] = graphqltransport.NewError("NOT_FOUND", "stellar type unavailable")
		}
	}
	return values, failures
}

func (e *Executor) batchKnown(ctx context.Context, ids []int64) ([]*knownv1.KnownPageReply_Known, []error) {
	values, failures := make([]*knownv1.KnownPageReply_Known, len(ids)), make([]error, len(ids))
	indexed := make(map[int64]*knownv1.KnownPageReply_Known, len(ids))
	reply, err := e.knownClient.PageKnown(ctx, &knownv1.KnownPageRequest{Page: 1, PageSize: int32(len(ids)), KnownIds: ids})
	if err == nil {
		for _, row := range reply.GetRows() {
			if row == nil {
				err = graphqltransport.NewError("INTERNAL", "stellar known row missing")
				break
			}
			indexed[row.GetKnownId()] = row
		}
	}
	for i, id := range ids {
		values[i], failures[i] = indexed[id], err
		if err == nil && values[i] == nil {
			failures[i] = graphqltransport.NewError("NOT_FOUND", "stellar known unavailable")
		}
	}
	return values, failures
}

func (e *Executor) ListTypes(ctx context.Context) (_result0 []*model.StellarCandidateType, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	pages, err := e.readTypes(ctx, nil)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.StellarCandidateType, 0)
	for _, page := range pages {
		for _, row := range page.GetRows() {
			if row != nil {
				rows = append(rows, candidateconvertor.ToCandidateType(row))
			}
		}
	}
	return rows, nil
}
