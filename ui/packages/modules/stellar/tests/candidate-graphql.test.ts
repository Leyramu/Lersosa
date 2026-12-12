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
/// <reference types="node" />
import { describe, expect, test } from 'vite-plus/test';
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';

import { setWebRuntime } from '@lersosa/platform-web-runtime';
import {
  createStellarData,
  listStellarTypes,
  markStellarReview,
  markStellarScreening,
  matchStellar,
  modifyStellarData,
  pageStellarData,
  queryStellarData,
  removeStellarData,
  verifyStellarFinal
} from '../src/features/candidate/api/candidateApi';
import { toApiRecord as encodeApiRecord } from '@lersosa/platform-http/resource-records';
import { discoveryApi } from '../src/features/discovery/api/discoveryApi';

const toApiRecord = (record: Record<string, unknown>) =>
  encodeApiRecord(record, { ids: ['typeId', 'knownId', 'statusId', 'historyId', 'tenantId', 'userId', 'createDept', 'createBy', 'updateBy'] });

test('malformed mutation identifiers and text inputs are rejected before transport', async () => {
  expect(() => toApiRecord({ requestID: {} })).toThrow(TypeError);
  await expect(markStellarScreening({ id: '42', requestID: {}, direction: 'positive' })).rejects.toThrow(TypeError);
  await expect(discoveryApi.modify({ id: {}, name: 'Candidate' })).rejects.toThrow(TypeError);
});

describe('stellar candidate API', () => {
  test('gallery requests candidates and usable types in one query', async () => {
    const calls: Array<{ url: string; body: { query: string } }> = [];
    const types = [{ typeId: '9223372036854775806', typeCode: 'known', typeName: 'Known', isEnable: true }];
    const restore = setWebRuntime({
      request: {
        post: async (url: string, body: unknown) => {
          calls.push({ url, body: body as never });
          return { data: { stellarCandidates: { rows: [], total: 501, types } } };
        }
      } as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      const result = await queryStellarData({ page: 1, pageSize: 24, includeTypes: true, onlyUnknown: true, randomize: true });
      expect(calls).toHaveLength(1);
      expect(normalizeGraphQLWire(calls[0]?.body).query).toContain('types{');
      expect(result).toMatchObject({ total: 501, types });
    } finally {
      restore();
    }
  });
  test('uses the candidate GraphQL view and sends IDs as strings', async () => {
    const calls: Array<{ url: string; payload?: unknown }> = [];
    const restore = setWebRuntime({
      request: {
        post: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ url, payload });
          return {
            data: { stellarCandidates: { rows: [{ id: '9223372036854775807', name: 'Candidate A' }], total: 1 }, markStellarScreening: true }
          } as T;
        },
        get: async <T = unknown>(): Promise<T> => ({}) as T,
        put: async <T = unknown>(): Promise<T> => ({}) as T,
        delete: async <T = unknown>(): Promise<T> => ({}) as T
      },
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      const page = await pageStellarData({ page: 1, pageSize: 10 });
      await markStellarScreening({ id: '9223372036854775807', direction: 'right' });
      expect(page.data?.rows[0]?.id).toBe('9223372036854775807');
      expect(normalizeGraphQLWire(calls.map((call) => call.url))).toEqual(
        normalizeGraphQLWire(['/stellar/candidate/graphql', '/stellar/candidate/graphql'])
      );
      expect(normalizeGraphQLWire(calls[1]?.payload)).toMatchObject(
        normalizeGraphQLWire({ variables: { id: '9223372036854775807', requestID: expect.any(String) } })
      );
    } finally {
      restore();
    }
  });

  test('uploads files through the candidate domain', async () => {
    const calls: Array<{ url: string; payload: unknown }> = [];
    const restore = setWebRuntime({
      request: {
        post: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ url, payload });
          return { data: { saveStellarCandidate: true } } as T;
        },
        get: async <T = unknown>(): Promise<T> => ({}) as T,
        put: async <T = unknown>(): Promise<T> => ({}) as T,
        delete: async <T = unknown>(): Promise<T> => ({}) as T
      },
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      await createStellarData({ name: 'Candidate A', file: new File(['image'], 'candidate.png', { type: 'image/png' }) });
      expect(normalizeGraphQLWire(calls.map(({ url }) => url))).toEqual(normalizeGraphQLWire(['/stellar/candidate/graphql']));
      const payload = calls[0]?.payload as FormData;
      expect(payload).toBeInstanceOf(FormData);
      expect([...payload.keys()]).toEqual(['operations', 'file']);
      const serialized = payload.get('operations');
      if (typeof serialized !== 'string') throw new TypeError('Expected GraphQL operations text');
      const operations = JSON.parse(serialized);
      expect(normalizeGraphQLWire(operations).query).toContain('saveStellarCandidate');
      expect(operations.variables.metadata).toMatchObject({ name: 'Candidate A', originalName: 'candidate.png', fileSize: 5 });
      expect((payload.get('file') as File).name).toBe('candidate.png');
    } finally {
      restore();
    }
  });

  test('maps candidate edits and final review to GraphQL input fields', async () => {
    const calls: Array<{ url: string; payload?: unknown }> = [];
    const restore = setWebRuntime({
      request: {
        post: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ url, payload });
          return { data: { modifyStellarCandidate: true, verifyStellarFinal: true } } as T;
        },
        get: async <T = unknown>(): Promise<T> => ({}) as T,
        put: async <T = unknown>(): Promise<T> => ({}) as T,
        delete: async <T = unknown>(): Promise<T> => ({}) as T
      },
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      await modifyStellarData({ id: '9223372036854775807', name: 'Updated' });
      await verifyStellarFinal({ id: '9223372036854775807', reviewStatus: 'confirmed_new' });
      expect(normalizeGraphQLWire(calls.map(({ url }) => url))).toEqual(
        normalizeGraphQLWire(['/stellar/candidate/graphql', '/stellar/candidate/graphql'])
      );
      expect(normalizeGraphQLWire(calls[0]?.payload)).toMatchObject(
        normalizeGraphQLWire({
          variables: { input: { id: '9223372036854775807', name: 'Updated', requestID: expect.any(String) } }
        })
      );
      expect(normalizeGraphQLWire(calls[1]?.payload)).toMatchObject(
        normalizeGraphQLWire({
          variables: { id: '9223372036854775807', requestID: expect.any(String), reviewStatus: 'confirmed_new' }
        })
      );
    } finally {
      restore();
    }
  });
});

test('captures the aggregate contract and separates matching writes from reads', async () => {
  const calls: Array<{ url: string; body: { query: string; variables?: Record<string, unknown> } }> = [];
  const id = '9223372036854775807';
  const restore = setWebRuntime({
    request: {
      post: async (url: string, payload?: unknown) => {
        const operations = payload instanceof FormData ? payload.get('operations') : undefined;
        if (payload instanceof FormData && typeof operations !== 'string') throw new TypeError('Expected GraphQL operations text');
        const body = typeof operations === 'string' ? JSON.parse(operations) : payload;
        calls.push({ url, body: body as never });
        return {
          data: {
            stellarCandidates: { rows: [], total: 0 },
            stellarCandidateTypes: [],
            generateStellarMatches: true,
            stellarCandidateMatches: { rows: [{ matchId: '19', knownId: id }] },
            saveStellarCandidate: true,
            markStellarScreening: true,
            markStellarReview: true,
            modifyStellarCandidate: true,
            verifyStellarFinal: true,
            removeStellarCandidates: true
          }
        } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await pageStellarData({ page: 1, pageSize: 10, onlyUnknown: true });
    await listStellarTypes();
    await createStellarData({ name: 'A', period: 0, file: new File(['image'], 'a.png') });
    await modifyStellarData({ id, name: 'A', period: 0, requestID: 'edit-1' });
    await markStellarScreening({ id, direction: 'right', requestID: 'screen-1' });
    await markStellarScreening({ id, direction: 'right', requestID: 'screen-1' });
    expect(calls[calls.length - 1]?.body.variables?.requestID).toBe('screen-1');
    await markStellarReview({ id, typeCode: 'known', known: true });
    const first = calls.length;
    const matches = await matchStellar(id);
    expect(normalizeGraphQLWire(calls[first]?.body).query).toContain('mutation(');
    expect(normalizeGraphQLWire(calls[first]?.body).query).toContain('generateStellarMatches');
    expect(normalizeGraphQLWire(calls[first]?.body).query).not.toContain('rows');
    expect(calls[first]?.body.variables?.id).toBe(id);
    expect(typeof calls[first]?.body.variables?.requestID).toBe('string');
    expect(normalizeGraphQLWire(calls[first + 1]?.body).query).toContain('stellarCandidateMatches');
    expect(normalizeGraphQLWire(calls[first + 1]?.body).query).toContain('query(');
    expect(matches[0]?.knownId).toBe(id);
    await verifyStellarFinal({ id, reviewStatus: 'confirmed_new' });
    await removeStellarData({ ids: [id] });
    expect(normalizeGraphQLWire(calls[calls.length - 1]?.body.variables?.ids)).toEqual(normalizeGraphQLWire([id]));
    expect(typeof calls[calls.length - 1]?.body.variables?.requestID).toBe('string');
    expect(calls.every(({ url }) => url === '/stellar/candidate/graphql')).toBe(true);
    const output = process.env.LERSOSA_GQL_CONTRACTS_DIR;
    if (output) writeFileSync(join(output, 'StellarCandidate.json'), JSON.stringify(calls));
  } finally {
    restore();
  }
});

test('rejects GraphQL upload errors even when HTTP succeeds', async () => {
  const restore = setWebRuntime({
    request: { post: async () => ({ errors: [{ message: 'file rejected', extensions: { code: 'BAD_USER_INPUT' } }] }) } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await expect(createStellarData({ name: 'A', file: new File(['image'], 'a.png') })).rejects.toMatchObject({
      message: 'Request failed. Please try again.',
      code: 'BAD_USER_INPUT'
    });
  } finally {
    restore();
  }
});
