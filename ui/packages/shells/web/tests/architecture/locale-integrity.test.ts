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
import {readdirSync, readFileSync, statSync} from 'node:fs';
import {join, resolve} from 'node:path';
import zhCN from '../../src/features/workspace/locales/zh-CN';

const projectRoot = resolve(import.meta.dirname, '../..');
const sourceRoot = join(projectRoot, 'src');
const workspaceRoot = resolve(projectRoot, '../../..');
const modulesRoot = join(workspaceRoot, 'packages/modules');
const sourceRoots = [
  projectRoot,
  ...readdirSync(modulesRoot)
    .filter((name) => {
      const manifest = JSON.parse(readFileSync(join(modulesRoot, name, 'package.json'), 'utf8'));
      return manifest.lersosa.remote.audiences.includes('admin');
    })
    .map((name) => join(modulesRoot, name, 'src')),
  ...['ui/web-ui', 'platform/web-runtime', 'platform/reference-data', 'platform/authentication'].map((name) =>
    join(workspaceRoot, 'packages', name, 'src')
  )
];

function flatten(value: Record<string, unknown>, prefix = '', result: Record<string, string> = {}): Record<string, string> {
  for (const [name, child] of Object.entries(value)) {
    const key = prefix ? `${prefix}.${name}` : name;
    if (child && typeof child === 'object' && !Array.isArray(child)) {
      flatten(child as Record<string, unknown>, key, result);
    } else {
      result[key] = String(child);
    }
  }
  return result;
}

function collectSourceFiles(directory: string): string[] {
  return readdirSync(directory).flatMap((entry) => {
    const path = join(directory, entry);
    if (statSync(path).isDirectory()) {
      if (['node_modules', 'dist', 'tests', 'tmp', 'certs'].includes(entry)) return [];
      return collectSourceFiles(path);
    }
    return /\.(ts|tsx)$/.test(entry) && !entry.endsWith('.d.ts') ? [path] : [];
  });
}

function collectStaticTranslationKeys(): string[] {
  const keys = new Set<string>();
  const pattern = /(?:\bt|i18n\.t)\(\s*['"]([^'"]+)['"]/g;
  for (const file of sourceRoots.flatMap(collectSourceFiles)) {
    const content = readFileSync(file, 'utf8');
    for (const match of content.matchAll(pattern)) {
      keys.add(match[1]);
    }
  }
  return [...keys].sort();
}

const files = sourceRoots.flatMap(collectSourceFiles).filter((path) => /[\\/]locales[\\/](?:.*[\\/])?(zh-CN|en-US)\.ts$/.test(path));
const bundles = await Promise.all(files.map(async (path) => ({ path, values: flatten((await import(path)).default) })));
const zhBundles = bundles.filter(({ path }) => path.endsWith('zh-CN.ts'));
const enBundles = bundles.filter(({ path }) => path.endsWith('en-US.ts'));
const zh = Object.assign({}, ...zhBundles.map(({ values }) => values)) as Record<string, string>;
const en = Object.assign({}, ...enBundles.map(({ values }) => values)) as Record<string, string>;

describe('admin locale integrity', () => {
  test('keeps business locale resources out of the shell', () => {
    expect(
      ['system', 'monitor', 'workflow', 'stellar', 'stellarData', 'stellarWorkflow', 'chat', 'document', 'knowledge', 'tool', 'demo'].filter(
        (key) => key in zhCN
      )
    ).toEqual([]);
  });

  test('keeps Chinese and English locale structures aligned', () => {
    expect(Object.keys(zh).sort()).toEqual(Object.keys(en).sort());
  });

  test('gives each key one owner and defines both languages in every owner', () => {
    const keys = zhBundles.flatMap(({ values }) => Object.keys(values));
    expect(new Set(keys).size).toBe(keys.length);
    for (const bundle of zhBundles) {
      const english = enBundles.find(({ path }) => path === bundle.path.replace('zh-CN.ts', 'en-US.ts'));
      expect(Object.keys(bundle.values).sort()).toEqual(Object.keys(english?.values ?? {}).sort());
    }
  });

  test('defines every statically referenced frontend translation key', () => {
    const used = collectStaticTranslationKeys();
    expect(used.filter((key) => !(key in zh))).toEqual([]);
    expect(used.filter((key) => !(key in en))).toEqual([]);
  });

  test('reuses common keys when both locale values are identical', () => {
    const used = collectStaticTranslationKeys();
    const commonByValue = new Map(
      Object.keys(zh)
        .filter((key) => key.startsWith('common.'))
        .map((key) => [`${zh[key]}\u0000${en[key]}`, key])
    );
    const duplicates = used
      .filter((key) => !key.startsWith('common.'))
      .map((key) => ({
        key,
        commonKey: commonByValue.get(`${zh[key]}\u0000${en[key]}`)
      }))
      .filter((item) => item.commonKey);

    expect(duplicates).toEqual([]);
  });

  test('keeps locale entrypoints small and context-composed', () => {
    const runtime = readFileSync(join(sourceRoot, 'adapters/i18n/runtime.ts'), 'utf8');
    expect(runtime).not.toContain('features/');
    expect(runtime).not.toContain('./locales/');
  });
});
