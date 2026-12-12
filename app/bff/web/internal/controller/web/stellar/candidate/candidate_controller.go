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
	"encoding/json"
	"strings"

	candidateconvertor "github.com/leyramu/lersosa/app/bff/web/internal/acl/stellar/candidate/convertor"

	gqlexecutor "github.com/99designs/gqlgen/graphql/executor"
	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"

	bffv1 "github.com/leyramu/lersosa/api/bff/web/stellar/candidate/v1"
	"github.com/leyramu/lersosa/api/bff/web/stellar/candidate/v1/graphql/graph"
	"github.com/leyramu/lersosa/api/bff/web/stellar/candidate/v1/graphql/model"
	ossv1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	candidatev1 "github.com/leyramu/lersosa/api/stellar/service/candidate/v1"
	candidateexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/candidate"
	graphqltransport "github.com/leyramu/lersosa/pkg/graphql"
	"github.com/leyramu/lersosa/pkg/security"
)

var _ graph.ResolverRoot = (*Controller)(nil)

type Controller struct {
	bffv1.UnimplementedCandidateServer
	executor *candidateexecutor.Executor

	schema *gqlexecutor.Executor
}

func NewController(executor *candidateexecutor.Executor) *Controller {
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

func (c *Controller) authorize(ctx context.Context) error {
	return graphqltransport.Authorize(security.PrincipalFromContext(ctx))
}

func (c *Controller) mutationRequest(ctx context.Context, value, requestID string) (*candidatev1.CandidateModifyRequest, error) {
	if err := c.authorize(ctx); err != nil {
		return nil, err
	}
	id, err := graphqltransport.ParseID(value, "invalid candidate id")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(requestID) == "" || len(requestID) > 128 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "candidate request ID is required")
	}
	p, _ := security.PrincipalFromContext(ctx)
	return &candidatev1.CandidateModifyRequest{Id: id, UserId: p.UserID, RequestId: requestID}, nil
}

func (c *Controller) SaveStellarCandidate(ctx context.Context, argMetadata map[string]any) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "saveStellarCandidate", func() (bool, error) {
		if err := c.authorize(ctx); err != nil {
			return false, err
		}
		observation := map[string]any{}
		candidateMetadata := map[string]any{"observation": observation}
		fileMetadata := map[string]any{}
		fields := (&candidatev1.CandidateObservation{}).ProtoReflect().Descriptor().Fields()
		for name, value := range argMetadata {
			switch name {
			case "score":
				candidateMetadata[name] = value
			case "fileName", "file_name", "originalName", "original_name", "fileSuffix", "file_suffix", "contentType", "content_type", "fileSize", "file_size", "service":
				fileMetadata[name] = value
			default:
				if fields.ByJSONName(name) == nil && fields.ByName(protoreflect.Name(name)) == nil {
					return false, graphqltransport.NewError("BAD_USER_INPUT", "invalid candidate save metadata")
				}
				observation[name] = value
			}
		}
		candidateJSON, err := json.Marshal(candidateMetadata)
		if err != nil {
			return false, err
		}
		fileJSON, err := json.Marshal(fileMetadata)
		if err != nil {
			return false, err
		}
		request := &candidatev1.CandidateSaveRequest{}
		metadata := &ossv1.OssSaveRequest_Metadata{}
		if err := protojson.Unmarshal(candidateJSON, request); err != nil {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "invalid candidate save metadata")
		}
		if err := protojson.Unmarshal(fileJSON, metadata); err != nil {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "invalid candidate file metadata")
		}
		file, err := graphqltransport.OpenFile(ctx)
		if err != nil {
			return false, graphqltransport.NewError("BAD_USER_INPUT", err.Error())
		}
		defer func() { _ = file.Close() }()
		err = c.executor.SaveCandidate(ctx, request, metadata, file)
		return err == nil, err
	})
}

func (c *Controller) StellarCandidates(ctx context.Context, argPage, argPageSize int32, argName, argTypeCode, argReviewStatus, argCurrentStage *string, argMinScore *float64, argRandomize, argOnlyUnknown, argOnlyCandidate, argOnlyNoise, argVerifyQueue, argMatchQueue *bool) (*model.StellarCandidatePage, error) {
	if err := c.authorize(ctx); err != nil {
		return nil, err
	}
	if argPage < 1 || argPageSize < 1 || argPageSize > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}
	filter := &candidatev1.CandidatePageRequest_Candidates{Name: argName, ReviewStatus: argReviewStatus, CurrentStage: argCurrentStage, MinScore: argMinScore, Randomize: argRandomize != nil && *argRandomize, VerifyQueue: argVerifyQueue != nil && *argVerifyQueue}
	if argMatchQueue != nil && *argMatchQueue {
		filter.ReviewStatus = new("need_follow_up")
		filter.CurrentStage = new("manual_review")
	}
	code := ""
	if argTypeCode != nil {
		code = strings.TrimSpace(*argTypeCode)
	}
	if argOnlyUnknown != nil && *argOnlyUnknown {
		code = "unknown"
	}
	if argOnlyCandidate != nil && *argOnlyCandidate {
		code = "candidate"
		filter.ReviewStatus = new("reviewing")
	}
	if argOnlyNoise != nil && *argOnlyNoise {
		code = "noise"
	}
	return c.executor.PageCandidate(ctx, &candidatev1.CandidatePageRequest{Page: argPage, PageSize: argPageSize, View: &candidatev1.CandidatePageRequest_Candidates_{Candidates: filter}}, code, graphqltransport.SelectedFieldNames(ctx)["types"])
}

func (c *Controller) StellarCandidate(ctx context.Context, argId string) (*model.StellarCandidate, error) {
	if err := c.authorize(ctx); err != nil {
		return nil, err
	}
	id, err := graphqltransport.ParseID(argId, "invalid candidate id")
	if err != nil {
		return nil, err
	}
	return c.executor.GetCandidate(ctx, &candidatev1.CandidateGetRequest{Id: id})
}

func (c *Controller) StellarCandidateMatches(ctx context.Context, argId string) (*model.StellarCandidateMatches, error) {
	if err := c.authorize(ctx); err != nil {
		return nil, err
	}
	id, err := graphqltransport.ParseID(argId, "invalid candidate id")
	if err != nil {
		return nil, err
	}
	return c.executor.GetMatches(ctx, &candidatev1.CandidateGetRequest{Id: id})
}

func (c *Controller) StellarCandidateTypes(ctx context.Context) ([]*model.StellarCandidateType, error) {
	if err := c.authorize(ctx); err != nil {
		return nil, err
	}
	return c.executor.ListTypes(ctx)
}

func (c *Controller) StellarDiscoveries(ctx context.Context, argPage, argPageSize int32, argCandidateID, argName, argDiscoveryStatus *string) (*model.StellarDiscoveryPage, error) {
	if err := c.authorize(ctx); err != nil {
		return nil, err
	}
	if argPage < 1 || argPageSize < 1 || argPageSize > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}
	id, err := graphqltransport.ParseIDPtr(argCandidateID, "invalid candidate id")
	if err != nil {
		return nil, err
	}
	return c.executor.PageDiscoveries(ctx, &candidatev1.CandidatePageRequest{Page: argPage, PageSize: argPageSize, View: &candidatev1.CandidatePageRequest_Discoveries_{Discoveries: &candidatev1.CandidatePageRequest_Discoveries{StatusId: id, Name: argName, DiscoveryStatus: argDiscoveryStatus}}})
}

func (c *Controller) StellarHistories(ctx context.Context, argPage, argPageSize int32, argCandidateID, argAction *string) (*model.StellarHistoryPage, error) {
	if err := c.authorize(ctx); err != nil {
		return nil, err
	}
	if argPage < 1 || argPageSize < 1 || argPageSize > 100 {
		return nil, graphqltransport.NewError("BAD_USER_INPUT", "invalid page")
	}
	id, err := graphqltransport.ParseIDPtr(argCandidateID, "invalid candidate id")
	if err != nil {
		return nil, err
	}
	return c.executor.PageHistories(ctx, &candidatev1.CandidatePageRequest{Page: argPage, PageSize: argPageSize, View: &candidatev1.CandidatePageRequest_Histories_{Histories: &candidatev1.CandidatePageRequest_Histories{StatusId: id, Action: argAction}}})
}

func (c *Controller) ModifyStellarCandidate(ctx context.Context, argInput model.StellarCandidateInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "modifyStellarCandidate", func() (bool, error) {
		r, err := c.mutationRequest(ctx, argInput.ID, argInput.RequestID)
		if err != nil {
			return false, err
		}
		r.Action = &candidatev1.CandidateModifyRequest_Observation{Observation: candidateconvertor.ToCandidateObservation(&argInput)}
		err = c.executor.ModifyCandidate(ctx, r, "")
		return err == nil, err
	})
}

func (c *Controller) MarkStellarScreening(ctx context.Context, argId, argRequestID, argDirection string) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "markStellarScreening", func() (bool, error) {
		r, err := c.mutationRequest(ctx, argId, argRequestID)
		if err != nil {
			return false, err
		}
		r.Action = &candidatev1.CandidateModifyRequest_Screening_{Screening: &candidatev1.CandidateModifyRequest_Screening{Direction: argDirection}}
		err = c.executor.ModifyCandidate(ctx, r, "")
		return err == nil, err
	})
}

func (c *Controller) MarkStellarReview(ctx context.Context, argId, argRequestID string, argTypeCode *string, argKnown bool) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "markStellarReview", func() (bool, error) {
		r, err := c.mutationRequest(ctx, argId, argRequestID)
		if err != nil {
			return false, err
		}
		code := ""
		if argTypeCode != nil {
			code = *argTypeCode
		}
		r.Action = &candidatev1.CandidateModifyRequest_Review_{Review: &candidatev1.CandidateModifyRequest_Review{KeepType: argKnown}}
		err = c.executor.ModifyCandidate(ctx, r, code)
		return err == nil, err
	})
}

func (c *Controller) GenerateStellarMatches(ctx context.Context, argId, argRequestID string, argLimit *int32) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "generateStellarMatches", func() (bool, error) {
		r, err := c.mutationRequest(ctx, argId, argRequestID)
		if err != nil {
			return false, err
		}
		limit := int32(5)
		if argLimit != nil {
			limit = *argLimit
		}
		r.Action = &candidatev1.CandidateModifyRequest_Matching_{Matching: &candidatev1.CandidateModifyRequest_Matching{Limit: limit}}
		err = c.executor.ModifyCandidate(ctx, r, "")
		return err == nil, err
	})
}

func (c *Controller) VerifyStellarFinal(ctx context.Context, argId, argRequestID, argReviewStatus string) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "verifyStellarFinal", func() (bool, error) {
		r, err := c.mutationRequest(ctx, argId, argRequestID)
		if err != nil {
			return false, err
		}
		r.Action = &candidatev1.CandidateModifyRequest_Verification_{Verification: &candidatev1.CandidateModifyRequest_Verification{ReviewStatus: argReviewStatus}}
		err = c.executor.ModifyCandidate(ctx, r, "")
		return err == nil, err
	})
}

func (c *Controller) RemoveStellarCandidates(ctx context.Context, argIds []string, argRequestID string) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "removeStellarCandidates", func() (bool, error) {
		if err := c.authorize(ctx); err != nil {
			return false, err
		}
		if len(argIds) == 0 || len(argIds) > 100 || strings.TrimSpace(argRequestID) == "" || len(argRequestID) > 128 {
			return false, graphqltransport.NewError("BAD_USER_INPUT", "candidate IDs and request ID are required")
		}
		p, _ := security.PrincipalFromContext(ctx)
		r := &candidatev1.CandidateRemoveRequest{UserId: p.UserID, RequestId: argRequestID}
		for _, value := range argIds {
			id, err := graphqltransport.ParseID(value, "invalid candidate id")
			if err != nil {
				return false, err
			}
			r.Ids = append(r.Ids, id)
		}
		err := c.executor.RemoveCandidate(ctx, r)
		return err == nil, err
	})
}

func (c *Controller) ModifyStellarDiscovery(ctx context.Context, argInput model.StellarDiscoveryInput) (bool, error) {
	return graphqltransport.ExecuteMutation(ctx, "modifyStellarDiscovery", func() (bool, error) {
		r, err := c.mutationRequest(ctx, argInput.ID, argInput.RequestID)
		if err != nil {
			return false, err
		}
		r.Action = &candidatev1.CandidateModifyRequest_Discovery_{Discovery: candidateconvertor.ToCandidateDiscovery(&argInput)}
		err = c.executor.ModifyCandidate(ctx, r, "")
		return err == nil, err
	})
}

func (c *Controller) Mutation() graph.MutationResolver {
	return c
}

func (c *Controller) Query() graph.QueryResolver {
	return c
}
