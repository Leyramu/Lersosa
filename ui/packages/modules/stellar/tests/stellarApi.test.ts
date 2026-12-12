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

import assert from 'node:assert/strict';
import { expect, test } from 'vite-plus/test';
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { setWebRuntime } from '@lersosa/platform-web-runtime';
import { typeApi } from '../src/features/type/api/typeApi';
import { knownApi } from '../src/features/known/api/knownApi';
import { discoveryApi } from '../src/features/discovery/api/discoveryApi';
import { historyApi } from '../src/features/history/api/historyApi';

const domains = [
  { resource: 'type', idField: 'typeId', page: 'stellarTypes', detail: 'stellarType', endpoint: '/stellar/type/graphql' },
  { resource: 'known', idField: 'knownId', page: 'stellarKnowns', detail: 'stellarKnown', endpoint: '/stellar/known/graphql' }
];

test('active CRUD uses GraphQL and preserves exact IDs across every current domain', async () => {
  const id = '9223372036854775807';
  const calls: Array<{ url: string; body: { query: string; variables?: Record<string, unknown> } }> = [];
  let current = domains[0];
  const restore = setWebRuntime({
    request: {
      post: async (url: string, body?: unknown) => {
        const payload = body as { query: string; variables?: Record<string, unknown> };
        calls.push({ url, body: payload });
        return { data: { [current.page]: { rows: [{ id }], total: 1 }, [current.detail]: { id }, saved: true } } as never;
      },
      get: async () => {
        throw new Error('REST GET must be dormant');
      },
      put: async () => {
        throw new Error('REST PUT must be dormant');
      },
      delete: async () => {
        throw new Error('REST DELETE must be dormant');
      }
    },
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    for (const domain of domains) {
      current = domain;
      const first = calls.length;
      const api = domain.resource === 'type' ? typeApi : knownApi;
      const page = await api.page<{ rows: Record<string, unknown>[] }>({ page: 1, page_size: 10 });
      expect(page.data?.rows[0]?.[domain.idField]).toBe(id);
      const record = {
        [domain.idField]: id,
        user_name: 'admin',
        nick_name: 'Admin',
        isEnable: true,
        menu_type: 'DIRECTORY',
        visible: 'SHOW',
        role_depts: [id],
        role_menus: [id],
        role_ids: [id],
        post_ids: [id],
        user_id: id,
        package_id: id,
        info_id: id,
        status_id: id,
        type_id: id,
        file_size: '1024'
      };
      await api.save(record);
      await api.modify(record);
      await api.remove({ ids: [id] });
      expect(calls.slice(first).every(({ url }) => url === domain.endpoint)).toBe(true);
      const write = calls[calls.length - 2].body.variables;
      assert(write);
      expect((write.input as Record<string, unknown>).id).toBe(id);
      expect(calls[calls.length - 1].body.variables?.ids).toEqual([id]);
    }
    const output = process.env.LERSOSA_GQL_CONTRACTS_DIR;
    if (output) writeFileSync(join(output, 'Stellar.json'), JSON.stringify(calls));
  } finally {
    restore();
  }
});

test('candidate discovery/history use aggregate queries and reject independent writes', async () => {
  const calls: Array<{ url: string; body: { query: string; variables?: Record<string, unknown> } }> = [];
  const id = '9223372036854775807';
  const restore = setWebRuntime({
    request: {
      post: async (url: string, body?: unknown) => {
        calls.push({ url, body: body as never });
        return {
          data: {
            stellarDiscoveries: { rows: [{ id: '301', statusId: id }], total: 1 },
            stellarHistories: { rows: [{ id: '9', statusId: id }], total: 1 },
            modifyStellarDiscovery: true
          }
        } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    const discovery = await discoveryApi.page<{ rows: Record<string, unknown>[] }>({ status_id: id });
    const history = await historyApi.page<{ rows: Record<string, unknown>[] }>({ status_id: id, action: 'verify' });
    expect(discovery.data?.rows[0]?.statusId).toBe(id);
    expect(discovery.data?.rows[0]?.discoveryId).toBe('301');
    expect(history.data?.rows[0]?.historyId).toBe('9');
    await discoveryApi.modify({ status_id: id, name: 'Confirmed', requestID: 'edit-1' });
    expect(calls.every(({ url }) => url === '/stellar/candidate/graphql')).toBe(true);
    expect(calls[0]?.body.variables?.statusId).toBe(id);
    expect(calls[2]?.body.variables?.input).toMatchObject({ id, name: 'Confirmed', requestID: 'edit-1' });
    const count = calls.length;
    expect(Object.keys(discoveryApi).sort()).toEqual(['modify', 'page']);
    expect(Object.keys(historyApi)).toEqual(['page']);
    expect(calls).toHaveLength(count);
    const output = process.env.LERSOSA_GQL_CONTRACTS_DIR;
    if (output) writeFileSync(join(output, 'StellarCandidateRecords.json'), JSON.stringify(calls));
  } finally {
    restore();
  }
});
