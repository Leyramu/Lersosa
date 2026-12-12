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
  TypeApi1QueryDocument,
  TypeApi2QueryDocument,
  TypeApi3MutationDocument,
  TypeApi4MutationDocument,
  TypeApi5MutationDocument,
  TypeImportMutationDocument
} from './__generated__/typeApi.stellar_type.graphql';
import {toApiRecord} from '@lersosa/platform-http/resource-records';
import {getWebRequest} from '@lersosa/platform-web-runtime';
import {createResourceCommands, createResourceReader} from '@lersosa/platform-http/resource-graphql';

const post = <T>(url: string, body: unknown): Promise<T> => getWebRequest().post(url, body);
const spec = {
  'idField': 'typeId',
  'endpoint': '/stellar/type/graphql',
  'detail': 'stellarType',
  'page': 'stellarTypes',
  'selection': 'id typeCode typeName description color sort isEnable createDept createBy createTime updateBy updateTime',
  'args': {
    'page': 'Int!',
    'pageSize': 'Int!',
    'typeCode': 'String',
    'typeName': 'String',
    'description': 'String',
    'color': 'String',
    'sort': 'Int',
    'isEnable': 'Boolean',
    'beginTime': 'Time',
    'endTime': 'Time'
  },
  'inputType': 'StellarTypeInput',
  'inputFields': {
    'id': 'ID',
    'typeCode': 'String!',
    'typeName': 'String!',
    'description': 'String',
    'color': 'String',
    'sort': 'Int!',
    'isEnable': 'Boolean!',
    'createDept': 'ID',
    'createBy': 'ID',
    'updateBy': 'ID'
  },
  'save': 'saveStellarType',
  'modify': 'modifyStellarType',
  'remove': 'removeStellarTypes',
  'maxPageSize': 100
};
const reader = createResourceReader({ ...spec, detail: spec.detail ?? '' }, post, {
  page: TypeApi1QueryDocument,
  get: TypeApi2QueryDocument
});
const commands = createResourceCommands({ ...spec, modify: spec.modify, remove: spec.remove }, post, {
  save: TypeApi3MutationDocument,
  modify: TypeApi4MutationDocument,
  remove: TypeApi5MutationDocument
});
export const typeApi = { page: reader.page, save: commands.save, modify: commands.modify, remove: commands.remove };

export async function readType(params: Record<string, string | number | boolean | undefined>) {
  return normalizeRowsPage(await typeApi.page(toApiRecord(params, { ids: ['typeId', 'createDept'] })));
}

export async function saveType(payload: Record<string, unknown>) {
  const record = toApiRecord(payload, { ids: ['typeId', 'createDept'] });

  return (await typeApi.save<Record<string, unknown>>(record)).data ?? {};
}
export function removeType(id: string | number) {
  return typeApi.remove({ ids: [id] });
}

export async function modifyType(id: string | number, payload: Record<string, unknown>) {
  const record = toApiRecord(payload, { ids: ['typeId', 'createDept'] });
  if (id && !record['type_id']) record['type_id'] = id;
  return (await typeApi.modify<Record<string, unknown>>(record)).data ?? {};
}


export async function importTypes(file: File): Promise<void> {
    await graphqlRequest(
        (url, body) => {
            const form = new FormData();
            form.append('operations', JSON.stringify(body));
            form.append('file', file, file.name);
            return getWebRequest().post(url, form, {headers: {'Content-Type': undefined}, timeout: 0});
        },
        '/stellar/type/graphql',
        TypeImportMutationDocument,
        {file: {originalName: file.name, fileSize: String(file.size)}}
    );
}

/* GraphQL /stellar/type/graphql
query TypeApi1Query($page: Int!, $pageSize: Int!, $typeCode: String, $typeName: String, $description: String, $color: String, $sort: Int, $isEnable: Boolean, $beginTime: Time, $endTime: Time) {
  stellarTypes(
    page: $page
    pageSize: $pageSize
    typeCode: $typeCode
    typeName: $typeName
    description: $description
    color: $color
    sort: $sort
    isEnable: $isEnable
    beginTime: $beginTime
    endTime: $endTime
  ) {
    rows {
      id
      typeCode
      typeName
      description
      color
      sort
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

query TypeApi2Query($id: ID!) {
  stellarType(id: $id) {
    id
    typeCode
    typeName
    description
    color
    sort
    isEnable
    createDept
    createBy
    createTime
    updateBy
    updateTime
  }
}

mutation TypeApi3Mutation($input: StellarTypeInput!) {
  saveStellarType(input: $input)
}

mutation TypeApi4Mutation($input: StellarTypeInput!) {
  modifyStellarType(input: $input)
}

mutation TypeApi5Mutation($ids: [ID!]!) {
  removeStellarTypes(ids: $ids)
}

mutation TypeImportMutation($file: TypeImportFileInput!) {
  importStellarTypes(file: $file)
}
*/
