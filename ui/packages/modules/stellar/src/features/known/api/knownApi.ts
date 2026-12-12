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

import {graphqlRequest, normalizeRowsPage} from '@lersosa/platform-http';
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
  KnownApi1QueryDocument,
  KnownApi2QueryDocument,
  KnownApi3MutationDocument,
  KnownApi4MutationDocument,
  KnownApi5MutationDocument,
  KnownImportMutationDocument
} from './__generated__/knownApi.stellar_known.graphql';
import {generateSnowflakeIdString} from '@lersosa/platform-web-runtime/ids';
import {toApiRecord} from '@lersosa/platform-http/resource-records';
import {getWebRequest} from '@lersosa/platform-web-runtime';
import {createResourceCommands, createResourceReader} from '@lersosa/platform-http/resource-graphql';

const post = <T>(url: string, body: unknown): Promise<T> => getWebRequest().post(url, body);
const spec = {
  'idField': 'knownId',
  'endpoint': '/stellar/known/graphql',
  'detail': 'stellarKnown',
  'page': 'stellarKnowns',
  'selection':
    'id sourceCatalog sourceObjectID name typeID period dispersionMeasure raDeg decDeg galacticLongitude galacticLatitude metadata isEnable createDept createBy createTime updateBy updateTime',
  'args': {
    'page': 'Int!',
    'pageSize': 'Int!',
    'sourceCatalog': 'String',
    'sourceObjectID': 'String',
    'name': 'String',
    'typeID': 'ID',
    'period': 'Float',
    'dispersionMeasure': 'Float',
    'raDeg': 'Float',
    'decDeg': 'Float',
    'galacticLongitude': 'Float',
    'galacticLatitude': 'Float',
    'metadata': 'String',
    'isEnable': 'Boolean',
    'beginTime': 'Time',
    'endTime': 'Time'
  },
  'inputType': 'StellarKnownInput',
  'inputFields': {
    'id': 'ID',
    'sourceCatalog': 'String!',
    'sourceObjectID': 'String!',
    'name': 'String!',
    'typeID': 'ID',
    'period': 'Float',
    'dispersionMeasure': 'Float',
    'raDeg': 'Float!',
    'decDeg': 'Float!',
    'galacticLongitude': 'Float',
    'galacticLatitude': 'Float',
    'metadata': 'String',
    'isEnable': 'Boolean!',
    'createDept': 'ID',
    'createBy': 'ID',
    'updateBy': 'ID'
  },
  'save': 'saveStellarKnown',
  'modify': 'modifyStellarKnown',
  'remove': 'removeStellarKnowns',
  'maxPageSize': 100
};
const reader = createResourceReader({ ...spec, detail: spec.detail ?? '' }, post, {
  page: KnownApi1QueryDocument,
  get: KnownApi2QueryDocument
});
const commands = createResourceCommands({ ...spec, modify: spec.modify, remove: spec.remove }, post, {
  save: KnownApi3MutationDocument,
  modify: KnownApi4MutationDocument,
  remove: KnownApi5MutationDocument
});
export const knownApi = { page: reader.page, save: commands.save, modify: commands.modify, remove: commands.remove };

export async function readKnown(params: Record<string, string | number | boolean | undefined>) {
  return normalizeRowsPage(await knownApi.page(toApiRecord(params, { ids: ['knownId', 'typeId', 'createDept'] })));
}

export async function saveKnown(payload: Record<string, unknown>) {
  const record = toApiRecord(payload, { ids: ['knownId', 'typeId', 'createDept'] });
  if (!record.known_id) record.known_id = generateSnowflakeIdString();
  return (await knownApi.save<Record<string, unknown>>(record)).data ?? {};
}
export function removeKnown(id: string | number) {
  return knownApi.remove({ ids: [id] });
}

export async function modifyKnown(id: string | number, payload: Record<string, unknown>) {
  const record = toApiRecord(payload, { ids: ['knownId', 'typeId', 'createDept'] });
  if (id && !record['known_id']) record['known_id'] = id;
  return (await knownApi.modify<Record<string, unknown>>(record)).data ?? {};
}


export async function importKnowns(file: File): Promise<void> {
    await graphqlRequest(
        (url, body) => {
            const form = new FormData();
            form.append('operations', JSON.stringify(body));
            form.append('file', file, file.name);
            return getWebRequest().post(url, form, {headers: {'Content-Type': undefined}, timeout: 0});
        },
        '/stellar/known/graphql',
        KnownImportMutationDocument,
        {file: {originalName: file.name, fileSize: String(file.size)}}
    );
}

/* GraphQL /stellar/known/graphql
query KnownApi1Query($page: Int!, $pageSize: Int!, $sourceCatalog: String, $sourceObjectID: String, $name: String, $typeID: ID, $period: Float, $dispersionMeasure: Float, $raDeg: Float, $decDeg: Float, $galacticLongitude: Float, $galacticLatitude: Float, $metadata: String, $isEnable: Boolean, $beginTime: Time, $endTime: Time) {
  stellarKnowns(
    page: $page
    pageSize: $pageSize
    sourceCatalog: $sourceCatalog
    sourceObjectID: $sourceObjectID
    name: $name
    typeID: $typeID
    period: $period
    dispersionMeasure: $dispersionMeasure
    raDeg: $raDeg
    decDeg: $decDeg
    galacticLongitude: $galacticLongitude
    galacticLatitude: $galacticLatitude
    metadata: $metadata
    isEnable: $isEnable
    beginTime: $beginTime
    endTime: $endTime
  ) {
    rows {
      id
      sourceCatalog
      sourceObjectID
      name
      typeID
      period
      dispersionMeasure
      raDeg
      decDeg
      galacticLongitude
      galacticLatitude
      metadata
      isEnable
      createDept
      createBy
      createTime
      updateBy
      updateTime
    }
    total
  }
}

query KnownApi2Query($id: ID!) {
  stellarKnown(id: $id) {
    id
    sourceCatalog
    sourceObjectID
    name
    typeID
    period
    dispersionMeasure
    raDeg
    decDeg
    galacticLongitude
    galacticLatitude
    metadata
    isEnable
    createDept
    createBy
    createTime
    updateBy
    updateTime
  }
}

mutation KnownApi3Mutation($input: StellarKnownInput!) {
  saveStellarKnown(input: $input)
}

mutation KnownApi4Mutation($input: StellarKnownInput!) {
  modifyStellarKnown(input: $input)
}

mutation KnownApi5Mutation($ids: [ID!]!) {
  removeStellarKnowns(ids: $ids)
}

mutation KnownImportMutation($file: KnownImportFileInput!) {
  importKnownObjects(file: $file)
}
*/
