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

import type {LoginUser} from '@lersosa/authentication';
import {
    type AuthenticationService,
    type AuthRequestPort,
    createAuthentication,
    type LoginPayload
} from '@lersosa/authentication';
import type {AuthStorage} from '@lersosa/authentication/session';
import type {TenantClientProfile, TenantRequestPort, TenantSessionSnapshot} from '@lersosa/platform-mobile-runtime';
import {AUTH_ENDPOINTS} from '@lersosa/authentication/endpoints';

type ValidationReply = { valid?: boolean; userId?: string; tenantId?: string; clientId?: string; roles?: string[] };
export type TenantAuthentication = {
    service: AuthenticationService;
    validate(this: void): Promise<void>;
    clear(this: void): void;
    logout(this: void): Promise<void>;
    dispose(this: void): void;
    getSession(this: void): TenantSessionSnapshot;
    subscribeSession(this: void, listener: () => void): () => void;
    login(this: void, payload: LoginPayload): Promise<void>;
};
const unwrap = <T>(reply: T | {
    data: T
}): T => (reply && typeof reply === 'object' && 'data' in reply ? reply.data : (reply as T));

export function createTenantAuthentication(
    profile: TenantClientProfile,
    request: TenantRequestPort,
    storage: AuthStorage,
    generateId = generateCaptchaId,
    enrich?: (user: LoginUser) => Promise<LoginUser>
): TenantAuthentication {
    let snapshot: TenantSessionSnapshot = {phase: storage.getToken() ? 'checking' : 'anonymous', permissions: []};
    const listeners = new Set<() => void>();
    let generation = 0,
        active = true;
    let validated: ValidationReply = {};
    let logoutToken: string | undefined;
    const assertActive = () => {
        if (!active) throw new Error('租户上下文已关闭。');
    };
    const update = (next: TenantSessionSnapshot) => {
        snapshot = next;
        listeners.forEach((listener) => listener());
    };
    const canClear = () => active && (logoutToken === undefined || logoutToken === storage.getToken());
    const guardedStorage: AuthStorage = {
        ...storage,
        setSession: (value) => {
            assertActive();
            storage.setSession(value);
        },
        setUser: (value) => {
            assertActive();
            storage.setUser(value);
        },
        clearSession: () => {
            if (canClear()) storage.clearSession();
        }
    };
    const authRequest: AuthRequestPort = {
        get: (url, options) => request.get(url, options),
        async post<T>(this: void, url: string, payload?: unknown, options?: Record<string, unknown>): Promise<T> {
            assertActive();
            const token = storage.getToken();
            const reply = await request.post<T>(url, payload, options);
            assertActive();
            if (url === AUTH_ENDPOINTS.VALIDATE_TOKEN) {
                if (storage.getToken() !== token) throw new Error('租户会话已变更。');
                validated = unwrap(reply as ValidationReply | { data: ValidationReply });
            }
            return reply;
        }
    };
    const baseService = createAuthentication({
        request: authRequest,
        storage: guardedStorage,
        defaultTenantId: profile.tenantId,
        authorizationDomain: () => '',
        generateCaptchaId: generateId,
        translate: () => '登录失败，请检查租户与账户信息。',
        enrichSession: async (user) => {
            assertActive();
            if (!validated.valid) throw new Error('无法验证当前租户会话。');
            if (profile.authClientId && validated.clientId !== profile.authClientId) throw new Error('会话不属于当前认证客户端。');
            const sessionUser = {
                ...user,
                roles: Array.isArray(validated.roles) ? validated.roles.filter((role) => typeof role === 'string') : [],
                permissions: []
            };
            const enriched = enrich ? await enrich(sessionUser) : sessionUser;
            assertActive();
            if (validated.tenantId !== profile.tenantId || user.tenantId !== profile.tenantId) {
                if (
                    !enrich ||
                    !validated.userId ||
                    enriched.userId !== validated.userId ||
                    !(enriched.roles.includes('superadmin') || enriched.permissions.includes('*:*:*'))
                )
                    throw new Error('无法验证当前租户会话。');
            }
            return {...enriched, tenantId: profile.tenantId};
        },
        onSessionCleared: () => {
            if (active && (logoutToken === undefined || !storage.getToken())) {
                generation++;
                update({phase: 'anonymous', permissions: []});
            }
        }
    });
    const clear = () => baseService.clearAuthStorage();

    async function validate(reportFailure = false) {
        const token = storage.getToken(),
            current = ++generation;
        if (!token) {
            update({phase: 'anonymous', permissions: []});
            return;
        }
        update({phase: 'checking', permissions: []});
        try {
            const user = await baseService.refreshLoginUser();
            if (!active || current !== generation || token !== storage.getToken()) return;
            if (!user || user.tenantId !== profile.tenantId) {
                clear();
                return;
            }
            update({
                phase: 'authenticated',
                userId: user.userId,
                tenantId: user.tenantId,
                clientId: validated.clientId,
                roles: user.roles,
                username: user.username,
                permissions: user.permissions
            });
        } catch (error) {
            if (active && current === generation && token === storage.getToken()) clear();
            if (reportFailure) throw error;
        }
    }

    const logout = async () => {
        logoutToken = storage.getToken();
        try {
            await baseService.logout();
        } finally {
            logoutToken = undefined;
        }
    };
    const service: AuthenticationService = {
        ...baseService,
        logout
    };
    return {
        service,
        validate,
        clear,
        logout,
        dispose(this: void) {
            active = false;
            generation++;
            listeners.clear();
        },
        getSession: () => snapshot,
        subscribeSession(this: void, listener: () => void) {
            listeners.add(listener);
            return () => {
                listeners.delete(listener);
            };
        },
        async login(this: void, payload: LoginPayload) {
            assertActive();
            const user = await baseService.login({...payload, tenantId: profile.tenantId});

            await validate(true);
            if (!active || snapshot.phase !== 'authenticated') throw new Error('无法验证当前租户会话，请重新登录。');
        }
    };
}

function generateCaptchaId(): string {
    const words = globalThis.crypto.getRandomValues(new Uint32Array(2));
    return ((BigInt(words[0] & 0x7fffffff) << 32n) | BigInt(words[1]) | (1n << 60n)).toString();
}
