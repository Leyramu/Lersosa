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

import { defineConfig, defineProject, loadEnv } from 'vite-plus';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { discoverWorkspaces } from '@lersosa/tooling-workspace/discovery';
import {createReactCompiler} from '@lersosa/tooling-vite/plugins';

const root = import.meta.dirname;
const projects = discoverWorkspaces(root)
  .filter(
    (pkg) =>
      pkg.layer !== 'deployment' && /\bvp test\b/.test(JSON.parse(readFileSync(resolve(pkg.rootDir, 'package.json'), 'utf8')).scripts?.test ?? '')
  )
  .map((workspace) => {
    const packageRoot = workspace.rootDir;
    return defineProject({
      root: packageRoot,
      cacheDir: resolve(root, 'tmp/vite-cache/tests', workspace.name.replace(/\//g, '-')),
      resolve: { alias: { '@': resolve(packageRoot, 'src') } },
        plugins: workspace.name === '@lersosa/module-system' ? [createReactCompiler(resolve(packageRoot, 'src'))] : [],
      test: {
        name: workspace.name,
        // Browser storage is supplied by test doubles, not Node's experimental Web Storage.
        execArgv: ['--no-experimental-webstorage'],
        // TypeScript's native synchronous API names Windows pipes with process.pid.
        ...(['@lersosa/tooling-architecture-rules', '@lersosa/tooling-workspace'].includes(workspace.name) ? { pool: 'forks' as const } : {}),
        // Native compiler scans must not contend with frontend tests or rule fixtures.
        sequence: {
          groupOrder: workspace.name === '@lersosa/tooling-workspace' ? 2 : workspace.name === '@lersosa/tooling-architecture-rules' ? 1 : 0
        },
        include: ['tests/**/*.test.{ts,tsx}'],
        env: loadEnv('development', packageRoot, 'VITE_')
      }
    });
  });

export default defineConfig({
  run: { cache: true },
  cacheDir: resolve(root, 'tmp/vite-cache/tests/runner'),
  test: {
    pool: 'threads',
    maxWorkers: 4,
    projects
  },
  lint: {
    'plugins': ['typescript', 'unicorn', 'oxc', 'react'],
    'categories': {
      'correctness': 'error'
    },
    'rules': {
      'no-debugger': 'error',
      'no-loss-of-precision': 'error',
      'no-unused-vars': 'allow',
      'typescript/no-unused-vars': 'allow',
      'typescript/no-explicit-any': 'warn',
      'typescript/no-non-null-assertion': 'warn',
      'typescript/consistent-type-imports': 'warn',
      'typescript/ban-ts-comment': 'warn',
      'typescript/no-unsafe-declaration-merging': 'error',
      'typescript/no-duplicate-enum-values': 'error',
      'typescript/no-extra-non-null-assertion': 'error',
      'typescript/no-misused-new': 'error',
      'typescript/no-unsafe-function-type': 'warn',
      'typescript/no-wrapper-object-types': 'warn',
      'typescript/triple-slash-reference': 'error',
      'typescript/adjacent-overload-signatures': 'error',
      'typescript/no-import-type-side-effects': 'error',
      'typescript/prefer-as-const': 'error',
      'react/rules-of-hooks': 'error',
      'react/exhaustive-deps': 'warn',
      'react/set-state-in-effect': 'warn',
      'unicorn/prefer-string-starts-ends-with': 'warn',
      'unicorn/no-useless-spread': 'warn',
      'vite-plus/prefer-vite-plus-imports': 'error',
      'typescript/no-base-to-string': 'warn',
      'typescript/no-floating-promises': 'warn',
      'typescript/restrict-template-expressions': 'warn',
      'typescript/no-redundant-type-constituents': 'warn',
      'typescript/await-thenable': 'warn',
      'typescript/no-misused-spread': 'warn',
      'typescript/unbound-method': 'warn',
      'typescript/no-meaningless-void-operator': 'warn',
      'typescript/no-duplicate-type-constituents': 'warn'
    },
    'env': {
      'builtin': true,
      'browser': true
    },
    'ignorePatterns': ['dist/', 'node_modules/', '**/*.d.ts', 'tmp/**', 'deploy/**', '**/dist/**', 'packages/shells/official/src/vendor/**'],
    'options': {
      'typeAware': true,
      'typeCheck': true
    },
    'jsPlugins': [
      {
        'name': 'vite-plus',
        'specifier': 'vite-plus/oxlint-plugin'
      }
    ]
  },
  fmt: {
    printWidth: 150,
    tabWidth: 2,
    useTabs: false,
    semi: true,
    singleQuote: true,
    quoteProps: 'preserve',
    jsxSingleQuote: false,
    bracketSameLine: false,
    trailingComma: 'none',
    bracketSpacing: true,
    embeddedLanguageFormatting: 'auto',
    arrowParens: 'always',
    proseWrap: 'preserve',
    htmlWhitespaceSensitivity: 'css',
    vueIndentScriptAndStyle: false,
    sortPackageJson: false,
    ignorePatterns: [
      '**/dist/',
        '**/__generated__/**',
      '.local',
      '.output.js',
      '/node_modules/**',
      '*.d.ts',
      '**/*.svg',
      '**/*.sh',
      'tmp/**',
      'deploy/**',
      '**/.expo/**',
      '**/public/remote.manifest.json',
      'bun.lock'
    ]
  }
});
