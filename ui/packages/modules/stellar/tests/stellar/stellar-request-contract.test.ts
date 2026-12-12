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

import { describe, expect, test } from 'vite-plus/test';
import { setWebRuntime } from '@lersosa/platform-web-runtime';

import { modifyType, readType, removeType, saveType } from '../../src/features/type/api/typeApi';
import { modifyDiscovery } from '../../src/features/discovery/api/discoveryApi';

describe('stellar BFF request contract', () => {
  test('encodes pagination and filters with GraphQL field names', async () => {
    let sent: unknown;
    const restore = setWebRuntime({
      request: {
        post: async (_url: string, payload?: unknown) => {
          sent = payload;
          return { data: { stellarTypes: { rows: [], total: 0 } } } as never;
        }
      } as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      await readType({ page: 2, pageSize: 10, typeCode: 'pulsar' });
      expect(sent).toMatchObject({ query: expect.stringContaining('stellarTypes('), variables: { page: 2, pageSize: 10, typeCode: 'pulsar' } });
    } finally {
      restore();
    }
  });

  test('encodes mutation fields with GraphQL field names', async () => {
    let sent: unknown;
    const restore = setWebRuntime({
      request: {
        post: async (_url: string, payload?: unknown) => {
          sent = payload;
          return { data: {} } as never;
        }
      } as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      await saveType({ typeCode: 'audit', typeName: 'Audit' });
      expect(sent).toMatchObject({
        query: expect.stringContaining('saveStellarType('),
        variables: { input: { typeCode: 'audit', typeName: 'Audit' } }
      });
    } finally {
      restore();
    }
  });

  test('preserves a large int64 identifier when removing a record', async () => {
    let sent: unknown;
    const restore = setWebRuntime({
      request: {
        post: async (_url: string, payload?: unknown) => {
          sent = payload;
          return { data: { removeStellarTypes: true } } as never;
        }
      } as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      await removeType('2100437977727770601');
      expect(sent).toMatchObject({ variables: { ids: ['2100437977727770601'] } });
    } finally {
      restore();
    }
  });

  test('preserves a large int64 identifier when modifying a record', async () => {
    let sent: unknown;
    const restore = setWebRuntime({
      request: {
        post: async (_url: string, payload?: unknown) => {
          sent = payload;
          return { data: {} } as never;
        }
      } as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      await modifyType('2100437977727770601', { typeName: 'Updated' });
      expect(sent).toMatchObject({ variables: { input: { id: '2100437977727770601', typeName: 'Updated' } } });
    } finally {
      restore();
    }
  });
});

test('preserves the caller request ID and optional zeros for discovery edits', async () => {
  let sent: unknown;
  const requestID = '9223372036854775807';
  const restore = setWebRuntime({
    request: {
      post: async (_url: string, payload?: unknown) => {
        sent = payload;
        return { data: { modifyStellarDiscovery: true } } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await modifyDiscovery('2100437977727770601', { requestID, period: 0, remark: '' });
    expect(sent).toMatchObject({
      variables: {
        input: {
          id: '2100437977727770601',
          requestID,
          period: 0,
          remark: ''
        }
      }
    });
    expect((sent as { variables: { input: Record<string, unknown> } }).variables.input.name).toBeUndefined();
  } finally {
    restore();
  }
});
