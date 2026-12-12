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
import {existsSync, readdirSync, readFileSync, statSync} from 'node:fs';
import {dirname, join, relative, resolve, sep} from 'node:path';

const projectRoot = resolve(import.meta.dirname, '../..');
const workspaceRoot = resolve(projectRoot, '../../..');
const sourceRoot = join(projectRoot, 'src');
const forbiddenLegacyRoots = [
  'src/pages',
  'src/shared',
  'src/constants',
  'src/lib',
  'src/store',
  'src/types',
  'src/utils',
  'src/api',
  'src/components',
  'src/hooks',
  'src/i18n',
  'src/layouts',
  'src/router',
  'src/services',
  'src/store/slices'
];
const allowedSourceRoots = ['app', 'adapters', 'features', 'generated'];
const movedBusinessFeatureRoots = [
  'features/ai',
  'features/chat',
  'features/developer-tools',
  'features/monitor',
  'features/stellar',
  'features/system',
  'features/workflow',
  'pages/demo'
];
const remoteDomainRootExpectations: Record<string, string[]> = {};
const allowedSharedPackages = ['shells', 'modules', 'platform', 'ui', 'tooling', 'presentation', 'deployment', 'capabilities'];
const forbiddenLegacyArchives = ['tmp/legacy', 'tmp/server-legacy-features', 'tmp/remote-legacy-layout'];
const webRemotePackagePattern = /^@lersosa\/module-/;

function collectSourceFiles(directory: string): string[] {
  if (!existsSync(directory)) {
    return [];
  }
  return readdirSync(directory).flatMap((entry) => {
    const path = join(directory, entry);
    if (statSync(path).isDirectory()) {
      return collectSourceFiles(path);
    }
    return /\.(ts|tsx)$/.test(entry) && !entry.endsWith('.d.ts') ? [path] : [];
  });
}

function normalize(path: string): string {
  return relative(projectRoot, path).split(sep).join('/');
}

function resolveAliasImport(sourceFile: string, specifier: string): string | null {
  if (specifier.startsWith('../../src')) {
    return join(sourceRoot, specifier.slice(2));
  }
  if (specifier.startsWith('./')) {
    return resolve(dirname(sourceFile), specifier);
  }
  return null;
}

function featureName(path: string): string | null {
  return normalize(path).match(/^src\/features\/([^/]+)/)?.[1] ?? null;
}

function findViolations(): string[] {
  const violations: string[] = [];

  for (const file of collectSourceFiles(sourceRoot)) {
    const normalized = normalize(file);
    const content = readFileSync(file, 'utf8');
    const runtimeContent = content.replace(/import\(['"][^'"]+['"]\)\.[A-Za-z_$][\w$]*/g, '');

    if (normalized.includes('/hooks/')) {
      const filename = normalized.split('/').pop() ?? '';
      if (filename !== 'index.ts' && !filename.startsWith('use')) {
        violations.push(`${normalized}: hook directories may only contain use* source files`);
      }
    }

    const isExplicitDynamicImportOwner =
        normalized.startsWith('src/features/remotes/state/store.ts') ||
        normalized === 'src/adapters/environment/readEnvironment.ts' ||
        normalized === 'src/app/bootstrap/createShellApplication.ts';
    if (/\bimport\s*\(/.test(runtimeContent) && !isExplicitDynamicImportOwner) {
      violations.push(`${normalized}: dynamic imports belong in explicit page registries`);
    }

    if (normalized.startsWith('src/store/slices/')) {
      violations.push(`${normalized}: root business stores are forbidden`);
    }

    if (normalized.startsWith('src/features/remotes/index.ts') && /from\s+['"]@\/features\//.test(content)) {
      violations.push(`${normalized}: micro frontend runtime may not depend on feature internals`);
    }

    if (
      /(?:from|import)\s*\(?\s*['"]@lersosa\/admin-(?:ai-console|developer-tools|monitor-ops|stellar-console|workflow-console|system-(?:identity|tenant|config|content|storage))['"]/.test(
        content
      )
    ) {
      violations.push(`${normalized}: admin host may not import admin remote packages directly`);
    }

    if (/from\s+['"]@\/components\/(?:atoms|molecules|organisms|containers)(?:\/|['"])/.test(content)) {
      violations.push(`${normalized}: new Atomic Design imports are forbidden`);
    }

    const importerFeature = featureName(file);
    const importPattern = /(?:import|export)\s+(?:type\s+)?(?:[^'"]+?\s+from\s+)?['"]([^'"]+)['"]/g;
    for (const match of content.matchAll(importPattern)) {
      const target = resolveAliasImport(file, match[1]);
      if (!target) {
        continue;
      }
      const targetNormalized = normalize(target);

      if (normalized.startsWith('src/shared/') && /^src\/(?:app|pages|features)\//.test(targetNormalized)) {
        violations.push(`${normalized}: shared may not depend on ${targetNormalized}`);
      }

      const targetFeature = featureName(target);
      const isFeaturePublicEntry = targetFeature
        ? targetNormalized === `src/features/${targetFeature}` || targetNormalized === `src/features/${targetFeature}/index`
        : false;
      if (importerFeature && targetFeature && importerFeature !== targetFeature && !isFeaturePublicEntry) {
        violations.push(`${normalized}: feature internals may not import ${targetNormalized}`);
      }
    }
  }

  return violations;
}

function findHostPackageRemoteDependencies(): string[] {
  const packageJson = JSON.parse(readFileSync(join(projectRoot, 'package.json'), 'utf8')) as {
    dependencies?: Record<string, string>;
    devDependencies?: Record<string, string>;
  };
  return Object.keys({
    ...packageJson.dependencies,
    ...packageJson.devDependencies
  }).filter((name) => webRemotePackagePattern.test(name));
}

function findRemotePackageViolations(): string[] {
  const remotesRoot = join(workspaceRoot, 'packages/modules');
  const remotePackages = readdirSync(remotesRoot);
  expect(remotePackages.sort()).toEqual(['ai', 'demo', 'gen', 'oss', 'stellar', 'system', 'workflow']);
  const violations: string[] = [];

  for (const packageName of remotePackages) {
    const packageSourceRoot = join(remotesRoot, packageName, 'src');
    for (const file of collectSourceFiles(packageSourceRoot)) {
      const content = readFileSync(file, 'utf8');
      if (
        /(?:from|import)\s*\(?\s*['"][^'"]*(?:apps\/server\/src\/features|presentation\/admin\/shell\/src|shells\/(?:admin|front|middle)\/src)\//.test(
          content.replace(/\\/g, '/')
        )
      ) {
        violations.push(`${relative(workspaceRoot, file).split(sep).join('/')}: remotes may not import host feature internals`);
      }
    }
  }

  return violations;
}

describe('admin module architecture', () => {
  test('has removed legacy compatibility roots', () => {
    expect(forbiddenLegacyRoots.filter((path) => existsSync(join(projectRoot, path)))).toEqual([]);
  });

  test('keeps the host source tree thin and shell-owned', () => {
    const unexpectedRoots = readdirSync(sourceRoot).filter((entry) => {
      const path = join(sourceRoot, entry);
      return statSync(path).isDirectory() && !allowedSourceRoots.includes(entry);
    });

    expect(unexpectedRoots).toEqual([]);
    expect(readdirSync(join(sourceRoot, 'features')).sort()).toEqual([
      'identity',
      'navigation',
      'notifications',
      'preferences',
      'remotes',
      'workspace'
    ]);
  });

  test('keeps migrated business features outside the host package', () => {
    expect(movedBusinessFeatureRoots.filter((path) => existsSync(join(projectRoot, 'src', path)))).toEqual([]);
    expect(movedBusinessFeatureRoots.filter((path) => existsSync(join(workspaceRoot, 'tmp/server-legacy-features', path)))).toEqual([]);
    expect(forbiddenLegacyArchives.filter((path) => existsSync(join(workspaceRoot, path)))).toEqual([]);
  });

  test('has no forbidden dependency or ownership violations', () => {
    expect(findViolations()).toEqual([]);
  });

  test('keeps admin remote packages independent from host feature internals', () => {
    expect(findRemotePackageViolations()).toEqual([]);
  });

  test('keeps the admin host package independent from admin remotes', () => {
    expect(findHostPackageRemoteDependencies()).toEqual([]);
  });

  test('keeps packages in approved responsibility or pending migration groups', () => {
    const unexpectedPackages = readdirSync(join(workspaceRoot, 'packages')).filter((entry) => !allowedSharedPackages.includes(entry));

    expect(unexpectedPackages).toEqual([]);
  });

  test('keeps migrated remotes behind explicit domain roots', () => {
    const violations = Object.entries(remoteDomainRootExpectations).flatMap(([packageName, allowedRoots]) => {
      const packageSourceRoot = join(workspaceRoot, 'remotes/admin', packageName, 'src');
      return readdirSync(packageSourceRoot).filter((entry) => {
        const path = join(packageSourceRoot, entry);
        return statSync(path).isDirectory() && !allowedRoots.includes(entry);
      });
    });

    expect(violations).toEqual([]);
  });
});
