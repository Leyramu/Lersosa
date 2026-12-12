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

import {defineConfig, lazyPlugins} from 'vite-plus';
import path from 'path';
import https from 'node:https';
import {getCACertificates} from 'node:tls';
import {createRequire} from 'module';
import {fileURLToPath} from 'url';
import createPlugins, {transformExpoDependency} from './vite/plugins/index.ts';
import {createWebHttpsOptions, createWebRemoteClientTls, loadFrontendEnv} from '@lersosa/tooling-vite';

import {createGatewayDevProxyPlugin} from './vite/plugins/gateway-proxy';
import {createBrowserRemotesPlugin} from './vite/plugins/browser-remotes';

const require = createRequire(import.meta.url);
const currentDir = path.dirname(fileURLToPath(import.meta.url));
const safeAreaRoot = path.dirname(require.resolve('react-native-safe-area-context/package.json'));

function toPluginEnv(env: Record<string, string | undefined>): Record<string, string> {
  return Object.fromEntries(Object.entries(env).filter((entry): entry is [string, string] => typeof entry[1] === 'string'));
}

export default defineConfig(({ mode, command }) => {
  const env = loadFrontendEnv(currentDir, currentDir, mode, process.env);
  const isBuild = command === 'build';
  const pluginEnv = toPluginEnv(env);
  const apiTarget = env.VITE_APP_API_URL;
  const tls = command === 'serve' && apiTarget?.startsWith('https:') ? createWebRemoteClientTls(env, currentDir) : undefined;
  const gatewayAgent = tls
    ? new https.Agent({ ...tls, ca: [...getCACertificates('default'), tls.ca], servername: new URL(apiTarget).hostname, keepAlive: true })
    : undefined;
  const gatewayProxy =
    command === 'serve' && apiTarget
      ? createGatewayDevProxyPlugin({
          apiPrefix: env.VITE_APP_BASE_API || '/api',
          apiTarget,
          gatewayHost: new URL(apiTarget).hostname,
          stripApiPrefix: env.VITE_APP_API_STRIP_BASE === 'true',
          agent: gatewayAgent
        })
      : undefined;

  return {
    base: '/',
    cacheDir: '../../../tmp/vite-cache/mobile-shell',
    plugins: [
        lazyPlugins(() => [...createPlugins(pluginEnv, isBuild)]),
        createBrowserRemotesPlugin(path.resolve(currentDir, '../../..')),
      ...(gatewayProxy ? [gatewayProxy] : [])
    ],
    resolve: {
        dedupe: ['react', 'react-dom', 'react-redux'],
      alias: [
        {
          find: /^react-native$/,
          replacement: 'react-native-web'
        },
        {
          find: /^react-native-safe-area-context$/,
          replacement: path.join(safeAreaRoot, 'src', 'index.tsx')
        },
        { find: '@', replacement: path.resolve(currentDir, 'src') }
      ],
      extensions: ['.web.tsx', '.web.ts', '.tsx', '.ts', '.web.jsx', '.web.js', '.jsx', '.js', '.json'],
      mainFields: ['browser', 'module', 'jsnext:main', 'jsnext', 'main'],
      conditions: ['browser', 'module', 'import', 'default']
    },
    optimizeDeps: {
        rolldownOptions: {
            resolve: {extensions: ['.web.tsx', '.web.ts', '.tsx', '.ts', '.web.jsx', '.web.js', '.jsx', '.js', '.json']},
            plugins: [{name: 'mobile-expo-dependencies', transform: transformExpoDependency}],
            transform: {define: {global: 'globalThis'}}
        },
      include: [
          '@reduxjs/toolkit',
          'graphql',
          'react-redux',
        'react-native-web',
          'react-native-paper',
        'styleq',
        'inline-style-prefixer',
        'postcss-value-parser',
        'css-in-js-utils',
        'hyphenate-style-name',
        'fbjs',
        'nullthrows',
        'memoize-one'
      ],
      exclude: ['react-native', 'react-native-safe-area-context']
    },
    define: {
      __DEV__: JSON.stringify(mode !== 'production'),
        global: 'globalThis',
      'process.env.NODE_ENV': JSON.stringify(mode)
    },
    server: {
      host: env.VITE_APP_HOST || '0.0.0.0',
        port: Number(env.VITE_MOBILE_WEB_PORT) || 3002,
      strictPort: true,
        https: command === 'serve' && env.VITE_APP_DEV_HTTPS === 'true' ? createWebHttpsOptions(env, currentDir) : undefined
    },
    preview: {
      host: env.VITE_APP_HOST || '0.0.0.0',
        port: Number(env.VITE_MOBILE_WEB_PORT) || 3002,
      strictPort: true,
        https: command === 'serve' && env.VITE_APP_DEV_HTTPS === 'true' ? createWebHttpsOptions(env, currentDir) : undefined
    },
    build: {
      outDir: 'dist',
      sourcemap: isBuild ? false : 'inline',
      minify: 'oxc',
      rolldownOptions: {
        output: {
          minify: isBuild
            ? {
                compress: {
                  dropConsole: true,
                  dropDebugger: true
                },
                codegen: {
                  legalComments: 'none'
                }
              }
            : false
        }
      }
    }
  };
});
