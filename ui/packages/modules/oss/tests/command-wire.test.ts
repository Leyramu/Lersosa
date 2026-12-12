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
import { readOss, removeOss } from '../src/features/oss/api/ossApi';
import { getOssconfig, modifyOssconfig, readOssconfig, removeOssconfig, saveOssconfig } from '../src/features/ossconfig/api/ossconfigApi';

const actions = { removeOss, saveOssconfig, modifyOssconfig, removeOssconfig, getOssconfig };
const cases: Array<{ action: keyof typeof actions; args: unknown[]; url: string; body: unknown }> = [
  {
    action: 'removeOss',
    args: ['9223372036854775807, 9223372036854775806,'],
    url: '/resource/oss/graphql',
    body: { query: 'mutation($ids: [ID!]!) { removeOsses(ids: $ids) }', variables: { ids: ['9223372036854775807', '9223372036854775806'] } }
  },
  {
    action: 'saveOssconfig',
    args: [
      {
        ossConfigId: '9223372036854775807',
        configKey: 'primary',
        accessKey: 'test-access',
        secretKey: 'test-secret',
        bucketName: 'files',
        prefix: 'uploads/',
        endpoint: 'https://storage.example.test',
        domain: 'https://cdn.example.test',
        region: 'local',
        accessPolicy: 'private',
        isHttps: true,
        isDefault: false,
        isEnable: true,
        service: 's3',
        remark: 'Primary storage',
        createBy: '9223372036854775805'
      }
    ],
    url: '/resource/ossconfig/graphql',
    body: {
      query: 'mutation($input: OssConfigInput!) { saveOssConfig(input: $input) }',
      variables: {
        input: {
          id: '9223372036854775807',
          configKey: 'primary',
          accessKey: 'test-access',
          secretKey: 'test-secret',
          bucketName: 'files',
          prefix: 'uploads/',
          endpoint: 'https://storage.example.test',
          domain: 'https://cdn.example.test',
          region: 'local',
          accessPolicy: 'private',
          isHttps: true,
          isDefault: false,
          isEnable: true,
          service: 's3',
          remark: 'Primary storage'
        }
      }
    }
  },
  {
    action: 'modifyOssconfig',
    args: [
      '9223372036854775807',
      {
        configKey: 'updated',
        accessKey: 'test-access',
        secretKey: 'test-secret',
        bucketName: 'files',
        endpoint: 'https://storage.example.test',
        accessPolicy: 'private',
        isHttps: 'true',
        isDefault: '0',
        isEnable: false,
        service: 's3',
        remark: 'Updated storage'
      }
    ],
    url: '/resource/ossconfig/graphql',
    body: {
      query: 'mutation($input: OssConfigInput!) { modifyOssConfig(input: $input) }',
      variables: {
        input: {
          id: '9223372036854775807',
          configKey: 'updated',
          accessKey: 'test-access',
          secretKey: 'test-secret',
          bucketName: 'files',
          endpoint: 'https://storage.example.test',
          accessPolicy: 'private',
          isHttps: true,
          isDefault: false,
          isEnable: false,
          service: 's3',
          remark: 'Updated storage'
        }
      }
    }
  },
  {
    action: 'removeOssconfig',
    args: ['9223372036854775807, 9223372036854775806,'],
    url: '/resource/ossconfig/graphql',
    body: { query: 'mutation($ids: [ID!]!) { removeOssConfigs(ids: $ids) }', variables: { ids: ['9223372036854775807', '9223372036854775806'] } }
  },
  {
    action: 'getOssconfig',
    args: ['9223372036854775807'],
    url: '/resource/ossconfig/graphql',
    body: {
      query:
        'query($id: ID!) { ossConfig(id: $id) { id configKey bucketName prefix endpoint domain region accessPolicy isHttps isDefault isEnable service remark createDept createBy createTime updateBy updateTime accessKey secretKey } }',
      variables: { id: '9223372036854775807' }
    }
  }
];

for (const { action, args, url, body } of cases)
  test(`${action} preserves its single-request GraphQL wire and decimal IDs`, async () => {
    const calls: Array<{ url: string; body: unknown }> = [];
    const restore = setWebRuntime({
      request: {
        post: async (url: string, body?: unknown) => {
          calls.push({ url, body });
          return {
            data: {
              success: true,
              ossConfig: { id: '9223372036854775807', accessKey: 'test-access', secretKey: 'test-secret' }
            }
          } as never;
        }
      } as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      const result = await (actions[action] as (...args: unknown[]) => Promise<unknown>)(...args);
      expect(normalizeGraphQLWire(calls)).toEqual(normalizeGraphQLWire([{ url, body }]));
      if (action === 'getOssconfig') {
        expect(result).toEqual({
          ossConfigId: '9223372036854775807',
          accessKey: 'test-access',
          secretKey: 'test-secret'
        });
      }
    } finally {
      restore();
    }
  });

test.each([
  {
    feature: 'files',
    read: readOss,
    root: 'osses',
    idField: 'ossId',
    url: '/resource/oss/graphql',
    query:
      'query($page: Int!, $pageSize: Int!, $objectKey: String, $fileName: String, $originalName: String, $fileSuffix: String, $url: String, $contentType: String, $isEnable: Boolean, $service: String) { osses(page: $page, pageSize: $pageSize, objectKey: $objectKey, fileName: $fileName, originalName: $originalName, fileSuffix: $fileSuffix, url: $url, contentType: $contentType, isEnable: $isEnable, service: $service) { rows { id objectKey fileName originalName fileSuffix url fileSize contentType isEnable service createDept createBy createTime updateBy updateTime } total } }'
  },
  {
    feature: 'connections',
    read: readOssconfig,
    root: 'ossConfigs',
    idField: 'ossConfigId',
    url: '/resource/ossconfig/graphql',
    query:
      'query($page: Int!, $pageSize: Int!, $configKey: String, $bucketName: String, $isEnable: Boolean, $service: String, $isDefault: Boolean) { ossConfigs(page: $page, pageSize: $pageSize, configKey: $configKey, bucketName: $bucketName, isEnable: $isEnable, service: $service, isDefault: $isDefault) { rows { id configKey bucketName prefix endpoint domain region accessPolicy isHttps isDefault isEnable service remark createDept createBy createTime updateBy updateTime } total } }'
  }
])('$feature reads retain exact IDs, pagination and the single-request protocol', async ({ read, root, idField, url, query }) => {
  const calls: Array<{ url: string; body: unknown }> = [];
  const restore = setWebRuntime({
    request: {
      post: async (url: string, body?: unknown) => {
        calls.push({ url, body });
        return { data: { [root]: { rows: [{ id: '9223372036854775807' }], total: 21 } } } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    expect(await read({ page: 3, pageSize: 10 })).toEqual({
      rows: [{ [idField]: '9223372036854775807' }],
      total: 21
    });
    expect(normalizeGraphQLWire(calls)).toEqual(
      normalizeGraphQLWire([
        {
          url,
          body: { query, variables: { page: 3, pageSize: 10 } }
        }
      ])
    );
  } finally {
    restore();
  }
});
