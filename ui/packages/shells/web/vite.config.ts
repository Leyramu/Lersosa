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

import { defineConfig, lazyPlugins, type Plugin, type PreviewServer, type ViteDevServer } from 'vite-plus';
import { createFrontendPlugins, createIconCachePlugin } from '@lersosa/tooling-vite/plugins';
import {
  createFrontendBuildConfig,
  createSharedRuntimeServePlugin,
  createWebHttpsOptions,
  createWebRemoteClientTls,
  loadFrontendEnv
} from '@lersosa/tooling-vite';
import path from 'path';
import { getCACertificates } from 'node:tls';
import type { IncomingMessage, ServerResponse } from 'node:http';
import http from 'node:http';
import https from 'node:https';
import { createRemoteRegistry, createSourceRemoteRegistry, discoverRemoteArtifacts } from '@lersosa/tooling-workspace/microfrontends/collect-remotes';

type GatewayProxyOptions = {
  apiPrefix: string;
  apiTarget: string;
  gatewayHost?: string;
  stripApiPrefix: boolean;
  agent?: https.Agent;
};

export function createGatewayProxyMiddleware(options: GatewayProxyOptions) {
  return (request: IncomingMessage, response: ServerResponse, next: () => void) => {
    const requestUrl = request.url || '/';
    if (!requestUrl.startsWith(options.apiPrefix)) {
      next();
      return;
    }

    const upstreamPath = options.stripApiPrefix ? requestUrl.replace(new RegExp(`^${options.apiPrefix}`), '') || '/' : requestUrl;
    const target = new URL(upstreamPath, options.apiTarget);
    const client = target.protocol === 'https:' ? https : http;
    const headers: http.OutgoingHttpHeaders = {};
    for (const name of ['accept', 'authorization', 'content-type', 'x-lersosa-client-flag', 'x-tenant-id']) {
      const value = request.headers[name];
      if (value) {
        headers[name] = value;
      }
    }
    if (options.gatewayHost) {
      headers.host = options.gatewayHost;
    }

    const proxyRequest = client.request(
      target,
      {
        method: request.method,
        headers,
        agent: target.protocol === 'https:' ? options.agent : undefined
      },
      (proxyResponse) => {
        const connectionHeaders = (proxyResponse.headers.connection || '').split(',').map((name) => name.trim().toLowerCase());
        for (const name of [
          'alt-svc',
          'connection',
          'keep-alive',
          'proxy-connection',
          'transfer-encoding',
          'upgrade',
          'te',
          'trailer',
          ...connectionHeaders
        ]) {
          delete proxyResponse.headers[name];
        }
        response.writeHead(proxyResponse.statusCode || 502, proxyResponse.headers);
        proxyResponse.pipe(response);
      }
    );

    proxyRequest.on('error', (error) => {
      if (response.destroyed || request.aborted) return;
      console.error('[gateway-proxy]', target.href, error.message);
      if (!response.headersSent) {
        response.writeHead(502);
      }
      response.end();
    });

    request.once('aborted', () => proxyRequest.destroy());
    response.once('close', () => {
      if (!response.writableEnded) proxyRequest.destroy();
    });

    request.pipe(proxyRequest);
  };
}

function createGatewayDevProxyPlugin(options: GatewayProxyOptions): Plugin {
  return {
    name: 'lersosa-gateway-dev-proxy',
    configureServer(server: ViteDevServer) {
      server.middlewares.use(createGatewayProxyMiddleware(options));
    },
    configurePreviewServer(server: PreviewServer) {
      server.middlewares.use(createGatewayProxyMiddleware(options));
    }
  };
}

function createDevelopmentRegistryPlugin(): Plugin {
  const installRegistry = (server: ViteDevServer | PreviewServer, built: boolean) => {
    server.middlewares.use('/remotes/remote-registry.json', (_request, response) => {
      void discoverRemoteArtifacts(path.resolve(import.meta.dirname, '../../..'))
        .then((artifacts) =>
          (built ? createRemoteRegistry : createSourceRemoteRegistry)(artifacts.filter((artifact) => artifact.audiences?.includes('web')))
        )
        .then((registry) => {
          response.setHeader('content-type', 'application/json');
          response.end(JSON.stringify(registry));
        })
        .catch((error) => {
          console.error('[deployment-registry]', error);
          response.statusCode = 503;
          response.setHeader('content-type', 'application/json');
          response.end(JSON.stringify({ message: 'Remote registry is unavailable' }));
        });
    });
  };
  return {
    name: 'lersosa-web-deployment-registry',
    configureServer(server) {
      installRegistry(server, false);
    },
    configurePreviewServer(server) {
      installRegistry(server, true);
    }
  };
}

// https://vite.dev/config/
export default defineConfig(({ mode, command }) => {
  const rootDir = import.meta.dirname;
  const env = loadFrontendEnv(rootDir, rootDir, mode, process.env);
  const frontendBuild = createFrontendBuildConfig(mode);
  const useDevHttps = env.VITE_APP_DEV_HTTPS === 'true';
  const apiPrefix = env.VITE_APP_BASE_API || '/api';
  const apiTarget = env.VITE_APP_API_URL;
  const stripApiPrefix = env.VITE_APP_API_STRIP_BASE === 'true' && apiPrefix !== '/';
  const clientTls = createWebRemoteClientTls(env, rootDir);
  const gatewayAgent = apiTarget.startsWith('https:')
    ? new https.Agent({
        ca: [...getCACertificates('default'), clientTls.ca],
        cert: clientTls.cert,
        key: clientTls.key,
        passphrase: clientTls.passphrase,
        servername: new URL(apiTarget).hostname,
        keepAlive: true
      })
    : undefined;

  const remoteClientTls = clientTls;
  const remotePreviewAgent = new https.Agent({
    ca: [...getCACertificates('default'), remoteClientTls.ca],
    cert: remoteClientTls.cert,
    key: remoteClientTls.key,
    passphrase: remoteClientTls.passphrase,
    keepAlive: true
  });
  const remotePreviewProxy: Record<
    string,
    {
      target: string;
      changeOrigin: boolean;
      agent: https.Agent;
      rewrite: (path: string) => string;
    }
  > = Object.fromEntries(
    Object.entries(env).flatMap(([key, origin]) => {
      const match = /^VITE_WEB_REMOTE_(.+)_ORIGIN$/.exec(key);
      if (!match || !origin.startsWith('https://')) {
        return [];
      }
      const entry = env[key.replace(/_ORIGIN$/, '_ENTRY')];
      if (!entry?.startsWith('/')) return [];
      const proxyPath = path.posix.dirname(new URL(entry, origin).pathname);
      return [
        [
          `${proxyPath}/`,
          {
            target: new URL(origin).origin,
            changeOrigin: true,
            agent: remotePreviewAgent,
            rewrite: (requestPath: string) => requestPath.slice(proxyPath.length) || '/'
          }
        ]
      ];
    })
  );

  return {
    run: {
      tasks: {
        compile: {
          command: 'tsc -b',
          dependsOn: ['bundle'],
          cache: { output: ['vite.config.d.ts', 'postcss.config.d.ts', 'tailwind.config.d.ts'] }
        },
        bundle: {
          command: 'vp build',
          cache: {
            env: ['LERSOSA_SHELL_ENV_DIR', 'VITE_*'],
            output: ['dist/**', 'src/generated/auto-imports.d.ts'],
            input: [
              { auto: true },
              { pattern: 'packages/tooling/vite/src/**', base: 'workspace' },
              { pattern: '!tmp/**', base: 'workspace' },
              '!dist/**',
              '!src/generated/auto-imports.d.ts'
            ]
          }
        }
      }
    },
    base: env.VITE_APP_BASE_PATH || '/',
    cacheDir: '../../../tmp/vite-cache/web-shell',

    resolve: {
      alias: {
        '@': path.resolve(import.meta.dirname, './src')
      },
      extensions: ['.mjs', '.js', '.ts', '.jsx', '.tsx', '.json']
    },

    plugins: [
      createDevelopmentRegistryPlugin(),
      lazyPlugins(() =>
        createFrontendPlugins({
          rootDir,
          sourceRoot: path.dirname(rootDir),
          command,
          entry: 'src/main.tsx',
          target: 'shell',
          entryOnly: true,
          autoImports: [
            'react',
            'react-router-dom',
            {
              'react-redux': ['useDispatch', 'useSelector'],
              '@reduxjs/toolkit': ['createSlice', 'createAsyncThunk', 'createSelector']
            }
          ],
          mode,
          compress: env.VITE_BUILD_COMPRESS
        })
      ),
      createGatewayDevProxyPlugin({
        apiPrefix,
        apiTarget,
        gatewayHost: new URL(apiTarget).hostname,
        stripApiPrefix,
        agent: gatewayAgent
      }),
      createIconCachePlugin(),
      createSharedRuntimeServePlugin()
    ].filter(Boolean),

    server: {
      host: env.VITE_APP_HOST || '0.0.0.0',
      allowedHosts: [env.VITE_APP_HOST || 'localhost'],
      port: Number(env.VITE_APP_PORT) || 3000,
      strictPort: true,
      open: false,
      https: useDevHttps ? createWebHttpsOptions(env, rootDir) : undefined
    },

    preview: {
      host: env.VITE_APP_HOST || '0.0.0.0',
      allowedHosts: env.VITE_APP_HOST ? [env.VITE_APP_HOST] : [],
      port: Number(env.VITE_APP_PORT) || 3000,
      strictPort: true,
      https: createWebHttpsOptions(env, rootDir),
      proxy: remotePreviewProxy
    },

    css: {
      preprocessorOptions: {
        scss: {
          silenceDeprecations: ['legacy-js-api']
        }
      }
    },

    build: {
      outDir: 'dist',
      ...frontendBuild,
      rolldownOptions: {
        output: {
          ...(Array.isArray(frontendBuild.rolldownOptions?.output) ? frontendBuild.rolldownOptions.output[0] : frontendBuild.rolldownOptions?.output),
          manualChunks(id) {
            if (id.includes('node_modules')) {
              if (id.includes('react') || id.includes('react-dom')) {
                return 'vendor';
              }
              if (id.includes('react-router')) {
                return 'router';
              }
              if (id.includes('@reduxjs') || id.includes('react-redux')) {
                return 'redux';
              }
              if (id.includes('@radix-ui')) {
                return 'ui';
              }
            }
          }
        }
      },
      chunkSizeWarningLimit: 1000
    },

    optimizeDeps: {
      include: ['react', 'react-dom', 'react-router-dom', '@reduxjs/toolkit', 'react-redux', 'axios', 'lucide-react']
    }
  };
});
