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
import {readFileSync} from 'node:fs';
import path from 'node:path';
import {createWebHttpsOptions} from '@lersosa/tooling-vite';
import {compressionOutputPath, createObfuscator, shouldObfuscateChunk} from '@lersosa/tooling-vite/plugins';
import {loadConfigFromFile, resolveConfig} from 'vite-plus';

const context = {rootDir: 'D:/project', target: 'shell' as const, entryOnly: true};

describe('build plugins', () => {
    test('creates output-relative compression paths on Windows', () => {
        const outputRoot = path.join('D:', 'repo', 'dist');
        const file = path.join(outputRoot, 'assets', 'index.js');
        expect(compressionOutputPath(outputRoot, file, '.gz')).toBe('assets/index.js.gz');
    });

    test('enables build-only plugins through the existing production mode', async () => {
        const configFile = path.join(import.meta.dirname, '../../vite.config.ts');
        const production = await resolveConfig({configFile, mode: 'production'}, 'build');
        const development = await resolveConfig({configFile, mode: 'development'}, 'build');
        expect(production.plugins.map((plugin) => plugin.name)).toContain('lersosa-obfuscator');
        expect(development.plugins.map((plugin) => plugin.name)).not.toContain('lersosa-obfuscator');
    });

    test('runs obfuscation at the generated chunk stage', () => {
        const plugin = createObfuscator(context);

        expect(plugin).toMatchObject({
            name: 'lersosa-obfuscator',
            apply: 'build'
        });
        expect(plugin.transform).toBeUndefined();
        expect(typeof plugin.generateBundle).toBe('function');
    });

    test('obfuscates the application entry chunk while preserving vendor and route chunks', () => {
        expect(
            shouldObfuscateChunk(
                {
                    fileName: 'assets/index-a1b2c3.js',
                    facadeModuleId: 'D:/project/src/main.tsx',
                    moduleIds: ['D:/project/src/main.tsx']
                },
                context
            )
        ).toBe(true);
        expect(
            shouldObfuscateChunk(
                {
                    fileName: 'assets/vendor.js',
                    facadeModuleId: null,
                    moduleIds: ['D:/project/node_modules/react/index.js']
                },
                context
            )
        ).toBe(false);
        expect(
            shouldObfuscateChunk(
                {
                    fileName: 'assets/UserPage-a1b2c3.js',
                    facadeModuleId: 'D:/project/packages/modules/system/src/features/user/pages/UserPage.tsx',
                    moduleIds: ['D:/project/packages/modules/system/src/features/user/pages/UserPage.tsx']
                },
                context
            )
        ).toBe(false);
    });

    test('uses production mode for minification with console and debugger stripping', async () => {
        const loaded = await loadConfigFromFile({
            command: 'build',
            mode: 'production'
        }, path.join(import.meta.dirname, '../../vite.config.ts'));
        expect(loaded?.config.build).toMatchObject({
            sourcemap: false,
            minify: 'oxc',
            cssMinify: true,
            rolldownOptions: {
                output: {
                    minify: {
                        compress: {dropConsole: true, dropDebugger: true},
                        codegen: {legalComments: 'inline'}
                    }
                }
            }
        });
    });

    test('uses server TLS certificates for dev and preview servers', () => {
        const viteConfig = readFileSync(path.join(import.meta.dirname, '../../vite.config.ts'), 'utf8');
        const certs = path.join(import.meta.dirname, '../../certs');
        const https = createWebHttpsOptions(
            {
                TLS_KEY_PASSPHRASE: 'test-passphrase',
                VITE_APP_HTTPS_CERT: 'certs/lersosa-web-server-cert.pem',
                VITE_APP_HTTPS_KEY: 'certs/lersosa-web-server-key.pem'
            },
            path.join(import.meta.dirname, '../..')
        );

        expect(https.ca).toEqual(readFileSync(path.join(certs, 'lersosa-ca-cert.pem')));
        expect(https.cert).toEqual(readFileSync(path.join(certs, 'lersosa-web-server-cert.pem')));
        expect(https.key).toEqual(readFileSync(path.join(certs, 'lersosa-web-server-key.pem')));
        expect(https.passphrase).toBe('test-passphrase');
        expect(viteConfig).toContain('https: useDevHttps ? createWebHttpsOptions(env, rootDir) : undefined');
        expect(viteConfig).toContain('https: createWebHttpsOptions(env, rootDir)');
    });

    test('proxies API requests through the gateway in both dev and preview servers', () => {
        const viteConfig = readFileSync(path.join(import.meta.dirname, '../../vite.config.ts'), 'utf8');

        expect(viteConfig).toContain('configureServer(server: ViteDevServer)');
        expect(viteConfig).toContain('configurePreviewServer(server: PreviewServer)');
        expect(viteConfig).toContain('createGatewayProxyMiddleware(options)');
    });

    test('development build retains source maps and diagnostics', async () => {
        const loaded = await loadConfigFromFile({
            command: 'build',
            mode: 'development'
        }, path.join(import.meta.dirname, '../../vite.config.ts'));
        expect(loaded?.config.build).toMatchObject({sourcemap: true, minify: false, cssMinify: false});
    });

    test('metadata loading does not create ESLint auto-import configuration', async () => {
        await loadConfigFromFile({
            command: 'build',
            mode: 'production'
        }, path.join(import.meta.dirname, '../../vite.config.ts'));
        const {existsSync} = await import('node:fs');
        expect(existsSync(path.join(import.meta.dirname, '../../.eslintrc-auto-import.json'))).toBe(false);
    });
});
