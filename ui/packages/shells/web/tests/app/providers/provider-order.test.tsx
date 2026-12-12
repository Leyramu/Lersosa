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

import type * as MockModule0 from 'react-router-dom';
import {useInRouterContext} from 'react-router-dom';
import type * as MockModule1 from '../../../src/features/identity';
import type * as MockModule2 from '../../../src/features/navigation';
import type * as MockModule3 from '../../../src/features/notifications';
import type * as MockModule4 from '../../../src/features/remotes';
import type * as MockModule5 from '../../../src/features/preferences';
import {expect, test, vi} from 'vite-plus/test';
import {createElement, type ReactNode, useContext} from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {useStore} from 'react-redux';
import {ConfigProvider} from 'antd';
import {createInstance} from 'i18next';
import enUS from 'antd/locale/en_US';
import {createShellStore} from '../../../src/app/store/createStore';
import {AppProviders} from '../../../src/app/providers/AppProviders';
import type {ShellBindings} from '../../../src/app/bootstrap';

const fixture = vi.hoisted(() => ({scopes: [] as unknown[]}));
vi.mock('react-router-dom', async (original) => {
    const library = await original<typeof MockModule0>();
    return {
        ...library,
        BrowserRouter: ({children}: { children: ReactNode }) => createElement(library.MemoryRouter, null, children)
    };
});
vi.mock('../../../src/features/identity', async (original) => ({
    ...(await original<typeof MockModule1>()),
    IdentityProvider: ({children}: {
        children: ReactNode
    }) => createElement('div', {'data-owner': 'identity'}, children),
    useIdentity: () => ({
        user: {userId: 'u', username: 'member'},
        tenantId: 't',
        revision: 7,
        session: {isAuthenticated: true},
        token: 'private-token'
    })
}));
vi.mock('../../../src/features/navigation', async (original) => ({
    ...(await original<typeof MockModule2>()),
    NavigationProvider: ({children, scope}: { children: ReactNode; scope: unknown }) => {
        fixture.scopes.push(scope);
        return createElement('div', {'data-owner': 'navigation'}, children);
    }
}));
vi.mock('../../../src/features/notifications', async (original) => ({
    ...(await original<typeof MockModule3>()),
    NotificationsProvider: ({children, scope}: { children: ReactNode; scope: unknown }) => {
        fixture.scopes.push(scope);
        return createElement('div', {'data-owner': 'notifications'}, children);
    }
}));
vi.mock('../../../src/features/remotes', async (original) => ({
    ...(await original<typeof MockModule4>()),
    RemotesProvider: ({children, scope}: { children: ReactNode; scope: unknown }) => {
        fixture.scopes.push(scope);
        return createElement('div', {'data-owner': 'remotes'}, children);
    }
}));
vi.mock('../../../src/features/preferences', async (original) => ({
    ...(await original<typeof MockModule5>()),
    PreferencesProvider: ({children}: {
        children: ReactNode
    }) => createElement('div', {'data-owner': 'preferences'}, children),
    useLocale: () => ({currentLocale: 'en-US', antdLocale: enUS}),
    useWebTheme: () => undefined
}));
vi.mock('../../../src/app/router/AccessBoundary', () => ({
    AccessBoundary: ({children}: {
        children: ReactNode
    }) => children
}));
test('composes actual Redux, Ant Design and Router contexts around independent host providers', () => {
    fixture.scopes = [];
    const store = createShellStore();
    const bindings = {
        store: store.store,
        i18n: createInstance(),
        identity: {},
        navigation: {},
        notifications: {},
        remotes: {},
        preferences: {},
        environment: {values: {VITE_APP_CLIENT_ID: 'web-client'}},
        workspace: {}
    } as unknown as ShellBindings;

    function Probe() {
        expect(useStore()).toBe(store.store);
        expect(useInRouterContext()).toBe(true);
        expect(useContext(ConfigProvider.ConfigContext).locale?.locale).toBe('en');
        return createElement('p', null, 'composed');
    }

    const html = renderToStaticMarkup(createElement(AppProviders, {bindings}, createElement(Probe)));
    const owners = [...html.matchAll(/data-owner="([^"]+)"/g)].map((match) => match[1]);
    expect(owners).toEqual(['preferences', 'identity', 'navigation', 'notifications', 'remotes']);
    expect(fixture.scopes).toEqual(Array.from({length: 3}, () => ({
        userId: 'u',
        tenantId: 't',
        clientId: 'web-client',
        revision: 7
    })));
    expect(html).not.toContain('private-token');
    store.dispose();
});
