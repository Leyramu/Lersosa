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

import { expect, test } from 'vite-plus/test';
import { configureStore } from '@reduxjs/toolkit';
import {createResourceState} from '../../src/resources/state/resourceState';

test('identical resource names in distinct owners keep pages, filters and loaded rows isolated', async () => {
  const one = createResourceState({ scope: 'system_user', readRows: async () => ({ rows: [{ id: 'one' }], total: 1 }), translate: (key) => key });
  const two = createResourceState({ scope: 'system_dept', readRows: async () => ({ rows: [{ id: 'two' }], total: 1 }), translate: (key) => key });
  const store = configureStore({ reducer: { system_user: one.reducer, system_dept: two.reducer } });
  store.dispatch(one.setFilters({ filters: { name: 'one' }, pageSize: 10 }));
  store.dispatch(one.setPage({ page: 3, pageSize: 10 }));
  await store.dispatch(one.loadRows({ pageSize: 10 }));
  expect(store.getState().system_user).toMatchObject({ page: 3, filters: { name: 'one' }, rows: [{ id: 'one' }] });
  expect(store.getState().system_dept).toMatchObject({ page: 1, filters: {}, rows: [] });
  await store.dispatch(two.loadRows({ pageSize: 10 }));
  expect(store.getState().system_dept.rows).toEqual([{ id: 'two' }]);
  expect(store.getState().system_user.rows).toEqual([{ id: 'one' }]);
});

test('older page result cannot replace newer result or error state', async () => {
  const replies: { resolve: (value: { rows: Record<string, unknown>[]; total: number }) => void; reject: (error: Error) => void }[] = [];
  const resource = createResourceState({
    scope: 'system_user',
    readRows: () => new Promise<{ rows: Record<string, unknown>[]; total: number }>((resolve, reject) => replies.push({ resolve, reject })),
    translate: (key) => key
  });
  const store = configureStore({ reducer: { system_user: resource.reducer } });
  const older = store.dispatch(resource.loadRows({ page: 1, pageSize: 10 }));
  const newer = store.dispatch(resource.loadRows({ page: 2, pageSize: 10 }));
  replies[1].resolve({ rows: [{ id: 'new' }], total: 501 });
  await newer;
  replies[0].resolve({ rows: [{ id: 'old' }], total: 1 });
  await older;
  expect(store.getState().system_user).toMatchObject({ rows: [{ id: 'new' }], total: 501, page: 2, loading: false, error: null });
  const staleError = store.dispatch(resource.loadRows({ page: 3, pageSize: 10 }));
  const current = store.dispatch(resource.loadRows({ page: 4, pageSize: 10 }));
  replies[3].resolve({ rows: [{ id: 'current' }], total: 501 });
  await current;
  replies[2].reject(new Error('stale error'));
  await staleError;
  expect(store.getState().system_user).toMatchObject({ rows: [{ id: 'current' }], page: 4, error: null });
});

test('an aggregate page replaces a pending detail request without allowing its late result', async () => {
  let resolve!: (value: { rows: Record<string, unknown>[]; total: number }) => void;
  const resource = createResourceState({
    scope: 'dictionary',
    readRows: () =>
      new Promise<{ rows: Record<string, unknown>[]; total: number }>((done) => {
        resolve = done;
      }),
    translate: (key) => key
  });
  const store = configureStore({ reducer: { dictionary: resource.reducer } });
  const pending = store.dispatch(resource.loadRows({ page: 4, pageSize: 10, filters: { dictType: 'old' } }));
  store.dispatch(resource.replacePage({ rows: [{ id: 'new' }], total: 501, page: 1, pageSize: 10, filters: { dictType: 'new' } }));
  resolve({ rows: [{ id: 'old' }], total: 1 });
  await pending;
  expect(store.getState().dictionary).toMatchObject({
    rows: [{ id: 'new' }],
    total: 501,
    page: 1,
    filters: { dictType: 'new' },
    loading: false,
    error: null
  });
});
