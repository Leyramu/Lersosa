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

import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import type * as ReactModule from 'react';
import { afterEach, expect, test, vi } from 'vite-plus/test';
import { useOssManagement } from '../src/features/oss/hooks/useOssManagement';
import { useOssConfigManagement } from '../src/features/ossconfig/hooks/useOssConfigManagement';
import { message } from 'antd';
import {apiField} from '@lersosa/web-ui/lib';
import ossZh from '../src/features/oss/locales/zh-CN';
import ossEn from '../src/features/oss/locales/en-US';
import configZh from '../src/features/ossconfig/locales/zh-CN';
import configEn from '../src/features/ossconfig/locales/en-US';

const runtime = vi.hoisted(() => ({ preview: true, override: null as boolean | null }));
vi.mock('react', async (importOriginal) => ({
  ...(await importOriginal<typeof ReactModule>()),
  useState: <T>(value: T) => [value === null ? runtime.override : value, vi.fn()],
  useCallback: <T>(value: T) => value,
  useMemo: <T>(compute: () => T) => compute(),
  useRef: <T>(value: T) => ({ current: value }),
  useEffect: vi.fn()
}));
vi.mock('antd', () => ({ Modal: { confirm: vi.fn() }, message: { warning: vi.fn() } }));
vi.mock('@lersosa/web-ui/column-dictionary', () => ({useColumnDictionaryOptions: () => []}));
vi.mock('@lersosa/platform-web-runtime/dictionaries', () => ({ useSystemDictionaries: () => ({}) }));
vi.mock('@lersosa/platform-web-runtime/config', () => ({ useRuntimeConfig: () => ({ ossPreviewListResource: runtime.preview }) }));
vi.mock('@lersosa/platform-web-runtime', () => ({ translateWebRuntime: (key: string) => key, useLocale: () => ({ t: (key: string) => key }) }));
afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

test('both storage pages expose their actual local-state controls', () => {
  const files = useOssManagement();
  const connections = useOssConfigManagement();
  expect(files.tableColumns.some((column) => apiField(column) === 'ossId')).toBe(true);
  expect(files.handleDownload).toBeTypeOf('function');
  expect(files.previewEnabled).toBe(true);
  expect(connections.currentTable.resource).toBe('ossconfig');
  expect(connections.submit).toBeTypeOf('function');
  expect(connections.handleEdit).toBeTypeOf('function');
});

test.each([
  [{ url: 'https://files.example/download?signature=fixture', originalName: '原始文件.pdf', fileName: 'stored.pdf' }, '原始文件.pdf'],
  [{ url: 'https://files.example/image', fileName: 'stored.png' }, 'stored.png'],
  [{ url: 'https://files.example/file' }, 'download']
])('download preserves the supplied URL and filename priority', (row, filename) => {
  const link = { href: '', download: '', target: '', click: vi.fn() };
  const document = { createElement: vi.fn(() => link), body: { appendChild: vi.fn(), removeChild: vi.fn() } };
  vi.stubGlobal('document', document);
  useOssManagement().handleDownload(row);
  expect(document.createElement).toHaveBeenCalledWith('a');
  expect(link).toMatchObject({ href: row.url, download: filename, target: '_blank' });
  expect(document.body.appendChild).toHaveBeenCalledWith(link);
  expect(link.click).toHaveBeenCalledTimes(1);
  expect(document.body.removeChild).toHaveBeenCalledWith(link);
});

test('missing file URL shows the original warning and creates no download', () => {
  const createElement = vi.fn();
  vi.stubGlobal('document', { createElement });
  useOssManagement().handleDownload({ fileName: 'empty' });
  expect(message.warning).toHaveBeenCalledWith('oss.fileUrlMissing');
  expect(createElement).not.toHaveBeenCalled();
});

test('storage domains consume separate resource metadata and display rules', () => {
  for (const feature of ['oss', 'ossconfig']) {
    const root = resolve(import.meta.dirname, '../src/features', feature);
    for (const name of ['resourceTable.ts', 'resourceDefinition.ts'])
      expect(existsSync(resolve(root, 'model', name)), `${feature}/${name}`).toBe(true);
    const hook = readFileSync(resolve(root, 'hooks', feature === 'oss' ? 'useOssManagement.ts' : 'useOssConfigManagement.ts'), 'utf8');
    expect(hook).toContain('/model/resourceDefinition');
    expect(hook).not.toContain('const TABLE_FIELDS');
  }
});

test('storage translation namespaces stay with their owning feature', () => {
  for (const [words, owner] of [
    [ossZh, 'oss'],
    [ossEn, 'oss'],
    [configZh, 'ossconfig'],
    [configEn, 'ossconfig']
  ] as const) {
    expect(Object.keys(words)).toEqual([owner]);
  }
});

test('backend preview disable cannot be bypassed by a local preview selection', () => {
  runtime.preview = false;
  runtime.override = true;
  try {
    expect(useOssManagement().previewEnabled).toBe(false);
  } finally {
    runtime.preview = true;
    runtime.override = null;
  }
});
