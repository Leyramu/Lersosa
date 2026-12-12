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

import { useKnownManagement } from '../src/features/known/hooks/useKnownManagement';
import { useDiscoveryManagement } from '../src/features/discovery/hooks/useDiscoveryManagement';
import { table } from '../src/features/known/model/resourceTable';
import type * as ReactModule from 'react';
import { afterEach, expect, test, vi } from 'vite-plus/test';
import { setWebRuntime } from '@lersosa/platform-web-runtime';

const state = vi.hoisted(() => ({ values: [] as unknown[], index: 0 }));
vi.mock('react', async (original) => ({
  ...(await original<typeof ReactModule>()),
  useState: <T>(initial: T) => [state.values[state.index++] ?? initial, vi.fn()],
  useCallback: <T>(fn: T) => fn,
  useMemo: <T>(fn: () => T) => fn(),
  useContext: () => ({}),
  useEffect: vi.fn()
}));
vi.mock('antd', () => ({ Modal: { confirm: vi.fn() }, message: { success: vi.fn() } }));
afterEach(() => {
  state.values = [];
  state.index = 0;
  vi.clearAllMocks();
});

test('the real catalog form submits exact type IDs and retains fractional coordinates and zeros', async () => {
  const id = '9223372036854775807',
    calls: Array<{ query: string; variables: Record<string, unknown> }> = [];
  state.values = [
    [],
    0,
    1,
    {},
    false,
    false,
    false,
    'edit',
    id,
    { typeId: id, period: '0.123456789', dispersionMeasure: '9.987654321', raDeg: '0', decDeg: '-29.987654321' },
    [],
    true
  ];
  const restore = setWebRuntime({
    request: {
      post: async (_url: string, body: unknown) => {
        calls.push(body as never);
        return { data: { stellarKnowns: { rows: [], total: 0 } } } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await useKnownManagement().submit();
    expect(calls).toHaveLength(2);
    expect(calls[0].variables.input).toMatchObject({
      id,
      typeID: id,
      period: 0.123456789,
      dispersionMeasure: 9.987654321,
      raDeg: 0,
      decDeg: -29.987654321
    });
    expect(calls[1].query).toContain('stellarKnowns(');
  } finally {
    restore();
  }
});

test('stellar resource states declare dictionary ownership for public tables and forms', async () => {
  const { table: candidate } = await import('../src/features/candidate/model/resourceTable');
  const { table: type } = await import('../src/features/type/model/resourceTable');
  const { table: discovery } = await import('../src/features/discovery/model/resourceTable');
  expect(table.columns.find((column) => column.name === 'is_enable')?.kind).toBe('bool');
  expect(type.columns.find((column) => column.name === 'is_enable')?.kind).toBe('bool');
  expect(candidate.columns.find((column) => column.name === 'reviewStatus')?.dict_type).toBe('stellar_review_status');
  expect(candidate.columns.find((column) => column.name === 'currentStage')?.dict_type).toBe('stellar_current_stage');
  expect(discovery.columns.find((column) => column.name === 'discovery_status')?.dict_type).toBe('stellar_discovery_status');
});

test('discovery editing keeps its primary key separate from the owning status command', async () => {
  const calls: Array<{ variables: Record<string, unknown> }> = [];
  state.values = [
    [
      {
        discoveryId: '301',
        statusId: '22'
      }
    ],
    1,
    1,
    {},
    false,
    false,
    true,
    'edit',
    '301',
    { remark: 'updated remark' },
    [],
    true
  ];
  const restore = setWebRuntime({
    request: {
      post: async (_url: string, body: unknown) => {
        calls.push(body as never);
        return { data: { modifyStellarDiscovery: true, stellarDiscoveries: { rows: [], total: 0 } } } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await useDiscoveryManagement().submit();
    expect(calls[0].variables.input).toMatchObject({ id: '22', remark: 'updated remark' });
    expect(calls[0].variables.input).not.toMatchObject({ id: '301' });
  } finally {
    restore();
  }
});
