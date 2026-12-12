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

import {describe, expect, test, vi} from 'vite-plus/test';
import {readFileSync} from 'node:fs';
import {resolve} from 'node:path';
import type * as ReactModule from 'react';
import {createElement} from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import type * as RouterModule from 'react-router-dom';
import {MemoryRouter} from 'react-router-dom';
import type {AuthenticationService} from '@lersosa/authentication';
import {type AuthenticationEntryState, createAuthenticationEntry, type EntryLogin} from '@lersosa/authentication/entry';

import DynamicAppRoutes from '../../../src/app/router/index';
import {resolveAuthenticatedRedirect} from '../../../src/app/router/routes';

const fixture = vi.hoisted(() => ({
    navigate: vi.fn(),
    tokenPresent: false,
    pending: false,
    registerTenant: undefined as string | undefined,
    registerVisible: undefined as boolean | undefined,
    submitLogin: undefined as undefined | ((values: EntryLogin) => Promise<boolean>),
    entry: undefined as ReturnType<typeof createAuthenticationEntry> | undefined,
    effects: [] as Array<() => void | (() => void)>
}));
vi.mock('react', async (original) => ({
    ...(await original<typeof ReactModule>()),
    useEffect: (effect: () => void | (() => void)) => {
        fixture.effects.push(effect);
    }
}));
vi.mock('react-router-dom', async (original) => ({
    ...(await original<typeof RouterModule>()),
    useNavigate: () => fixture.navigate
}));
vi.mock('../../../src/features/preferences/model/locale', () => ({useLocale: () => ({t: (key: string) => key})}));
vi.mock('../../../src/features/identity', async (original) => ({
    ...(await original()),
    useIdentity: () => ({
        entry: fixture.entry,
        state: fixture.entry?.getSnapshot(),
        hasToken: fixture.tokenPresent,
        user: {}
    })
}));
vi.mock('../../../src/features/navigation', async (original) => ({
    ...(await original()),
    useNavigation: () => ({
        menus: [], ready: true, refresh: async () => {
        }
    })
}));
vi.mock('../../../src/features/remotes', async (original) => ({
    ...(await original()),
    useRemotes: () => ({
        retry: async () => {
        }
    })
}));
vi.mock('../../../src/app/router/WorkspaceRoute', () => ({WorkspaceRoute: () => null}));
vi.mock('../../../src/features/identity/components/AccountProfile/AccountProfile', () => ({default: () => null}));
vi.mock('../../../src/features/identity/components/LoginForm/LoginForm', () => ({
    default: ({onSubmit, pending}: { onSubmit: typeof fixture.submitLogin; pending: boolean }) => {
        fixture.submitLogin = onSubmit;
        fixture.pending = pending;
        return null;
    }
}));
vi.mock('../../../src/features/identity/components/RegisterForm/RegisterForm', () => ({
    default: ({state, visible = true}: { state: AuthenticationEntryState; visible?: boolean }) => {
        fixture.registerTenant = state.tenantId;
        fixture.registerVisible = visible;
        return visible ? createElement('div', null, 'Registration form') : null;
    }
}));

function createHost(enabled = true) {
    const service = {
        isLoggedIn: () => fixture.tokenPresent,
        getRememberedLogin: () => ({username: '', password: '', rememberMe: false}),
        saveRememberedLogin: () => {
        },
        loadAuthBootstrap: async () => ({
            captcha: {captchaEnabled: false},
            tenantEnabled: true,
            tenants: [{tenantId: '42', companyName: 'Tenant'}]
        }),
        login: async () => {
            fixture.tokenPresent = true;
            return {} as never;
        },
        register: async () => {
        },
        getSocialAuthorizationUrl: async () => ''
    } as unknown as AuthenticationService;
    const policy = vi.fn(async (_tenant?: string) => enabled);
    const entry = createAuthenticationEntry(service, {readRegistrationAccess: policy});
    fixture.entry = entry;
    const bindings = {
        eventTarget: new EventTarget(), browser: {
            openAuthorization: () => {
            }
        }
    };
    const render = (path: string) =>
        renderToStaticMarkup(createElement(MemoryRouter, {initialEntries: [path]}, createElement(DynamicAppRoutes, {bindings: bindings as never})));
    const mount = async (path: string) => {
        fixture.effects = [];
        render(path);
        fixture.effects[0]();
        await vi.waitFor(() => expect(entry.getSnapshot().registration.ready).toBe(true));
        return render(path);
    };
    return {entry, policy, mount, render};
}

const loginSource = readFileSync(resolve(import.meta.dirname, '../../../src/features/identity/components/LoginForm/LoginForm.tsx'), 'utf8');
describe('authentication route bindings', () => {
    test.each([
        ['', '/app/dashboard'],
        ['?redirect=%2Fapp%2Fsystem%2Fuser%3Fpage%3D2%23detail', '/app/system/user?page=2#detail'],
        ['?redirect=https%3A%2F%2Fexample.test%2Fapp', '/app/dashboard'],
        ['?redirect=%2F%2Fexample.test%2Fapp', '/app/dashboard'],
        ['?redirect=%2Flogin', '/app/dashboard'],
        ['?redirect=%2Fapplication', '/app/dashboard'],
        ['?redirect=%2Fapp%2F..%2Flogin', '/app/dashboard'],
        ['?redirect=%2Fapp%2F%5Cevil.test', '/app/dashboard']
    ])('resolves only protected same-site login targets: %s', (search, expected) => expect(resolveAuthenticatedRedirect(search)).toBe(expected));

    test.each(['', '?redirect=%2Fapp%2Fsystem%2Fuser%3Fpage%3D2%23detail'])(
        'login stays on the public route until session and remotes are ready: %s',
        async (search) => {
            fixture.navigate.mockClear();
            fixture.tokenPresent = false;
            const host = createHost();
            try {
                await host.mount('/login' + search);
                const submit = fixture.submitLogin;
                if (!submit) throw new Error('The login route did not bind a submit event');
                expect(await submit({username: 'u', password: 'p', rememberMe: false})).toBe(true);
                expect(fixture.navigate).toHaveBeenCalledExactlyOnceWith('/login' + search, {replace: true});
                host.render('/login' + search);
                expect(fixture.pending).toBe(true);
            } finally {
                host.entry.dispose();
            }
        }
    );
    test('remembered credentials are supplied as initial values and never replayed by bootstrap', () => {
        expect(loginSource).toContain('initialValues={initialValues}');
        expect(loginSource).not.toContain('form.setFieldsValue');
    });
    test('captcha refresh remains keyboard-accessible', () => {
        expect(loginSource).toContain('<button');
        expect(loginSource).toContain("aria-label={t('login.refreshCaptcha')}");
    });
    test('social buttons emit host events rather than calling an authentication service', () => {
        expect(loginSource).toContain("onSocial('github')");
        expect(loginSource).toContain("onSocial('gitee')");
        expect(loginSource).not.toMatch(/getSocialAuthorizationUrl|window.location|useLoginPage/);
    });
    test('registration admission and URL tenant are evaluated by the platform entry', async () => {
        fixture.tokenPresent = false;
        const host = createHost();
        try {
            await host.mount('/register?tenantId=42');
            expect(host.policy).toHaveBeenLastCalledWith('42');
            expect(fixture.registerTenant).toBe('42');
        } finally {
            host.entry.dispose();
        }
    });
    test('pending and disabled registration never render the form', async () => {
        fixture.tokenPresent = false;
        const host = createHost(false);
        try {
            expect(host.render('/register')).not.toContain('Registration form');
            expect(await host.mount('/register')).not.toContain('Registration form');
            expect(host.entry.getSnapshot().registration).toEqual({ready: true, enabled: false});
        } finally {
            host.entry.dispose();
        }
    });
    test('tenant admission refresh keeps the registration view mounted with presentation suspended', async () => {
        fixture.tokenPresent = false;
        const host = createHost();
        try {
            await host.mount('/register?tenantId=42');
            expect(fixture.registerVisible).toBe(true);
            let resolvePolicy: ((value: boolean) => void) | undefined;
            host.policy.mockImplementationOnce(
                () =>
                    new Promise<boolean>((resolve) => {
                        resolvePolicy = resolve;
                    })
            );
            const refresh = host.entry.selectTenant('43');
            fixture.registerTenant = undefined;
            fixture.registerVisible = undefined;
            expect(host.render('/register?tenantId=42')).not.toContain('Registration form');
            expect(fixture.registerTenant).toBe('43');
            expect(fixture.registerVisible).toBe(false);
            resolvePolicy?.(true);
            await refresh;
            expect(host.render('/register?tenantId=42')).toContain('Registration form');
        } finally {
            host.entry.dispose();
        }
    });
});
