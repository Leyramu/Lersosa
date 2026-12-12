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

import {describe, expect, test} from 'vite-plus/test';
import '../../../src/adapters/i18n/index';
import {getAntdLocale} from '../../../src/features/preferences/hooks/useLocale';
import {scheduleInitialLoaderRemoval} from '../../../src/adapters/browser/events';
import {createElement} from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import AppLoadingOverlay from '../../../src/features/workspace/components/LoadingOverlay/LoadingOverlay';
import {
  StartupBoundary as AppBootstrap
} from '../../../src/features/workspace/components/StartupBoundary/StartupBoundary';
import {createRemotesStore, preloadModules} from '../../../src/features/remotes/state/store';
import {remotePorts} from '../../features/remotes/fixtures';

let host = createRemotesStore(remotePorts());
const preloadAllPages = () => host.preload();
const registerMicroFrontendRemoteManifest = (manifest: Parameters<typeof host.registerManifest>[0]) => host.registerManifest(manifest);
const clearMicroFrontendRemoteManifests = () => {
  host.dispose();
  host = createRemotesStore(remotePorts());
};

describe('app composition', () => {
  test('keeps the homepage hidden until the opening fade-out finishes', () => {
    const markup = renderToStaticMarkup(createElement(AppBootstrap, { ready: true }, createElement('main', null, 'homepage')));
    expect(markup).toContain('style="display:none"');
    expect(markup).toContain('homepage');
    expect(markup.match(/class="app-loading-overlay app-loading-overlay--ready"/g)).toHaveLength(1);
  });
  test('dismisses the existing opening overlay only after resources are ready', () => {
    const pending = renderToStaticMarkup(createElement(AppLoadingOverlay, { visible: true, progress: 50 }));
    const ready = renderToStaticMarkup(createElement(AppLoadingOverlay, { visible: true, progress: 100 }));
    expect(pending).not.toContain('app-loading-overlay--ready');
    expect(ready).toContain('app-loading-overlay--ready');
  });

  test('preloads remote pages registered after the public shell has already loaded', async () => {
    await preloadAllPages();
    let loaded = 0;
    registerMicroFrontendRemoteManifest({
      name: 'opening-test',
      entry: 'https://remote.test/remote.js',
      routes: [
        {
          component: 'opening/test',
          loader: async () => {
            loaded += 1;
            return { default: () => null };
          }
        }
      ]
    });
    try {
      await Promise.all([preloadAllPages(), preloadAllPages()]);
      expect(loaded).toBe(1);
    } finally {
      clearMicroFrontendRemoteManifests();
    }
  });
  // Provider order is verified through the real composed tree in provider-order.test.tsx.

  test('selects supported Ant Design locales with Chinese fallback', () => {
    expect(getAntdLocale('en-US').locale).toBe('en');
    expect(getAntdLocale('unknown').locale).toBe('zh-cn');
  });

  test('continues preloading when an individual page fails', async () => {
    const progress: number[] = [];
    await preloadModules(
      [
        async () => 'loaded',
        async () => {
          throw new Error('chunk failed');
        }
      ],
      (value) => progress.push(value),
      2
    );

    expect(progress.at(-1)).toBe(100);
  });

  test('a slow page does not hold the other preload slots idle', async () => {
    let finish!: () => void;
    const started: number[] = [];
    const pending = preloadModules(
      [
        () =>
          new Promise<void>((resolve) => {
            finish = resolve;
          }),
        async () => {
          started.push(1);
        },
        async () => {
          started.push(2);
        },
        async () => {
          started.push(3);
        }
      ],
      () => {},
      2
    );
    await Promise.resolve();
    await Promise.resolve();
    const beforeFinish = [...started];
    finish();
    await pending;
    expect(beforeFinish).toEqual([1, 2, 3]);
  });

  test('concurrent and completed warmups reuse the same page loads', async () => {
    await preloadAllPages();
    let finish!: () => void;
    let loaded = 0;
    registerMicroFrontendRemoteManifest({
      name: 'progress-test',
      entry: 'https://remote.test/progress.js',
      routes: [
        {
          component: 'progress/test',
          loader: () =>
            new Promise((resolve) => {
              loaded++;
              finish = () => resolve({ default: () => null });
            })
        }
      ]
    });
    try {
      const first = preloadAllPages();
      const second = preloadAllPages();
      await Promise.resolve();
      await Promise.resolve();
      finish();
      await Promise.all([first, second]);
      await preloadAllPages();
      expect(first).toBe(second);
      expect(loaded).toBe(1);
    } finally {
      clearMicroFrontendRemoteManifests();
    }
  });

  test('cleans up loader timers and removes the static loader', () => {
    const classes: string[] = [];
    let removed = false;
    const timers = new Map<number, () => void>();
    let nextTimer = 0;

    const cleanup = scheduleInitialLoaderRemoval(
      {
        classList: { add: (name: string) => classes.push(name) },
        remove: () => {
          removed = true;
        }
      },
      {
        setTimeout: (callback) => {
          nextTimer += 1;
          timers.set(nextTimer, callback);
          return nextTimer;
        },
        clearTimeout: (timer) => {
          timers.delete(timer);
        }
      }
    );

    for (const callback of timers.values()) {
      callback();
    }

    expect(classes).toEqual(['fade-out']);
    expect(removed).toBe(true);

    cleanup();
    expect(timers.size).toBe(0);
  });
});
