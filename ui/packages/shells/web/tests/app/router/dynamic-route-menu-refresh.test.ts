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
import {readFileSync} from 'node:fs';
import {createTestApplication} from '../bootstrap/fixtures';
import type {AuthenticationService} from '@lersosa/authentication';

test('router consumes navigation readiness and does not own menu queries or cache', () => {
    const source = readFileSync(new URL('../../../src/app/router/index.tsx', import.meta.url), 'utf8');
    expect(source).toContain('navigation.ready');
    expect(source).toContain('<DatabaseRouteFallback menus={menus} ready={menusReady} />');
    expect(source).not.toMatch(/readNavigationResources|loadPermissionMenus|getCachedPermissionMenus|readAnnouncements/);
});
test('navigation store owns forced refresh and scope changes', () => {
    const source = readFileSync(new URL('../../../src/features/navigation/state/store.ts', import.meta.url), 'utf8');
    expect(source).toContain('async setScope');
    expect(source).toContain('ports.readMenus(scope, force)');
    expect(source).not.toMatch(/getWebRuntime|react-router/);
});
test('menu loading still uses the tenant-aware BFF GraphQL aggregation', async () => {
    const user = {userId: 'u', tenantId: 't', username: 'u', roles: [], permissions: []};
    const service = {
        getToken: () => 'token',
        getTenantId: () => 't',
        getSessionUser: () => user,
        getLoginUser: () => user,
        isLoggedIn: () => true,
        ensureAccessToken: async () => {
        }
    } as unknown as AuthenticationService;
    const app = createTestApplication({createAuthentication: () => service});
    const post = vi.spyOn(app.transport.request, 'post').mockResolvedValue({
        data: {
            menus: {
                rows: [],
                total: 0
            }
        }
    } as never);
    try {
        await app.bindings.navigation.readMenus({userId: 'u', tenantId: 't', clientId: 'web', revision: 0}, true);
        expect(String(post.mock.calls[0][0]).endsWith('/system/menu/graphql')).toBe(true);
        expect(post.mock.calls[0][1]).toMatchObject({
            variables: expect.objectContaining({
                navigation: true,
                page: 1,
                pageSize: 500
            })
        });
    } finally {
        app.dispose();
    }
});
