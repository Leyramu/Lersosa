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

import {
    type ClientFlagCrypto,
    type ClientFlagProvider,
    createClientFlagProvider
} from '@lersosa/platform-http/client-flag';
import {connectShellContexts} from './connectShellContexts';
import {createShellStore} from '@lersosa/platform-web-runtime/store';
import {findMenuByPath} from '@lersosa/platform-web-runtime/access-control/model';
import {localeRegistrations as sharedUILocales} from '@lersosa/web-ui/locales';
import {createModuleRuntime} from './createModuleRuntime';
import type {i18n as I18nInstance} from 'i18next';
import {createMobileI18n} from '../../adapters/i18n/createMobileI18n';
import {createReferenceReads} from '@lersosa/reference-data/reference-reads';
import {createSessionProfile} from '@lersosa/reference-data/session-profile';
import {queryRuntimeConfiguration as readRuntimeConfiguration} from '@lersosa/reference-data/runtime-config/query';
import {parseRuntimeConfig} from '@lersosa/reference-data/runtime-config/model';
import {type ModuleDeploymentManifest, normalizeDeploymentManifest} from '@lersosa/contracts-microfrontend';
import type {ModuleArtifactLoader} from '@lersosa/platform-microfrontend/registry';
import type {MobilePublicConfig} from '../../adapters/environment';
import {createTenantSessionStorage} from '../../adapters/storage';
import {createTenantAuthentication, createTenantRequest} from '../../adapters/request';
import {createIdentityStore, type IdentitySession, localeResources as identityLocales} from '../../features/identity';
import {createNavigationStore, localeResources as navigationLocales} from '../../features/navigation';
import {createPreferencesStore, localeResources as preferenceLocales} from '../../features/preferences';
import {createNotificationsStore, localeResources as notificationLocales} from '../../features/notifications';
import {createRemotesStore, localeResources as remoteLocales} from '../../features/remotes';
import {localeResources as workspaceLocales} from '../../features/workspace';
import {createRouteState} from '../router/routeState';

export type MobileDevice = {
    target: 'android' | 'ios' | 'web';
    generateId(this: void): string;
    openURL(this: void, url: string): Promise<void>;
    colorScheme(this: void): string;
    subscribeColorScheme(this: void, listener: () => void): () => void;
    subscribeBack(this: void, listener: () => boolean): () => void;
    subscribeURL(this: void, listener: (url: string) => void): () => void;
    initialURL(this: void): Promise<string | null>;
};
export type MobileApplicationOptions = {
    config: MobilePublicConfig;
    crypto?: ClientFlagCrypto;
    clientFlag?: ClientFlagProvider;
    storage: Storage;
    device: MobileDevice;
    loadArtifact: ModuleArtifactLoader;
    loadRegistry?: () => Promise<ModuleDeploymentManifest[]>;
    fetch?: typeof fetch;
    createSession?: (tenantId: string) => IdentitySession;
};
export type MobileApplication = ReturnType<typeof createMobileApplication>;

export function createMobileApplication(options: MobileApplicationOptions) {
    const {config, storage, device} = options,
        fetchRequest = options.fetch ?? globalThis.fetch;
    const clientFlag = options.clientFlag ?? createClientFlagProvider({
        key: config.clientKey,
        secret: config.clientSecret,
        keySetURL: `${config.apiBaseUrl.replace(/\/$/, '')}/v1/auth/jwks`,
        crypto: options.crypto,
        fetch: fetchRequest
    });
    const resources: Record<string, Record<string, unknown>> = {'zh-CN': {}, 'en-US': {}};
    for (const locales of [
        identityLocales,
        navigationLocales,
        preferenceLocales,
        notificationLocales,
        remoteLocales,
        workspaceLocales
    ])
        for (const locale of ['zh-CN', 'en-US'] as const) Object.assign(resources[locale], locales[locale]);
    const localization = createMobileI18n(resources),
        {i18n} = localization;
    const releaseSharedUILocales = sharedUILocales.map(({
                                                            owner,
                                                            resources
                                                        }) => localization.registerResources(owner, resources));
    const hostStore = createShellStore();
    const preferences = createPreferencesStore(storage),
        routes = createRouteState((path) => {
            const menu = findMenuByPath(path.split(/[?#]/, 1)[0], navigation.getSnapshot().routes);
            return menu?.component ? remotes.prepare(menu.component) : undefined;
        });
    void i18n.changeLanguage(preferences.getSnapshot().locale);
    const initialTenantId = storage.getItem('lersosa.mobile.selectedTenant') || config.defaultTenantId || '';
    const createSession = (tenantId: string): IdentitySession => {
        if (options.createSession) return options.createSession(tenantId);
        const profile = {
            tenantId,
            clientId: config.clientId,
            clientKey: config.clientKey,
            authClientId: config.authClientId,
            displayName: 'Lersosa',
            remotes: []
        };
        const sessionStorage = createTenantSessionStorage(tenantId, config.clientId, storage);
        let authentication: ReturnType<typeof createTenantAuthentication>;
        const rawRequest = createTenantRequest(
            profile,
            () => sessionStorage.getToken(),
            () => {
                if (authentication?.getSession().phase !== 'checking') authentication?.clear();
            },
            fetchRequest,
            config.apiBaseUrl,
            clientFlag
        );
        const reads = createReferenceReads((url, body) => rawRequest.post(url, body)),
            profileReader = createSessionProfile({readAccounts: reads.readAccounts});
        authentication = createTenantAuthentication(profile, rawRequest, sessionStorage, device.generateId, async (user) => {
            const enriched = await profileReader.loadSessionProfile(user);
            if (user.tenantId !== tenantId && enriched === user) throw new Error('Tenant selection requires a verified account profile');
            return {...enriched, permissions: enriched.roles.includes('superadmin') ? ['*:*:*'] : enriched.permissions};
        });
        const request = {
            get: async <T>(url: string, settings?: Parameters<typeof rawRequest.get>[1]) => {
                await authentication.service.ensureAccessToken();
                return rawRequest.get<T>(url, settings);
            },
            post: async <T>(url: string, body?: unknown, settings?: Parameters<typeof rawRequest.post>[2]) => {
                await authentication.service.ensureAccessToken();
                return rawRequest.post<T>(url, body, settings);
            },
            put: async <T>(url: string, body?: unknown, settings?: Parameters<typeof rawRequest.put>[2]) => {
                await authentication.service.ensureAccessToken();
                return rawRequest.put<T>(url, body, settings);
            },
            delete: async <T>(url: string) => {
                await authentication.service.ensureAccessToken();
                return rawRequest.delete<T>(url);
            }
        };
        return {
            authentication,
            request,
            storage: sessionStorage,
            dispose(this: void) {
                authentication.dispose();
                rawRequest.dispose();
            }
        };
    };
    const identity = createIdentityStore({
        initialTenantId,
        createSession,
        readRegistrationAccess: async (session) =>
            parseRuntimeConfig(await readRuntimeConfiguration((url, body) => session.request.post(url, body, {allowAnonymous: true}))).registerUser,
        onContextChanged: (tenantId) => {
            storage.setItem('lersosa.mobile.selectedTenant', tenantId);
            routes.reset();
        }
    });
    const reads = () => createReferenceReads((url, body) => identity.getContext().request.post(url, body));
    let pendingMenus: { context: IdentitySession; promise: Promise<Record<string, unknown>[]> } | undefined;
    const readMenus = () => {
        const context = identity.getContext();
        if (pendingMenus?.context === context) return pendingMenus.promise;
        const promise = reads()
            .readNavigationResources({page: 1, pageSize: 1000, navigation: true})
            .then((page) => page.rows)
            .finally(() => {
                if (pendingMenus?.promise === promise) pendingMenus = undefined;
            });
        pendingMenus = {context, promise};
        return promise;
    };
    const navigation = createNavigationStore({read: readMenus});
    const getModuleRuntime = createModuleRuntime(config, localization, {
        request: (_source, path, settings) => routes.navigate(path, settings?.replace),
        getLocation: routes.getSnapshot,
        invalidate: () => {
            void navigation.refresh();
        }
    });
    const notifications = createNotificationsStore({
        read: async () => (await reads().readAnnouncements({
            page: 1,
            pageSize: 20
        })).rows
    });
    const remotes = createRemotesStore({
        target: device.target,
        registerReducers: hostStore.registerRemoteReducers,
        clearReducers: hostStore.clearRemoteReducers,
        loadArtifact: options.loadArtifact,
        loadRegistry:
            options.loadRegistry ??
            (async () => {
                if (!config.registryUrl) throw new Error('Native registry URL is not configured');
                const response = await fetchRequest(config.registryUrl);
                if (!response.ok) throw new Error('Native registry is unavailable');
                const value: unknown = await response.json();
                if (!Array.isArray(value)) throw new Error('Native registry is invalid');
                return value.map(normalizeDeploymentManifest);
            }),
        readAuthorization: async () => {
            const menus = await readMenus();
            const components: string[] = [];
            const visit = (row: Record<string, unknown>) => {
                if (typeof row.component === 'string' && row.component.trim())
                    components.push(
                        row.component
                            .trim()
                            .toLowerCase()
                            .replace(/^\/+|\/+$/g, '')
                    );
                if (Array.isArray(row.children))
                    row.children.forEach((child) => {
                        if (child && typeof child === 'object') visit(child as Record<string, unknown>);
                    });
            };
            menus.forEach(visit);
            return {permissions: identity.getContext().authentication.getSession().permissions, viewIds: components};
        },
        getRuntime: () => getModuleRuntime(identity.getContext())
    });
    const loadTenants = identity.loadTenants;
    let disposed = false,
        retains = 0,
        defaultsGeneration = 0,
        releaseScope: (() => void) | undefined;
    const dispose = () => {
        if (disposed) return;
        disposed = true;
        defaultsGeneration++;
        releaseScope?.();
        remotes.dispose();
        releaseSharedUILocales.forEach((release) => release());
        hostStore.dispose();
        notifications.dispose();
        navigation.dispose();
        identity.dispose();
        routes.dispose();
    };
    const loadDefaults = async (authenticated = true) => {
        const version = ++defaultsGeneration,
            session = identity.getContext();
        if (!authenticated) {
            preferences.applyDefaults({theme: 'system'});
            return;
        }
        try {
            const defaults = parseRuntimeConfig(await readRuntimeConfiguration((url, body) => session.request.post(url, body)));
            if (!disposed && version === defaultsGeneration && session === identity.getContext())
                preferences.applyDefaults({theme: defaults.darkMode === undefined ? 'system' : defaults.darkMode ? 'dark' : 'light'});
        } catch {
            /* Device overrides remain usable offline. */
        }
    };
    return {
        config,
        device,
        i18n: i18n as I18nInstance,
        identity,
        navigation,
        notifications,
        preferences,
        hostStore,
        remotes,
        routes,
        loadTenants,
        loadDefaults,
        dispose,
        retain(this: void) {
            if (disposed) throw new Error('Mobile application is disposed');
            if (!releaseScope) releaseScope = connectShellContexts(identity, config.clientId, [navigation, notifications, remotes], loadDefaults);
            retains++;
            let released = false;
            return () => {
                if (released) return;
                released = true;
                retains--;
                queueMicrotask(() => {
                    if (!retains) dispose();
                });
            };
        }
    };
}
