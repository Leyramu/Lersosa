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

import {expect, test, vi} from 'vite-plus/test';
import type {IncomingMessage, ServerResponse} from 'node:http';
import {createServer} from 'node:http';
import {PassThrough} from 'node:stream';
import {readFileSync} from 'node:fs';
import {resolve} from 'node:path';
import {loadEnv, type Plugin, type PreviewServer} from 'vite-plus';
import * as remoteArtifacts from '@lersosa/tooling-workspace/microfrontends/collect-remotes';
import shellConfig, {createGatewayProxyMiddleware} from '../../vite.config';

test('browser cancellation closes an in-flight upstream SSE connection', async () => {
    let cancelled: (() => void) | undefined;
    const upstreamClosed = new Promise<void>((resolve) => {
        cancelled = resolve;
    });
    const upstream = createServer((_request, response) => {
        response.writeHead(200, {'Content-Type': 'text/event-stream'});
        response.write('event: next\ndata: {}\n\n');
        response.once('close', () => cancelled?.());
    });
    await new Promise<void>((resolve) => upstream.listen(0, '127.0.0.1', resolve));
    const address = upstream.address();
    if (!address || typeof address === 'string') throw new Error('Missing upstream listener');
    const middleware = createGatewayProxyMiddleware({
        apiPrefix: '/api',
        apiTarget: `http://127.0.0.1:${address.port}`,
        stripApiPrefix: true
    });
    const proxy = createServer((request, response) => middleware(request, response, () => response.end()));
    await new Promise<void>((resolve) => proxy.listen(0, '127.0.0.1', resolve));
    const proxyAddress = proxy.address();
    if (!proxyAddress || typeof proxyAddress === 'string') throw new Error('Missing proxy listener');
    const controller = new AbortController();
    let timeout: ReturnType<typeof setTimeout> | undefined;
    try {
        const response = await fetch(`http://127.0.0.1:${proxyAddress.port}/api/ai/chat/graphql`, {signal: controller.signal});
        await response.body?.getReader().read();
        controller.abort();
        await Promise.race([
            upstreamClosed,
            new Promise<never>((_resolve, reject) => {
                timeout = setTimeout(() => reject(new Error('Upstream SSE was not cancelled')), 500);
            })
        ]);
    } finally {
        clearTimeout(timeout);
        proxy.closeAllConnections();
        upstream.closeAllConnections();
        await Promise.all([
            new Promise<void>((resolve) => proxy.close(() => resolve())),
            new Promise<void>((resolve) => upstream.close(() => resolve()))
        ]);
    }
});

test.each(['development', 'production'] as const)('%s serves its Web deployment registry from the matching artifacts', async (mode) => {
    const artifact = {
        kind: 'admin',
        audiences: ['web'],
        name: 'system',
        packageName: '@lersosa/module-system',
        sourceDir: '/source',
        distDir: '/dist',
        outputDir: '/output',
        entry: '/remotes/system/remote.js',
        hasDist: true
    } as const;
    const discover = vi.spyOn(remoteArtifacts, 'discoverRemoteArtifacts').mockResolvedValue([
        {...artifact, audiences: ['web']},
        {...artifact, name: 'mobile', audiences: ['mobile']}
    ]);
    const built = vi.spyOn(remoteArtifacts, 'createRemoteRegistry').mockResolvedValue([]);
    const source = vi.spyOn(remoteArtifacts, 'createSourceRemoteRegistry').mockResolvedValue([]);
    try {
        const config = typeof shellConfig === 'function' ? shellConfig({
            command: 'serve',
            mode,
            isPreview: mode === 'production'
        }) : shellConfig;
        const plugin = config.plugins?.find(
            (item) => !!item && typeof item === 'object' && 'name' in item && item.name === 'lersosa-web-deployment-registry'
        ) as Plugin;
        const configure = mode === 'production' ? plugin.configurePreviewServer : plugin.configureServer;
        expect(typeof configure).toBe('function');
        let handler: ((request: IncomingMessage, response: ServerResponse) => void) | undefined;
        (configure as (server: PreviewServer) => void)({
            middlewares: {
                use: (route: string, middleware: typeof handler) => {
                    expect(route).toBe('/remotes/remote-registry.json');
                    handler = middleware;
                }
            }
        } as unknown as PreviewServer);
        if (!handler) throw new Error('Registry middleware was not installed');
        const middleware = handler;
        const body = await new Promise<string>((resolveBody) =>
            middleware({} as IncomingMessage, {
                setHeader: () => {
                }, end: resolveBody
            } as unknown as ServerResponse)
        );
        expect(JSON.parse(body)).toEqual([]);
        expect(discover).toHaveBeenCalledOnce();
        expect(mode === 'production' ? built : source).toHaveBeenCalledWith([{...artifact, audiences: ['web']}]);
        expect(mode === 'production' ? source : built).not.toHaveBeenCalled();
    } finally {
        vi.restoreAllMocks();
    }
});

test('preview registry failures return a safe response without filesystem or certificate details', async () => {
    const failure = new Error('D:/private/server-key.pem passphrase=private-value');
    vi.spyOn(remoteArtifacts, 'discoverRemoteArtifacts').mockRejectedValue(failure);
    const log = vi.spyOn(console, 'error').mockImplementation(() => {
    });
    try {
        const config = typeof shellConfig === 'function' ? shellConfig({
            command: 'serve',
            mode: 'production',
            isPreview: true
        }) : shellConfig;
        const plugin = config.plugins?.find(
            (item) => !!item && typeof item === 'object' && 'name' in item && item.name === 'lersosa-web-deployment-registry'
        ) as Plugin;
        let handler: ((request: IncomingMessage, response: ServerResponse) => void) | undefined;
        (plugin.configurePreviewServer as (server: PreviewServer) => void)({
            middlewares: {
                use: (_route: string, middleware: typeof handler) => {
                    handler = middleware;
                }
            }
        } as unknown as PreviewServer);
        if (!handler) throw new Error('Registry middleware was not installed');
        const middleware = handler;
        const response = {
            statusCode: 200, setHeader: () => {
            }, end: (_body: string) => {
            }
        };
        const body = await new Promise<string>((resolveBody) => {
            response.end = resolveBody;
            middleware({} as IncomingMessage, response as unknown as ServerResponse);
        });
        expect(response.statusCode).toBe(503);
        expect(JSON.parse(body)).toEqual({message: 'Remote registry is unavailable'});
        expect(body).not.toContain('private');
        expect(log).toHaveBeenCalledWith('[deployment-registry]', failure);
    } finally {
        vi.restoreAllMocks();
    }
});

test('production preview proxies declared entry paths to verified mTLS origins', () => {
    vi.stubEnv('VITE_WEB_REMOTE_SYSTEM_ORIGIN', 'https://web.leyramu.top:4115/remote.js');
    vi.stubEnv('VITE_WEB_REMOTE_SYSTEM_ENTRY', '/remotes/actual-system/remote.js');
    try {
        const config = typeof shellConfig === 'function' ? shellConfig({
            command: 'serve',
            mode: 'production',
            isPreview: true
        }) : shellConfig;
        const proxy = config.preview?.proxy?.['/remotes/actual-system/'] as {
            target: string;
            rewrite: (path: string) => string;
            agent: { options: { ca?: unknown; cert?: unknown; key?: unknown; rejectUnauthorized?: boolean } };
        };
        expect(proxy).toBeDefined();
        expect(proxy.target).toBe('https://web.leyramu.top:4115');
        expect(proxy.rewrite('/remotes/actual-system/remote.js?version=1')).toBe('/remote.js?version=1');
        expect(proxy.rewrite('/remotes/actual-system/assets/page.js')).toBe('/assets/page.js');
        expect(proxy.agent.options.ca).toBeDefined();
        expect(proxy.agent.options.cert).toBeDefined();
        expect(proxy.agent.options.key).toBeDefined();
        expect(proxy.agent.options.rejectUnauthorized).not.toBe(false);
        expect(config.preview?.host).toBe('web.leyramu.top');
        expect(config.preview?.allowedHosts).toContain('web.leyramu.top');
        expect(config.preview?.strictPort).toBe(true);
        expect(config.preview?.https?.requestCert).not.toBe(true);
    } finally {
        vi.unstubAllEnvs();
    }
});

test('preview routes do not mistake a sibling module for the System prefix', () => {
    vi.stubEnv('VITE_WEB_REMOTE_SYSTEM_ENTRY', '/remotes/system/remote.js');
    vi.stubEnv('VITE_WEB_REMOTE_SYSTEM_STORAGE_ENTRY', '/remotes/oss/remote.js');
    try {
        const config = typeof shellConfig === 'function' ? shellConfig({
            command: 'serve',
            mode: 'production',
            isPreview: true
        }) : shellConfig;
        const contexts = Object.keys(config.preview?.proxy ?? {});
        expect(contexts.find((context) => '/remotes/oss/remote.js'.startsWith(context))).toBe('/remotes/oss/');
        expect(contexts.find((context) => '/remotes/system/remote.js'.startsWith(context))).toBe('/remotes/system/');
    } finally {
        vi.unstubAllEnvs();
    }
});

test('resolves shell env and TLS from its package when invoked from the UI root', async () => {
    const shellRoot = resolve(import.meta.dirname, '../..');
    const cwd = vi.spyOn(process, 'cwd').mockReturnValue(resolve(shellRoot, '../../..'));
    expect(process.cwd()).not.toBe(shellRoot);
    const env = loadEnv('development', shellRoot, '');
    // Project env injection must not hide a config that reads from the wrong cwd.
    for (const name of Object.keys(env).filter((key) => key.startsWith('VITE_') || key === 'TLS_KEY_PASSPHRASE')) vi.stubEnv(name, undefined);
    try {
        const config = typeof shellConfig === 'function' ? shellConfig({
            command: 'serve',
            mode: 'development'
        }) : shellConfig;
        expect(config.server?.host).toBe(env.VITE_APP_HOST || '0.0.0.0');
        expect(config.server?.port).toBe(Number(env.VITE_APP_PORT) || 3000);
        expect(config.base).toBe(env.VITE_APP_BASE_PATH || '/');
        if (env.VITE_APP_DEV_HTTPS === 'true') {
            const tls = config.server?.https;
            expect(Buffer.isBuffer(tls?.cert) && tls.cert.equals(readFileSync(resolve(shellRoot, 'certs/lersosa-web-server-cert.pem')))).toBe(true);
            expect(Buffer.isBuffer(tls?.key) && tls.key.equals(readFileSync(resolve(shellRoot, 'certs/lersosa-web-server-key.pem')))).toBe(true);
        }
    } finally {
        vi.unstubAllEnvs();
        cwd.mockRestore();
    }
});

test('strips HTTP/1 connection headers before forwarding a gateway response', async () => {
    const upstream = createServer((_request, response) => {
        response.writeHead(200, {
            connection: 'keep-alive, x-hop',
            'x-hop': 'private',
            'alt-svc': 'h3=":8443"',
            'content-type': 'application/json'
        });
        response.end('{"ok":true}');
    });
    await new Promise<void>((resolve) => upstream.listen(0, '127.0.0.1', resolve));
    const address = upstream.address() as { port: number };
    const middleware = createGatewayProxyMiddleware({
        apiPrefix: '/api',
        apiTarget: `http://127.0.0.1:${address.port}`,
        stripApiPrefix: true
    });
    const request = Object.assign(new PassThrough(), {url: '/api/test', method: 'GET', headers: {}});
    const response = new PassThrough();
    let headers: Record<string, unknown> = {};
    Object.assign(response, {
        writeHead: (_status: number, values: Record<string, unknown>) => {
            headers = values;
        }
    });
    try {
        const body = new Promise<string>((resolve) => {
            let data = '';
            response.on('data', (chunk) => {
                data += chunk;
            });
            response.on('end', () => resolve(data));
        });
        middleware(request as unknown as IncomingMessage, response as unknown as ServerResponse, () => {
        });
        request.end();
        expect(await body).toBe('{"ok":true}');
        expect(headers['content-type']).toBe('application/json');
        for (const name of ['connection', 'transfer-encoding', 'x-hop', 'alt-svc']) expect(headers[name]).toBeUndefined();
    } finally {
        upstream.closeAllConnections();
        await new Promise<void>((resolve) => upstream.close(() => resolve()));
    }
});
