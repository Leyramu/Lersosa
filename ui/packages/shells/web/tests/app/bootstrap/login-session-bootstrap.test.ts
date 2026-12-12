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

import {afterEach, expect, test, vi} from 'vite-plus/test';
import {authStorage} from '@lersosa/authentication/session';
import {createTestApplication} from './fixtures';

const apps: ReturnType<typeof createTestApplication>[] = [];
afterEach(() => {
    for (const app of apps.splice(0)) app.dispose();
    authStorage.clearSession();
    vi.restoreAllMocks();
});

function host() {
    const app = createTestApplication();
    apps.push(app);
    return app;
}

test('login stores the new session before protected BFF bootstrap requests', async () => {
    const app = host();
    const requests: string[] = [];
    vi.spyOn(app.transport.request, 'post').mockImplementation(async (url: string) => {
        if (url.includes('/auth/')) return {accessToken: 'fresh-token'} as never;
        requests.push(url);
        throw new Error('BFF not ready');
    });
    await app.service.login({
        tenantId: '315428890103255039',
        username: 'admin',
        password: 'secret',
        code: '1234',
        captchaId: 'captcha'
    });
    expect(authStorage.getToken()).toBe('fresh-token');
    expect(requests).toEqual([]);
});
test('session validation uses the verified tenant for protected requests', async () => {
    const app = host();
    const tenants: string[] = [];
    authStorage.setSession({
        token: 'fresh-token',
        auth: {accessToken: 'fresh-token'},
        user: {tenantId: 'from-form', username: 'admin', roles: [], permissions: []}
    });
    vi.spyOn(app.transport.request, 'post').mockResolvedValue({
        valid: true,
        tenantId: 'from-token',
        username: 'admin'
    } as never);
    const post = app.bindings.remotes.runtime.request.post;
    vi.spyOn(app.bindings.remotes.runtime.request, 'post').mockImplementation((url, body, options) => {
        if (url.includes('/auth/')) return post(url, body, options);
        tenants.push(authStorage.getTenantId());
        return Promise.reject(new Error('lookup unavailable'));
    });
    const user = await app.service.refreshLoginUser();
    expect(tenants).toEqual(['from-token']);
    expect(user?.tenantId).toBe('from-token');
});
test('an obsolete validation response cannot erase a newer login', async () => {
    const app = host();
    authStorage.setSession({
        token: 'old',
        auth: {accessToken: 'old'},
        user: {tenantId: 'old', username: 'admin', roles: [], permissions: []}
    });
    let reject: (error: Error) => void = () => {
    };
    vi.spyOn(app.transport.request, 'post').mockImplementation(
        () =>
            new Promise((_resolve, no) => {
                reject = no;
            }) as never
    );
    const pending = app.service.refreshLoginUser().catch(() => undefined);
    authStorage.setSession({
        token: 'new',
        auth: {accessToken: 'new'},
        user: {tenantId: 'new', username: 'admin', roles: [], permissions: []}
    });
    reject(new Error('old validation failed'));
    await pending;
    expect(authStorage.getToken()).toBe('new');
    expect(authStorage.getTenantId()).toBe('new');
});
test('a validation transport outage does not directly erase the stored session', async () => {
    const app = host();
    authStorage.setSession({
        token: 'current',
        auth: {accessToken: 'current'},
        user: {tenantId: 'tenant', username: 'admin', roles: [], permissions: []}
    });
    vi.spyOn(app.transport.request, 'post').mockRejectedValue(new Error('network unavailable'));
    await app.service.refreshLoginUser().catch(() => undefined);
    expect(authStorage.getToken()).toBe('current');
});
