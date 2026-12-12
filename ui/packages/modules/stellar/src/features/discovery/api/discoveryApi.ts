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

import { DiscoveryApi1QueryDocument, DiscoveryApi2MutationDocument } from './__generated__/discoveryApi.stellar_candidate.graphql';
import { graphqlRequest, normalizeRowsPage } from '@lersosa/platform-http';
import { scalarInputText, toApiRecord } from '@lersosa/platform-http/resource-records';
import { generateSnowflakeIdString } from '@lersosa/platform-web-runtime/ids';
import { getWebRequest } from '@lersosa/platform-web-runtime';
import { type ApiReply, createResourceReader } from '@lersosa/platform-http/resource-graphql';

const post = <T>(url: string, body: unknown): Promise<T> => getWebRequest().post(url, body);
const spec = {
  'idField': 'discoveryId',
  'endpoint': '/stellar/candidate/graphql',
  'detail': null,
  'page': 'stellarDiscoveries',
  'selection':
    'id statusId typeID name provisionalName period dispersionMeasure raDeg decDeg galacticLongitude galacticLatitude discoveryStatus remark createTime updateTime',
  'args': {
    'page': 'Int!',
    'pageSize': 'Int!',
    'statusId': 'ID',
    'name': 'String',
    'discoveryStatus': 'String'
  },
  'inputType': 'StellarDiscoveryInput',
  'inputFields': {
    'id': 'ID!',
    'requestID': 'String!',
    'name': 'String',
    'provisionalName': 'String',
    'period': 'Float',
    'dispersionMeasure': 'Float',
    'raDeg': 'Float',
    'decDeg': 'Float',
    'galacticLongitude': 'Float',
    'galacticLatitude': 'Float',
    'discoveryStatus': 'String',
    'remark': 'String'
  },
  'save': null,
  'modify': 'modifyStellarDiscovery',
  'remove': null,
  'maxPageSize': 100
};
const reader = createResourceReader({ ...spec, detail: spec.detail ?? '' }, post, { page: DiscoveryApi1QueryDocument });
export const discoveryApi = {
  page: reader.page,
  async modify<T>(record: Record<string, unknown>): Promise<ApiReply<T>> {
    const source: Record<string, unknown> = {
      ...Object.fromEntries(Object.entries(record).map(([key, value]) => [key.replace(/_([a-z])/g, (_, char: string) => char.toUpperCase()), value])),
      requestID: record.requestID ?? record.request_id ?? generateSnowflakeIdString()
    };
    const input: Record<string, unknown> = {};
    for (const [key, type] of Object.entries(spec.inputFields)) {
      const field = key.replace(/ID$/, 'Id');
      let value = source[key] ?? source[field];
      if (key === 'id') value = source.statusId ?? source.status_id ?? source.id;
      if (value === undefined || value === null || (value === '' && !type.startsWith('String'))) continue;
      const text = scalarInputText(value);
      input[key] = type.startsWith('Float') ? Number(text) : text;
    }
    await graphqlRequest(post, spec.endpoint, DiscoveryApi2MutationDocument, { input });
    return { data: {} as T };
  }
};

export async function readDiscovery(params: Record<string, string | number | undefined>) {
  return normalizeRowsPage(await discoveryApi.page(toApiRecord(params, { ids: ['statusId', 'typeId', 'knownId', 'tenantId', 'createDept'] })));
}

export async function modifyDiscovery(id: string | number, payload: Record<string, unknown>) {
  const record = toApiRecord(payload, { ids: ['statusId', 'typeId', 'knownId', 'tenantId', 'createDept'] });
  if (id && !record['status_id']) record['status_id'] = id;
  return (await discoveryApi.modify<Record<string, unknown>>(record)).data ?? {};
}

/* GraphQL /stellar/candidate/graphql
query DiscoveryApi1Query($page: Int!, $pageSize: Int!, $statusId: ID, $name: String, $discoveryStatus: String) {
  stellarDiscoveries(
    page: $page
    pageSize: $pageSize
    statusId: $statusId
    name: $name
    discoveryStatus: $discoveryStatus
  ) {
    rows {
      id
      statusId
      typeID
      name
      provisionalName
      period
      dispersionMeasure
      raDeg
      decDeg
      galacticLongitude
      galacticLatitude
      discoveryStatus
      remark
      createTime
      updateTime
    }
    total
  }
}

mutation DiscoveryApi2Mutation($input: StellarDiscoveryInput!) {
  modifyStellarDiscovery(input: $input)
}
*/
