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

import {expect, test} from 'vite-plus/test';
import {existsSync, readFileSync} from 'node:fs';
import {resolve} from 'node:path';

const ui = resolve(import.meta.dirname, '..');
const root = resolve(ui, '../../..');
test('resource locale consumers retain their named export alongside UI registrations', async () => {
    const locales = await import('../src/locales');
    expect('localeResources' in locales).toBe(true);
});
test('host pages and authentication bindings are not published as UI primitives', () => {
    const {exports: entries, dependencies} = JSON.parse(readFileSync(resolve(ui, 'package.json'), 'utf8'));
    for (const key of [
        './pages/login',
        './pages/register',
        './pages/profile',
        './pages/home',
        './registration-hook',
        './auth-page-model',
        './credential-hooks'
    ])
        expect(entries[key], key).toBeUndefined();
    expect(dependencies['@lersosa/authentication']).toBeUndefined();
    expect(existsSync(resolve(ui, 'src/pages'))).toBe(false);
});
test('resource capabilities are part of one UI workspace and retain narrow public entries', () => {
    expect(existsSync(resolve(root, 'packages/ui/web-resource-kit/package.json'))).toBe(false);
    const {exports: entries} = JSON.parse(readFileSync(resolve(ui, 'package.json'), 'utf8'));
    for (const key of ['./data-table', './data-pager', './resource-management', './resource-state', './page-provider', './model', './lib']) {
        const entry = typeof entries[key] === 'string' ? entries[key] : entries[key].default;
        expect(typeof entry, key).toBe('string');
        expect(existsSync(resolve(ui, entry)), key).toBe(true);
    }
    const entry = readFileSync(resolve(ui, 'src/index.ts'), 'utf8');
    expect(entry).not.toMatch(/resources|pages|credentials/);
});
test('the module loader consumes the existing runtime instead of owning service factories', () => {
    const shell = resolve(root, 'packages/shells/web/src');
    const loader = readFileSync(resolve(shell, 'features/remotes/state/store.ts'), 'utf8');
    expect(loader).not.toMatch(/function createWebRuntimeAdapters|createShellAuthentication|createWebGraphQLRuntime|createRuntimeConfigService/);
    expect(existsSync(resolve(shell, 'app/bootstrap/createPlatformRuntime.ts'))).toBe(true);
});
test('the Shell consumes the platform entry without retaining copied page controllers', () => {
    const shell = resolve(root, 'packages/shells/web/src');
    expect(existsSync(resolve(shell, 'app/session'))).toBe(false);
    const bootstrap = readFileSync(resolve(shell, 'app/bootstrap/createShellApplication.ts'), 'utf8');
    expect(bootstrap).toMatch(/createAuthenticationEntry\(\s*service/);
    const view = readFileSync(resolve(shell, 'features/identity/components/LoginForm/LoginForm.tsx'), 'utf8');
    expect(view).not.toMatch(/PageBindings|useLoginPage|loadAuthBootstrap/);
});
