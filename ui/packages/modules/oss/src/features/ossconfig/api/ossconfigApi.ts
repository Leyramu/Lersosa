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

import {graphqlRequest} from '@lersosa/platform-http';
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
  OssconfigApi1QueryDocument,
  OssconfigApi2QueryDocument,
  OssconfigApi3MutationDocument,
  OssconfigApi4MutationDocument,
  OssconfigApi5MutationDocument,
  OssConfigImportMutationDocument
} from './__generated__/ossconfigApi.resource_ossconfig.graphql';
import {createResourceCommands, createResourceReader} from '@lersosa/platform-http/resource-graphql';
import {getWebRequest} from '@lersosa/platform-web-runtime';
import {normalizeResourceRecord} from '@lersosa/platform-http/resource-records';
import {generateSnowflakeIdString} from '@lersosa/platform-web-runtime/ids';

const readSpec = {
  'idField': 'ossConfigId',
  'endpoint': '/resource/ossconfig/graphql',
  'detail': 'ossConfig',
  'page': 'ossConfigs',
  'selection':
    'id configKey bucketName prefix endpoint domain region accessPolicy isHttps isDefault isEnable service remark createDept createBy createTime updateBy updateTime',
  'args': {
    'page': 'Int!',
    'pageSize': 'Int!',
    'configKey': 'String',
    'bucketName': 'String',
    'isEnable': 'Boolean',
    'service': 'String',
    'isDefault': 'Boolean'
  },
  'maxPageSize': 100,
  'detailSelection':
    'id configKey bucketName prefix endpoint domain region accessPolicy isHttps isDefault isEnable service remark createDept createBy createTime updateBy updateTime accessKey secretKey'
};
const spec = {
  'idField': 'ossConfigId',
  'endpoint': '/resource/ossconfig/graphql',
  'inputType': 'OssConfigInput',
  'inputFields': {
    'id': 'ID',
    'configKey': 'String!',
    'accessKey': 'String!',
    'secretKey': 'String!',
    'bucketName': 'String!',
    'prefix': 'String',
    'endpoint': 'String!',
    'domain': 'String',
    'region': 'String',
    'accessPolicy': 'String!',
    'isHttps': 'Boolean!',
    'isDefault': 'Boolean!',
    'isEnable': 'Boolean',
    'service': 'String!',
    'remark': 'String'
  },
  'save': 'saveOssConfig',
  'modify': 'modifyOssConfig',
  'remove': 'removeOssConfigs'
};
function reader() {
  return createResourceReader(readSpec, (url, body) => getWebRequest().post(url, body), {
    page: OssconfigApi1QueryDocument,
    get: OssconfigApi2QueryDocument
  });
}
function commands() {
  return createResourceCommands(spec, (url, body) => getWebRequest().post(url, body), {
    save: OssconfigApi3MutationDocument,
    modify: OssconfigApi4MutationDocument,
    remove: OssconfigApi5MutationDocument
  });
}
export async function readOssconfig(params: Record<string, string | number | undefined>) {
  const reply = await reader().page<{ rows: Record<string, unknown>[]; total: number }>(params);
  return { rows: reply.data?.rows ?? [], total: Number(reply.data?.total ?? 0) };
}
export async function removeOssconfig(id: string | number): Promise<void> {
  await commands().remove({
    ids: String(id)
      .split(',')
      .map((v) => v.trim())
      .filter(Boolean)
  });
}

const policy = { arrays: [], ids: ['ossConfigId'], enums: [] };
export async function getOssconfig(id: string | number) {
  return (await reader().get<Record<string, unknown>>(id)).data ?? {};
}
export async function saveOssconfig(payload: Record<string, unknown>): Promise<Record<string, unknown>> {
  const record = normalizeResourceRecord(payload, policy);
  if (!record.ossConfigId) record.ossConfigId = generateSnowflakeIdString();
  await commands().save(record);
  return {};
}
export async function modifyOssconfig(id: string | number, payload: Record<string, unknown>): Promise<Record<string, unknown>> {
  const record = normalizeResourceRecord(payload, policy);
  if (id && !record.ossConfigId) record.ossConfigId = id;
  await commands().modify(record);
  return {};
}


export async function importOssConfigs(file: File): Promise<void> {
    await graphqlRequest(
        (url, body) => {
            const form = new FormData();
            form.append('operations', JSON.stringify(body));
            form.append('file', file, file.name);
            return getWebRequest().post(url, form, {headers: {'Content-Type': undefined}, timeout: 0});
        },
        '/resource/ossconfig/graphql',
        OssConfigImportMutationDocument,
        {file: {originalName: file.name, fileSize: String(file.size)}}
    );
}

/* GraphQL /resource/ossconfig/graphql
query OssconfigApi1Query($page: Int!, $pageSize: Int!, $configKey: String, $bucketName: String, $isEnable: Boolean, $service: String, $isDefault: Boolean) {
  ossConfigs(
    page: $page
    pageSize: $pageSize
    configKey: $configKey
    bucketName: $bucketName
    isEnable: $isEnable
    service: $service
    isDefault: $isDefault
  ) {
    rows {
      id
      configKey
      bucketName
      prefix
      endpoint
      domain
      region
      accessPolicy
      isHttps
      isDefault
      isEnable
      service
      remark
      createDept
      createBy
      createTime
      updateBy
      updateTime
    }
    total
  }
}

query OssconfigApi2Query($id: ID!) {
  ossConfig(id: $id) {
    id
    configKey
    bucketName
    prefix
    endpoint
    domain
    region
    accessPolicy
    isHttps
    isDefault
    isEnable
    service
    remark
    createDept
    createBy
    createTime
    updateBy
    updateTime
    accessKey
    secretKey
  }
}

mutation OssconfigApi3Mutation($input: OssConfigInput!) {
  saveOssConfig(input: $input)
}

mutation OssconfigApi4Mutation($input: OssConfigInput!) {
  modifyOssConfig(input: $input)
}

mutation OssconfigApi5Mutation($ids: [ID!]!) {
  removeOssConfigs(ids: $ids)
}

mutation OssConfigImportMutation($file: OssConfigImportFileInput!) {
  importOssConfigs(file: $file)
}
*/
