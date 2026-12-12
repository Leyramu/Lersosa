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

/// <reference types="node" />
import { describe, expect, test } from 'vite-plus/test';
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative, resolve } from 'node:path';

const sourceRoot = join(import.meta.dirname, '..', 'src');

function collectSourceFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const fullPath = join(dir, entry.name);
    if (entry.isDirectory()) {
      return collectSourceFiles(fullPath);
    }
    return statSync(fullPath).isFile() && /\.(ts|tsx)$/.test(entry.name) ? [fullPath] : [];
  });
}

describe('server stellar source boundaries', () => {
  test('each feature is independent of sibling feature source', () => {
    const dependencies = collectSourceFiles(join(sourceRoot, 'features')).flatMap((file) => {
      const from = relative(join(sourceRoot, 'features'), file).split(/[\\/]/)[0];
      return [...readFileSync(file, 'utf8').matchAll(/(?:from\s*|import\s*\()['"]([^'"]+)['"]/g)].flatMap((match) => {
        const specifier = match[1] ?? '';
        if (!specifier.startsWith('.')) return [];
        const to = relative(join(sourceRoot, 'features'), resolve(dirname(file), specifier)).split(/[\\/]/)[0];
        return to !== '..' && from !== to ? [relative(sourceRoot, file) + ' -> ' + match[1]] : [];
      });
    });
    expect(dependencies).toEqual([]);
  });
  test('contains real stellar implementation', () => {
    const source = collectSourceFiles(sourceRoot)
      .map((file) => readFileSync(file, 'utf8'))
      .join('\n');

      expect(source).toContain('@lersosa/web-ui/data-table');
      expect(source).toContain('@lersosa/web-ui/data-pager');
    expect(source).toContain('queryFields');
  });

  test('does not import host server internals', () => {
    const violations = collectSourceFiles(sourceRoot).flatMap((file) => {
      const source = readFileSync(file, 'utf8');
      return source.includes('@/features/') || source.includes('@/shared/') || source.includes('@/app/') || source.includes('apps/web-shell/src')
        ? [file]
        : [];
    });

    expect(violations).toEqual([]);
  });
});

test('candidate owns all five routes with only two composed page implementations', async () => {
  const features = readdirSync(join(sourceRoot, 'features')).sort();
  expect(features).toEqual(['candidate', 'discovery', 'history', 'known', 'type']);
  const { feature } = await import('../src/features/candidate/index');
  expect(feature.id).toBe('candidate');
  for (const page of ['data', 'filter', 'screen', 'match', 'verify']) {
    expect(feature.routes.map((route) => route.component)).toContain(`stellar/${page}/index`);
  }
  expect(readdirSync(join(sourceRoot, 'features/candidate/pages')).sort()).toEqual(['CandidatePage.tsx', 'CandidateQueuePage.tsx']);
});

test('stellar uses api hooks and composed pages without services or embedded transports', () => {
  const files = collectSourceFiles(join(sourceRoot, 'features'));
  expect(files.filter((file) => file.split(/[\\/]/).includes('services'))).toEqual([]);
  for (const feature of ['candidate', 'discovery', 'history', 'known', 'type']) {
    expect(
      files.some((file) => file.includes(`${feature}${String.fromCharCode(92)}hooks${String.fromCharCode(92)}`) || file.includes(`${feature}/hooks/`))
    ).toBe(true);
  }
  for (const file of files.filter((file) => /[\\/]pages[\\/].*Page\.tsx$/.test(file))) {
    const text = readFileSync(file, 'utf8');
    expect(text, relative(sourceRoot, file)).not.toMatch(/graphqlRequest|getWebRequest|services\/|resource-catalog/);
    expect(text, relative(sourceRoot, file)).toContain('/hooks/');
      expect(text, relative(sourceRoot, file)).toContain('@lersosa/web-ui/data-table');
      expect(text, relative(sourceRoot, file)).toContain('@lersosa/web-ui/data-pager');
      expect(text, relative(sourceRoot, file)).toContain('@lersosa/web-ui/toolbar');
    expect(text, relative(sourceRoot, file)).not.toMatch(/<Table\b|ColumnsType/);
      expect(text, relative(sourceRoot, file)).not.toContain('@lersosa/web-ui/gallery');
    expect(text, relative(sourceRoot, file)).toContain('<div');
    expect(text, relative(sourceRoot, file)).not.toMatch(/useState|useEffect/);
  }
});

test('each stellar domain separates resource table metadata from resource rules', () => {
  for (const feature of ['candidate', 'discovery', 'history', 'known', 'type']) {
    for (const file of ['resourceTable.ts', 'resourceDefinition.ts'])
      expect(existsSync(join(sourceRoot, 'features', feature, 'model', file)), `${feature}/${file}`).toBe(true);
    const hooks = collectSourceFiles(join(sourceRoot, 'features', feature, 'hooks'))
      .map((file) => readFileSync(file, 'utf8'))
      .join('\n');
    expect(hooks).toContain('/model/resourceTable');
    expect(hooks).toContain('/model/resourceDefinition');
  }
});

test('module sources no longer carry handwritten record models', () => {
  const modules = resolve(sourceRoot, '../..');
  const records = readdirSync(modules).flatMap((name) =>
    collectSourceFiles(join(modules, name, 'src')).filter(
      (file) => file.endsWith('model' + String.fromCharCode(92) + 'record.ts') || file.endsWith('model/record.ts')
    )
  );
  expect(records).toEqual([]);
});

test('resource definitions share the same feedback convention across all modules', () => {
  const modules = resolve(sourceRoot, '../..');
  for (const name of readdirSync(modules)) {
    for (const file of collectSourceFiles(join(modules, name, 'src')).filter((file) => file.endsWith('resourceDefinition.ts'))) {
      expect(readFileSync(file, 'utf8'), relative(modules, file)).not.toMatch(/\bmessages\s*:/);
    }
  }
});

test('module locale files declare and export one direct locale object', () => {
  const modules = resolve(sourceRoot, '../..');
  for (const name of readdirSync(modules)) {
    for (const file of collectSourceFiles(join(modules, name, 'src')).filter((file) => /[\\/]locales[\\/].*(?:zh-CN|en-US)\.ts$/.test(file))) {
      const source = readFileSync(file, 'utf8');
      expect(source, relative(modules, file)).toContain('export default locale;');
      expect(source, relative(modules, file)).not.toMatch(/\.\.\.locale\b|locale\[|locale\./);
      expect(source, relative(modules, file)).not.toMatch(/['"]?\bfields['"]?\s*:\s*\{/);
    }
  }
});
