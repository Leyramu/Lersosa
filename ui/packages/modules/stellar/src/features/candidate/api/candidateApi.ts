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

import {
  CandidateApi10QueryDocument,
  CandidateApi1QueryDocument,
  CandidateApi2MutationDocument,
  CandidateApi3MutationDocument,
  CandidateApi4MutationDocument,
  CandidateApi5MutationDocument,
  CandidateApi6MutationDocument,
  CandidateApi7MutationDocument,
  CandidateApi8QueryDocument,
  CandidateApi9MutationDocument
} from './__generated__/candidateApi.stellar_candidate.graphql';
import { getWebRequest, translateWebRuntime as t } from '@lersosa/platform-web-runtime';
import { graphqlRequest, normalizeNullablePage } from '@lersosa/platform-http';
import { generateSnowflakeIdString } from '@lersosa/platform-web-runtime/ids';
import type { ApiReply } from '@lersosa/platform-http/resource-graphql';
import { normalizeResourceRecord, scalarInputText } from '@lersosa/platform-http/resource-records';

const policy = { arrays: [], ids: ['id', 'ossId', 'typeId'], enums: [] };
const candidateGraphQL = '/stellar/candidate/graphql';
const postGraphQL = (url: string, body: { query: string; variables?: unknown; operationName?: string }) => getWebRequest().post(url, body);

export async function pageStellarData(
  payload: Record<string, unknown>
): Promise<ApiReply<{ rows: Record<string, unknown>[]; total: number; types?: Record<string, unknown>[] }>> {
  const data = await graphqlRequest<{ stellarCandidates: { rows: Record<string, unknown>[]; total: number; types?: Record<string, unknown>[] } }>(
    postGraphQL,
    candidateGraphQL,
    CandidateApi1QueryDocument,
    { ...payload, includeTypes: Boolean(payload.includeTypes) }
  );
  return { data: data.stellarCandidates };
}

export async function saveStellarData(metadata: Record<string, unknown>, file: File): Promise<ApiReply<void>> {
  await graphqlRequest(
    (url, operations) => {
      const form = new FormData();
      form.append('operations', JSON.stringify(operations));
      form.append('file', file);
      return getWebRequest().post(url, form, { headers: { 'Content-Type': undefined }, timeout: 0 });
    },
    candidateGraphQL,
    CandidateApi2MutationDocument,
    { metadata }
  );
  return {};
}

export async function modifyStellarData(payload: Record<string, unknown>): Promise<ApiReply<void>> {
  await graphqlRequest(postGraphQL, candidateGraphQL, CandidateApi3MutationDocument, {
    input: { ...normalizeResourceRecord(payload, policy), requestID: mutationRequestID(payload) }
  });
  return {};
}

export async function removeStellarData(payload: Record<string, unknown>): Promise<ApiReply<void>> {
  await graphqlRequest(postGraphQL, candidateGraphQL, CandidateApi4MutationDocument, {
    ids: payload.ids,
    requestID: mutationRequestID(payload)
  });
  return {};
}

export async function markStellarScreening(payload: Record<string, unknown>): Promise<ApiReply<void>> {
  await graphqlRequest(postGraphQL, candidateGraphQL, CandidateApi5MutationDocument, {
    id: payload.id,
    requestID: mutationRequestID(payload),
    direction: payload.direction
  });
  return {};
}

export async function markStellarReview(payload: Record<string, unknown>): Promise<ApiReply<void>> {
  await graphqlRequest(postGraphQL, candidateGraphQL, CandidateApi6MutationDocument, {
    id: payload.id,
    requestID: mutationRequestID(payload),
    typeCode: payload.typeCode,
    known: payload.known
  });
  return {};
}

export async function generateStellarMatches(payload: Record<string, unknown>): Promise<ApiReply<void>> {
  await graphqlRequest(postGraphQL, candidateGraphQL, CandidateApi7MutationDocument, {
    id: payload.id,
    requestID: mutationRequestID(payload),
    limit: payload.limit
  });
  return {};
}

export async function getStellarMatches(id: string): Promise<ApiReply<{ rows: Record<string, unknown>[] }>> {
  const data = await graphqlRequest<{ stellarCandidateMatches: { rows: Record<string, unknown>[] } }>(
    postGraphQL,
    candidateGraphQL,
    CandidateApi8QueryDocument,
    { id }
  );
  return { data: data.stellarCandidateMatches };
}

export async function verifyStellarFinal(payload: Record<string, unknown>): Promise<ApiReply<void>> {
  await graphqlRequest(postGraphQL, candidateGraphQL, CandidateApi9MutationDocument, {
    id: payload.id,
    requestID: mutationRequestID(payload),
    reviewStatus: payload.reviewStatus
  });
  return {};
}

function mutationRequestID(payload: Record<string, unknown>): string {
  return payload.requestID == null ? generateSnowflakeIdString() : scalarInputText(payload.requestID);
}

export async function listStellarTypes(): Promise<ApiReply<{ rows: Record<string, unknown>[] }>> {
  const data = await graphqlRequest<{
    stellarCandidateTypes: Record<string, unknown>[];
  }>(postGraphQL, candidateGraphQL, CandidateApi10QueryDocument);
  return { data: { rows: data.stellarCandidateTypes } };
}

export async function queryStellarData(
  params: Record<string, unknown>
): Promise<{ rows: Record<string, unknown>[]; total: number; types?: Record<string, unknown>[] }> {
  const reply = await pageStellarData(params);
  return { ...normalizeNullablePage(reply.data), ...(reply.data?.types === undefined ? {} : { types: reply.data.types }) };
}

export async function createStellarData(payload: Record<string, unknown>) {
  const file = payload.file;
  if (!(file instanceof File)) {
    throw new Error(t('stellar.candidate.uploadImageRequired'));
  }
  const metadata = {
    name: payload.name,
    period: payload.period,
    dispersionMeasure: payload.dispersionMeasure,
    raDeg: payload.raDeg,
    decDeg: payload.decDeg,
    galacticLongitude: payload.galacticLongitude,
    galacticLatitude: payload.galacticLatitude,
    surveyName: payload.surveyName,
    score: payload.score ?? Math.random(),
    fileName: file.name,
    originalName: file.name,
    fileSuffix: file.name.split('.').pop() || '',
    contentType: file.type || 'application/octet-stream',
    fileSize: file.size
  };
  await saveStellarData(metadata, file);
}

export async function updateStellarData(id: string, payload: Record<string, unknown>) {
  await modifyStellarData({
    id,
    name: payload.name,
    period: payload.period,
    dispersionMeasure: payload.dispersionMeasure,
    raDeg: payload.raDeg,
    decDeg: payload.decDeg,
    galacticLongitude: payload.galacticLongitude,
    galacticLatitude: payload.galacticLatitude,
    surveyName: payload.surveyName
  });
}

export async function deleteStellarData(ids: string[]) {
  await removeStellarData({ ids });
}

export async function screeningStellar(id: string, direction: 'left' | 'right') {
  await markStellarScreening({ id, direction });
}

export async function reviewStellar(id: string, typeCode: string, keepType = false) {
  await markStellarReview({ id, typeCode, known: keepType });
}

export async function matchStellar(id: string): Promise<Record<string, unknown>[]> {
  await generateStellarMatches({ id, limit: 5 });
  const reply = await getStellarMatches(id);
  return reply.data?.rows ?? [];
}

export async function verifyStellar(id: string, reviewStatus: 'confirmed_known' | 'confirmed_new' | 'rejected') {
  await verifyStellarFinal({ id, reviewStatus });
}

export async function fetchStellarTypes(): Promise<Record<string, unknown>[]> {
  const reply = await listStellarTypes();
  return reply.data?.rows ?? [];
}

/* GraphQL /stellar/candidate/graphql
query CandidateApi1Query($page: Int!, $pageSize: Int!, $name: String, $typeCode: String, $reviewStatus: String, $currentStage: String, $minScore: Float, $randomize: Boolean, $onlyUnknown: Boolean, $onlyCandidate: Boolean, $onlyNoise: Boolean, $verifyQueue: Boolean, $matchQueue: Boolean, $includeTypes: Boolean!) {
  stellarCandidates(
    page: $page
    pageSize: $pageSize
    name: $name
    typeCode: $typeCode
    reviewStatus: $reviewStatus
    currentStage: $currentStage
    minScore: $minScore
    randomize: $randomize
    onlyUnknown: $onlyUnknown
    onlyCandidate: $onlyCandidate
    onlyNoise: $onlyNoise
    verifyQueue: $verifyQueue
    matchQueue: $matchQueue
  ) {
    rows {
      id
      ossId: ossID
      typeId: typeID
      typeCode
      typeName
      name
      period
      dispersionMeasure
      raDeg
      decDeg
      galacticLongitude
      galacticLatitude
      surveyName
      score
      reviewStatus
      currentStage
      delFlag
      fileName
      originalName
      url
      contentType
      createTime
      updateTime
    }
    total
    types @include(if: $includeTypes) {
      typeId: typeID
      typeCode
      typeName
      color
      isEnable
    }
  }
}

mutation CandidateApi2Mutation($metadata: JSON!) {
  saveStellarCandidate(metadata: $metadata)
}

mutation CandidateApi3Mutation($input: StellarCandidateInput!) {
  modifyStellarCandidate(input: $input)
}

mutation CandidateApi4Mutation($ids: [ID!]!, $requestID: String!) {
  removeStellarCandidates(ids: $ids, requestID: $requestID)
}

mutation CandidateApi5Mutation($id: ID!, $requestID: String!, $direction: String!) {
  markStellarScreening(id: $id, requestID: $requestID, direction: $direction)
}

mutation CandidateApi6Mutation($id: ID!, $requestID: String!, $typeCode: String, $known: Boolean!) {
  markStellarReview(
    id: $id
    requestID: $requestID
    typeCode: $typeCode
    known: $known
  )
}

mutation CandidateApi7Mutation($id: ID!, $requestID: String!, $limit: Int) {
  generateStellarMatches(id: $id, requestID: $requestID, limit: $limit)
}

query CandidateApi8Query($id: ID!) {
  stellarCandidateMatches(id: $id) {
    rows {
      matchId: matchID
      knownId: knownID
      knownName
      sourceCatalog
      sourceObjectId: sourceObjectID
      matchScore
      angularDistance
      periodDiff
      dmDiff
      matchReason
    }
  }
}

mutation CandidateApi9Mutation($id: ID!, $requestID: String!, $reviewStatus: String!) {
  verifyStellarFinal(id: $id, requestID: $requestID, reviewStatus: $reviewStatus)
}

query CandidateApi10Query {
  stellarCandidateTypes {
    typeId: typeID
    typeCode
    typeName
    color
    isEnable
  }
}
*/
