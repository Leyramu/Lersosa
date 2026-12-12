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

import type * as ReactModule from 'react';
import { afterEach, describe, expect, test, vi } from 'vite-plus/test';
import { normalizeNullablePage } from '@lersosa/platform-http';
import { setWebRuntime } from '@lersosa/platform-web-runtime';
import { useCandidateQueueManagement } from '../../src/features/candidate/hooks/useCandidateQueueManagement';

describe('stellar workflow service', () => {
  test('normalizes a backend null row collection to an empty page', () => {
    const result = normalizeNullablePage({ rows: null, total: 0 } as never);

    expect(result).toEqual({ rows: [], total: 0 });
  });
});

const state = vi.hoisted(() => ({ review: 'candidate', type: '' }));
const feedback = vi.hoisted(() => ({
  success: vi.fn(),
  warning: vi.fn(),
  confirm: vi.fn<(options: { title: string; onOk: () => Promise<void> }) => void>()
}));
vi.mock('react', async (original) => ({
  ...(await original<typeof ReactModule>()),
  useState: <T>(initial: T) => [initial === 'candidate' ? state.review : initial === '' ? state.type : initial, vi.fn()],
  useRef: <T>(initial: T) => ({ current: initial }),
  useCallback: <T>(callback: T) => callback,
  useMemo: <T>(factory: () => T) => factory(),
  useEffect: vi.fn()
}));
vi.mock('antd', () => ({ message: feedback, Modal: { confirm: feedback.confirm } }));

afterEach(() => {
  state.review = 'candidate';
  state.type = '';
  vi.clearAllMocks();
});
test.each([
  ['filter', 'candidate', { onlyUnknown: true, reviewStatus: 'pending' }],
  ['screen', 'candidate', { onlyCandidate: true, reviewStatus: 'reviewing' }],
  ['screen', 'noise', { onlyNoise: true, reviewStatus: 'reviewing' }]
] as const)('public image gallery preserves %s %s sampling policy', async (mode, review, flags) => {
  state.review = review;
  const calls: Array<{ variables: Record<string, unknown> }> = [];
  const restore = setWebRuntime({
    request: {
      post: async (_url: string, payload: unknown) => {
        calls.push(payload as never);
        return { data: { stellarCandidates: { rows: [], total: 0, types: [] } } };
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await useCandidateQueueManagement(mode).loadRows(3);
    expect(calls).toHaveLength(1);
    expect(calls[0]?.variables).toEqual({ ...flags, currentStage: 'screening', randomize: true, page: 1, pageSize: 24, includeTypes: true });
  } finally {
    restore();
  }
});

function workflowRuntime() {
  const calls: Array<{ query: string; variables: Record<string, unknown> }> = [];
  const restore = setWebRuntime({
    request: {
      post: async (_url: string, payload: unknown) => {
        calls.push(payload as never);
        return {
          data: {
            stellarCandidates: { rows: [], total: 0 },
            stellarCandidateMatches: { rows: [] },
            markStellarScreening: true,
            markStellarReview: true,
            verifyStellarFinal: true,
            generateStellarMatches: true
          }
        };
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  return { calls, restore };
}

test.each(['left', 'right'] as const)('public row action retains screening direction %s and exact identifiers', async (direction) => {
  const { calls, restore } = workflowRuntime();
  try {
    await useCandidateQueueManagement('filter').mark({ id: '9223372036854775807' }, direction);
    expect(calls).toHaveLength(2);
    expect(calls[0]?.variables).toMatchObject({ id: '9223372036854775807', direction, requestID: expect.any(String) });
    expect(calls[1]?.variables).toMatchObject({ onlyUnknown: true, page: 1, pageSize: 24 });
  } finally {
    restore();
  }
});

test('review cannot change a type until one is selected', async () => {
  const { calls, restore } = workflowRuntime();
  try {
    await useCandidateQueueManagement('screen').mark({ id: '42' }, 'left');
    expect(calls).toEqual([]);
    expect(feedback.warning).toHaveBeenCalledWith('stellar.candidate.selectReviewType');
  } finally {
    restore();
  }
});

test.each([
  ['left', 'pulsar', false],
  ['right', '', true]
] as const)('public review row action preserves %s type policy', async (direction, type, known) => {
  state.type = type;
  const { calls, restore } = workflowRuntime();
  try {
    await useCandidateQueueManagement('screen').mark({ id: '42' }, direction);
    expect(calls[0]?.variables).toMatchObject({ id: '42', typeCode: type, known });
    expect(calls[1]?.variables).toMatchObject({ onlyCandidate: true, reviewStatus: 'reviewing' });
  } finally {
    restore();
  }
});

test.each(['confirmed_known', 'confirmed_new', 'rejected'] as const)('verification %s still requires confirmation', async (reviewStatus) => {
  const { calls, restore } = workflowRuntime();
  try {
    useCandidateQueueManagement('verify').submit({ id: '9223372036854775807' }, reviewStatus);
    expect(calls).toEqual([]);
    const confirmation = feedback.confirm.mock.calls[0]?.[0];
    if (!confirmation) throw new Error('Missing verification confirmation');
    await confirmation.onOk();
    expect(calls[0]?.variables).toMatchObject({ id: '9223372036854775807', reviewStatus });
    expect(calls[1]?.variables).toMatchObject({ verifyQueue: true });
  } finally {
    restore();
  }
});

test('public match action generates and reads results before refreshing its queue', async () => {
  const { calls, restore } = workflowRuntime();
  try {
    await useCandidateQueueManagement('match').generate({ id: '42' });
    expect(calls).toHaveLength(3);
    expect(calls[0]?.query).toContain('generateStellarMatches');
    expect(calls[0]?.variables).toMatchObject({ id: '42', limit: 5 });
    expect(calls[1]?.query).toContain('stellarCandidateMatches');
    expect(calls[2]?.variables).toMatchObject({ matchQueue: true });
  } finally {
    restore();
  }
});

test('public search passes name filters without replacing the workflow queue restriction', async () => {
  const { calls, restore } = workflowRuntime();
  try {
    const queue = useCandidateQueueManagement('match');
    queue.setFilters({ name: 'PSR' });
    await queue.loadRows(3);
    expect(calls[0]?.variables).toEqual({ name: 'PSR', matchQueue: true, page: 3, pageSize: 10, includeTypes: false });
    expect(queue.tableColumns.map((column) => column.name)).not.toContain('url');
    expect(queue.queryColumns.map((column) => column.name)).toEqual(['name']);
    expect(queue.matchColumns).toHaveLength(7);
  } finally {
    restore();
  }
});
test.each(['match', 'verify'] as const)('parameterized queue preserves %s query policy', async (mode) => {
  const calls: Array<{ variables: Record<string, unknown> }> = [];
  const restore = setWebRuntime({
    request: {
      post: async (_url: string, payload: unknown) => {
        calls.push(payload as never);
        return { data: { stellarCandidates: { rows: [], total: 0 } } };
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await useCandidateQueueManagement(mode).loadRows(3);
    expect(calls).toHaveLength(1);
    expect(calls[0]?.variables).toEqual({
      [mode === 'match' ? 'matchQueue' : 'verifyQueue']: true,
      page: 3,
      pageSize: 10,
      includeTypes: false
    });
  } finally {
    restore();
  }
});
