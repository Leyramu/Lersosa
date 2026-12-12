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
  OssApi1QueryDocument,
  OssApi2QueryDocument,
  OssApi3MutationDocument,
  OssApi4MutationDocument
} from './__generated__/ossApi.resource_oss.graphql';
import { createResourceCommands, createResourceReader } from '@lersosa/platform-http/resource-graphql';
import { getWebRequest } from '@lersosa/platform-web-runtime';

const readSpec = {
  'idField': 'ossId',
  'endpoint': '/resource/oss/graphql',
  'detail': 'oss',
  'page': 'osses',
  'selection':
    'id objectKey fileName originalName fileSuffix url fileSize contentType isEnable service createDept createBy createTime updateBy updateTime',
  'args': {
    'page': 'Int!',
    'pageSize': 'Int!',
    'objectKey': 'String',
    'fileName': 'String',
    'originalName': 'String',
    'fileSuffix': 'String',
    'url': 'String',
    'contentType': 'String',
    'isEnable': 'Boolean',
    'service': 'String'
  },
  'maxPageSize': 100
};
const spec = {
  'idField': 'ossId',
  'endpoint': '/resource/oss/graphql',
  'inputType': 'OssModifyInput',
  'inputFields': {
    'id': 'ID!',
    'fileName': 'String!',
    'originalName': 'String!',
    'fileSuffix': 'String!',
    'url': 'String!',
    'fileSize': 'String!',
    'contentType': 'String',
    'isEnable': 'Boolean',
    'service': 'String!'
  },
  'save': null,
  'modify': 'modifyOss',
  'remove': 'removeOsses'
};
function reader() {
  return createResourceReader(readSpec, (url, body) => getWebRequest().post(url, body), {
    page: OssApi1QueryDocument,
    get: OssApi2QueryDocument
  });
}
function commands() {
  return createResourceCommands(spec, (url, body) => getWebRequest().post(url, body), {
    modify: OssApi3MutationDocument,
    remove: OssApi4MutationDocument
  });
}
export async function readOss(params: Record<string, string | number | undefined>) {
  const reply = await reader().page<{ rows: Record<string, unknown>[]; total: number }>(params);
  return { rows: reply.data?.rows ?? [], total: Number(reply.data?.total ?? 0) };
}
export async function removeOss(id: string | number): Promise<void> {
  await commands().remove({
    ids: String(id)
      .split(',')
      .map((v) => v.trim())
      .filter(Boolean)
  });
}

/* GraphQL /resource/oss/graphql
query OssApi1Query($page: Int!, $pageSize: Int!, $objectKey: String, $fileName: String, $originalName: String, $fileSuffix: String, $url: String, $contentType: String, $isEnable: Boolean, $service: String) {
  osses(
    page: $page
    pageSize: $pageSize
    objectKey: $objectKey
    fileName: $fileName
    originalName: $originalName
    fileSuffix: $fileSuffix
    url: $url
    contentType: $contentType
    isEnable: $isEnable
    service: $service
  ) {
    rows {
      id
      objectKey
      fileName
      originalName
      fileSuffix
      url
      fileSize
      contentType
      isEnable
      service
      createDept
      createBy
      createTime
      updateBy
      updateTime
    }
    total
  }
}

query OssApi2Query($id: ID!) {
  oss(id: $id) {
    id
    objectKey
    fileName
    originalName
    fileSuffix
    url
    fileSize
    contentType
    isEnable
    service
    createDept
    createBy
    createTime
    updateBy
    updateTime
  }
}

mutation OssApi3Mutation($input: OssModifyInput!) {
  modifyOss(input: $input)
}

mutation OssApi4Mutation($ids: [ID!]!) {
  removeOsses(ids: $ids)
}
*/
