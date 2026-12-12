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

/// <reference types="vite-plus/client" />
import { createElement } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { setWebRuntime } from '@lersosa/platform-web-runtime';
import { describe, expect, test, vi } from 'vite-plus/test';
import * as candidateManagement from '../src/features/candidate/hooks/useCandidateManagement';
import * as queueManagement from '../src/features/candidate/hooks/useCandidateQueueManagement';

import { stellarRemoteManifest } from '../src/remote';

describe('server stellar remote manifest', () => {
  test('exposes stellar route components as remote-first routes', () => {
    expect(stellarRemoteManifest.name).toBe('@lersosa/module-stellar');
    expect(stellarRemoteManifest.routeResolution).toBe('remote-first');
    expect(stellarRemoteManifest.routes.map((route) => route.component)).toContain('stellar/data/index');
    expect(stellarRemoteManifest.routes.map((route) => route.component)).toContain('stellar/verify/verifypage');
    expect(stellarRemoteManifest.routes.map((route) => route.component)).toContain('stellar/match/index');
    for (const domain of ['info', 'status', 'review']) {
      expect(stellarRemoteManifest.routes.some((route) => route.component.startsWith(`stellar/${domain}/`))).toBe(false);
    }
  });
});

test.each([
  ['data', 'common.search'],
  ['filter', 'common.search'],
  ['screen', 'common.search'],
  ['match', 'common.search'],
  ['verify', 'common.search'],
  ['known', 'common.search'],
  ['type', 'common.search'],
  ['discovery', 'common.search'],
  ['history', 'common.search']
])(
  'composed pages render the actual %s interface',
  async (page, title) => {
    const route = stellarRemoteManifest.routes.find((route) => route.component === `stellar/${page}/index`);
    if (!route) throw new Error('Missing candidate route');
    const { default: Page } = await route.loader();
    const restore = setWebRuntime({
      dictionaries: { get: () => ({}), subscribe: () => () => {}, load: async () => ({}), reset: () => {} },
      request: {
        post: async () => {
          throw new Error('SSR must not send requests');
        }
      } as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      const html = renderToStaticMarkup(createElement(Page));
      expect(html).toContain('admin-page');
      expect(html).toContain(title);
      expect(html).toContain(page === 'filter' || page === 'screen' ? 'resource-gallery' : 'data-table');
      expect(html).toContain('system-toolbar');
      if (page !== 'filter' && page !== 'screen') expect(html).toContain('admin-pager');
    } finally {
      restore();
    }
  },
  20000
);

test.each(['data', 'filter', 'screen'])(
  'the actual %s page renders candidate images instead of URL text',
  async (page) => {
    const route = stellarRemoteManifest.routes.find((route) => route.component === `stellar/${page}/index`);
    if (!route) throw new Error('Missing candidate route');
    const { default: Page } = await route.loader();
    const row = { id: '9223372036854775807', name: 'Candidate A', url: 'https://images.example/candidate.png', typeName: 'Pulsar', score: 0.98 };
    const originalCandidate = candidateManagement.useCandidateManagement;
    const originalQueue = queueManagement.useCandidateQueueManagement;
    const hook =
      page === 'data'
        ? vi.spyOn(candidateManagement, 'useCandidateManagement').mockImplementation(() => ({ ...originalCandidate(), rows: [row] }))
        : vi.spyOn(queueManagement, 'useCandidateQueueManagement').mockImplementation((mode) => ({ ...originalQueue(mode), rows: [row] }));
    const restore = setWebRuntime({
      dictionaries: { get: () => ({}), subscribe: () => () => {}, load: async () => ({}), reset: () => {} },
      request: {} as never,
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });
    try {
      const html = renderToStaticMarkup(createElement(Page));
      expect(html).toMatch(/<img\b[^>]*alt="Candidate A"/);
      expect(html).toContain('src="https://images.example/candidate.png"');
      expect(html).not.toContain('>https://images.example/candidate.png<');
      if (page !== 'data') {
        expect(html).toContain('resource-gallery');
        expect(html).not.toContain('data-table');
      }
    } finally {
      hook.mockRestore();
      restore();
    }
  },
  20000
);

test('the real stellar route supplies database dictionary labels and styles to its public table', async () => {
  const route = stellarRemoteManifest.routes.find((route) => route.component === 'stellar/data/index');
  if (!route) throw new Error('Missing candidate route');
  const { default: Page } = await route.loader();
  const original = candidateManagement.useCandidateManagement;
  const spy = vi
    .spyOn(candidateManagement, 'useCandidateManagement')
    .mockImplementation(() => ({ ...original(), rows: [{ id: '42', reviewStatus: 'pending' }] }));
  const dictionaries = {
    stellar_review_status: [
      {
        label: '数据库定义的待处理',
        value: 'pending',
        listClass: 'success',
        cssClass: 'backend-status',
        sort: 1,
        isEnable: true
      }
    ]
  };
  const restore = setWebRuntime({
    request: {} as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key }),
    dictionaries: { get: () => dictionaries, load: async () => dictionaries, subscribe: () => () => {}, reset: () => {} }
  });
  try {
    const markup = renderToStaticMarkup(createElement(Page));
    expect(markup).toContain('数据库定义的待处理');
    expect(markup).toContain('backend-status');
    expect(markup).toContain('ant-tag-success');
  } finally {
    spy.mockRestore();
    restore();
  }
});
