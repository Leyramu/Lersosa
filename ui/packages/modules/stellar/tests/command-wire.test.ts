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

import { normalizeGraphQLWire } from '../../../platform/http/tests/graphql-wire';
import { expect, test } from 'vite-plus/test';
import { setWebRuntime } from '@lersosa/platform-web-runtime';
import * as candidate from '../src/features/candidate/api/candidateApi';
import { modifyType, readType, removeType, saveType } from '../src/features/type/api/typeApi';
import { modifyKnown, readKnown, removeKnown, saveKnown } from '../src/features/known/api/knownApi';
import { modifyDiscovery, readDiscovery } from '../src/features/discovery/api/discoveryApi';
import { readHistory } from '../src/features/history/api/historyApi';

test('all twenty active candidate and catalog requests preserve their GraphQL wire contracts', async () => {
  const id = '9223372036854775807';
  const candidateUrl = '/stellar/candidate/graphql';
  const typeUrl = '/stellar/type/graphql';
  const knownUrl = '/stellar/known/graphql';
  const baseline: Array<{ action: string; invoke: () => Promise<unknown>; url: string; query: string; variables?: unknown }> = [
    {
      action: 'pageStellarData',
      invoke: () => candidate.pageStellarData({ page: 2, pageSize: 10, onlyCandidate: true, includeTypes: true }),
      url: candidateUrl,
      query: `query($page: Int!, $pageSize: Int!, $name: String, $typeCode: String, $reviewStatus: String, $currentStage: String, $minScore: Float, $randomize: Boolean, $onlyUnknown: Boolean, $onlyCandidate: Boolean, $onlyNoise: Boolean, $verifyQueue: Boolean, $matchQueue: Boolean) {
        stellarCandidates(page: $page, pageSize: $pageSize, name: $name, typeCode: $typeCode, reviewStatus: $reviewStatus, currentStage: $currentStage, minScore: $minScore, randomize: $randomize, onlyUnknown: $onlyUnknown, onlyCandidate: $onlyCandidate, onlyNoise: $onlyNoise, verifyQueue: $verifyQueue, matchQueue: $matchQueue) {
          rows { id ossId: ossID typeId: typeID typeCode typeName name period dispersionMeasure raDeg decDeg galacticLongitude galacticLatitude surveyName score reviewStatus currentStage delFlag fileName originalName url contentType createTime updateTime }
          total
          types { typeId: typeID typeCode typeName color isEnable }
        }
      }`,
      variables: { page: 2, pageSize: 10, onlyCandidate: true, includeTypes: true }
    },
    {
      action: 'modifyStellarData',
      invoke: () => candidate.modifyStellarData({ id, name: 'Updated', period: 0 }),
      url: candidateUrl,
      query: 'mutation($input: StellarCandidateInput!) { modifyStellarCandidate(input: $input) }',
      variables: { input: { id: '9223372036854775807', name: 'Updated', period: 0, requestID: expect.any(String) } }
    },
    {
      action: 'removeStellarData',
      invoke: () => candidate.removeStellarData({ ids: [id, '42'], requestID: 'remove-1' }),
      url: candidateUrl,
      query: 'mutation($ids: [ID!]!, $requestID: String!) { removeStellarCandidates(ids: $ids, requestID: $requestID) }',
      variables: { ids: ['9223372036854775807', '42'], requestID: 'remove-1' }
    },
    {
      action: 'markStellarScreening',
      invoke: () => candidate.markStellarScreening({ id, direction: 'right', requestID: 'screen-1' }),
      url: candidateUrl,
      query:
        'mutation($id: ID!, $requestID: String!, $direction: String!) { markStellarScreening(id: $id, requestID: $requestID, direction: $direction) }',
      variables: { id: '9223372036854775807', requestID: 'screen-1', direction: 'right' }
    },
    {
      action: 'markStellarReview',
      invoke: () => candidate.markStellarReview({ id, typeCode: 'candidate', known: false, requestID: 'review-1' }),
      url: candidateUrl,
      query:
        'mutation($id: ID!, $requestID: String!, $typeCode: String, $known: Boolean!) { markStellarReview(id: $id, requestID: $requestID, typeCode: $typeCode, known: $known) }',
      variables: { id: '9223372036854775807', requestID: 'review-1', typeCode: 'candidate', known: false }
    },
    {
      action: 'generateStellarMatches',
      invoke: () => candidate.generateStellarMatches({ id, limit: 5, requestID: 'match-1' }),
      url: candidateUrl,
      query: 'mutation($id: ID!, $requestID: String!, $limit: Int) { generateStellarMatches(id: $id, requestID: $requestID, limit: $limit) }',
      variables: { id: '9223372036854775807', requestID: 'match-1', limit: 5 }
    },
    {
      action: 'getStellarMatches',
      invoke: () => candidate.getStellarMatches(id),
      url: candidateUrl,
      query:
        'query($id: ID!) { stellarCandidateMatches(id: $id) { rows { matchId: matchID knownId: knownID knownName sourceCatalog sourceObjectId: sourceObjectID matchScore angularDistance periodDiff dmDiff matchReason } } }',
      variables: { id: '9223372036854775807' }
    },
    {
      action: 'verifyStellarFinal',
      invoke: () => candidate.verifyStellarFinal({ id, reviewStatus: 'confirmed_new', requestID: 'verify-1' }),
      url: candidateUrl,
      query:
        'mutation($id: ID!, $requestID: String!, $reviewStatus: String!) { verifyStellarFinal(id: $id, requestID: $requestID, reviewStatus: $reviewStatus) }',
      variables: { id: '9223372036854775807', requestID: 'verify-1', reviewStatus: 'confirmed_new' }
    },
    {
      action: 'listStellarTypes',
      invoke: () => candidate.listStellarTypes(),
      url: candidateUrl,
      query: '{ stellarCandidateTypes { typeId: typeID typeCode typeName color isEnable } }'
    },
    {
      action: 'type:read',
      invoke: () => readType({ page: '2', pageSize: '10', typeCode: 'candidate', isEnable: false }),
      url: typeUrl,
      query:
        'query($page: Int!, $pageSize: Int!, $typeCode: String, $typeName: String, $description: String, $color: String, $sort: Int, $isEnable: Boolean, $beginTime: Time, $endTime: Time) { stellarTypes(page: $page, pageSize: $pageSize, typeCode: $typeCode, typeName: $typeName, description: $description, color: $color, sort: $sort, isEnable: $isEnable, beginTime: $beginTime, endTime: $endTime) { rows { id typeCode typeName description color sort isEnable createDept createBy createTime updateBy updateTime } total } }',
      variables: { page: 2, pageSize: 10, typeCode: 'candidate', isEnable: false }
    },
    {
      action: 'type:save',
      invoke: async () => {
        return saveType({
          typeId: id,
          typeCode: 'candidate',
          typeName: 'Candidate',
          sort: '0',
          isEnable: true,
          createBy: '42'
        });
      },
      url: typeUrl,
      query: 'mutation($input: StellarTypeInput!) { saveStellarType(input: $input) }',
      variables: {
        input: {
          id: '9223372036854775807',
          typeCode: 'candidate',
          typeName: 'Candidate',
          sort: 0,
          isEnable: true
        }
      }
    },
    {
      action: 'type:modify',
      invoke: async () => {
        return modifyType(id, {
          typeCode: 'candidate',
          typeName: 'Updated',
          sort: '1',
          isEnable: true,
          updateBy: '42'
        });
      },
      url: typeUrl,
      query: 'mutation($input: StellarTypeInput!) { modifyStellarType(input: $input) }',
      variables: {
        input: {
          id: '9223372036854775807',
          typeCode: 'candidate',
          typeName: 'Updated',
          sort: 1,
          isEnable: true
        }
      }
    },
    {
      action: 'type:remove',
      invoke: async () => {
        return removeType(id);
      },
      url: typeUrl,
      query: 'mutation($ids: [ID!]!) { removeStellarTypes(ids: $ids) }',
      variables: { ids: ['9223372036854775807'] }
    },
    {
      action: 'known:read',
      invoke: () => readKnown({ page: '2', pageSize: '10', typeId: id, sourceCatalog: 'ATNF' }),
      url: knownUrl,
      query:
        'query($page: Int!, $pageSize: Int!, $sourceCatalog: String, $sourceObjectID: String, $name: String, $typeID: ID, $period: Float, $dispersionMeasure: Float, $raDeg: Float, $decDeg: Float, $galacticLongitude: Float, $galacticLatitude: Float, $metadata: String, $isEnable: Boolean, $beginTime: Time, $endTime: Time) { stellarKnowns(page: $page, pageSize: $pageSize, sourceCatalog: $sourceCatalog, sourceObjectID: $sourceObjectID, name: $name, typeID: $typeID, period: $period, dispersionMeasure: $dispersionMeasure, raDeg: $raDeg, decDeg: $decDeg, galacticLongitude: $galacticLongitude, galacticLatitude: $galacticLatitude, metadata: $metadata, isEnable: $isEnable, beginTime: $beginTime, endTime: $endTime) { rows { id sourceCatalog sourceObjectID name typeID period dispersionMeasure raDeg decDeg galacticLongitude galacticLatitude metadata isEnable createDept createBy createTime updateBy updateTime } total } }',
      variables: { page: 2, pageSize: 10, typeID: '9223372036854775807', sourceCatalog: 'ATNF' }
    },
    {
      action: 'known:save',
      invoke: async () =>
        saveKnown({
          knownId: id,
          sourceCatalog: 'ATNF',
          sourceObjectId: 'J0000',
          name: 'Pulsar',
          typeId: id,
          raDeg: '12.5',
          decDeg: '-5.25',
          isEnable: true
        }),
      url: knownUrl,
      query: 'mutation($input: StellarKnownInput!) { saveStellarKnown(input: $input) }',
      variables: {
        input: {
          id: '9223372036854775807',
          sourceCatalog: 'ATNF',
          sourceObjectID: 'J0000',
          name: 'Pulsar',
          typeID: '9223372036854775807',
          raDeg: 12.5,
          decDeg: -5.25,
          isEnable: true
        }
      }
    },
    {
      action: 'known:modify',
      invoke: async () =>
        modifyKnown(id, {
          sourceCatalog: 'ATNF',
          sourceObjectId: 'J0000',
          name: 'Updated',
          typeId: id,
          raDeg: '0',
          decDeg: '-5.25',
          isEnable: true
        }),
      url: knownUrl,
      query: 'mutation($input: StellarKnownInput!) { modifyStellarKnown(input: $input) }',
      variables: {
        input: {
          id: '9223372036854775807',
          sourceCatalog: 'ATNF',
          sourceObjectID: 'J0000',
          name: 'Updated',
          typeID: '9223372036854775807',
          raDeg: 0,
          decDeg: -5.25,
          isEnable: true
        }
      }
    },
    {
      action: 'known:remove',
      invoke: async () => {
        return removeKnown(id);
      },
      url: knownUrl,
      query: 'mutation($ids: [ID!]!) { removeStellarKnowns(ids: $ids) }',
      variables: { ids: ['9223372036854775807'] }
    },
    {
      action: 'discovery:read',
      invoke: () => readDiscovery({ page: '2', pageSize: '10', statusId: id, discoveryStatus: 'confirmed_new' }),
      url: candidateUrl,
      query:
        'query($page: Int!, $pageSize: Int!, $statusId: ID, $name: String, $discoveryStatus: String) { stellarDiscoveries(page: $page, pageSize: $pageSize, statusId: $statusId, name: $name, discoveryStatus: $discoveryStatus) { rows { id statusId typeID name provisionalName period dispersionMeasure raDeg decDeg galacticLongitude galacticLatitude discoveryStatus remark createTime updateTime } total } }',
      variables: { page: 2, pageSize: 10, statusId: '9223372036854775807', discoveryStatus: 'confirmed_new' }
    },
    {
      action: 'discovery:modify',
      invoke: async () =>
        modifyDiscovery(id, {
          name: 'Updated',
          provisionalName: 'J0000',
          period: '0',
          discoveryStatus: 'confirmed_new',
          requestID: 'discovery-1'
        }),
      url: candidateUrl,
      query: 'mutation($input: StellarDiscoveryInput!) { modifyStellarDiscovery(input: $input) }',
      variables: {
        input: {
          id: '9223372036854775807',
          requestID: 'discovery-1',
          name: 'Updated',
          provisionalName: 'J0000',
          period: 0,
          discoveryStatus: 'confirmed_new'
        }
      }
    },
    {
      action: 'history:read',
      invoke: () => readHistory({ page: '2', pageSize: '10', statusId: id, action: 'review' }),
      url: candidateUrl,
      query:
        'query($page: Int!, $pageSize: Int!, $statusId: ID, $action: String) { stellarHistories(page: $page, pageSize: $pageSize, statusId: $statusId, action: $action) { rows { id statusId userId userName action beforeData afterData remark createTime } total } }',
      variables: { page: 2, pageSize: 10, statusId: '9223372036854775807', action: 'review' }
    }
  ];
  const calls: Array<{ url: string; body: { query: string; variables?: unknown } }> = [];
  const restore = setWebRuntime({
    request: {
      post: async (url: string, body: { query: string; variables?: unknown }) => {
        calls.push({ url, body: { ...body, query: body.query.replace(/\s+/g, ' ').trim() } });
        return {
          data: {
            stellarCandidates: { rows: [], total: 0 },
            stellarCandidateTypes: [],
            stellarCandidateMatches: { rows: [] },
            stellarTypes: { rows: [], total: 0 },
            stellarKnowns: { rows: [], total: 0 },
            stellarDiscoveries: { rows: [], total: 0 },
            stellarHistories: { rows: [], total: 0 }
          }
        } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    for (const item of baseline) {
      const start = calls.length;
      await item.invoke();
      expect(normalizeGraphQLWire(calls.slice(start)), item.action).toEqual(
        normalizeGraphQLWire([
          {
            url: item.url,
            body: {
              query: item.query.replace(/\s+/g, ' ').trim(),
              ...(item.variables === undefined ? {} : { variables: item.variables })
            }
          }
        ])
      );
    }
    expect(calls).toHaveLength(20);
  } finally {
    restore();
  }
});
