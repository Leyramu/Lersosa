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

import {createClientFlagProvider} from '@lersosa/platform-http/client-flag';
import React from 'react';
import * as ReactDOMRuntime from 'react-dom';
import * as ReactDOMClient from 'react-dom/client';
import * as JSXRuntime from 'react/jsx-runtime';
import * as JSXDevRuntime from 'react/jsx-dev-runtime';
import * as ReactCompilerRuntime from 'react-compiler-runtime';
import {type AuthenticationService, type AuthRequestPort, createAuthentication} from '@lersosa/authentication';
import {createAuthenticationEntry} from '@lersosa/authentication/entry';
import {authStorage} from '@lersosa/authentication/session';
import {localeResources as authLocales} from '@lersosa/authentication/locales';
import {createSessionProfile} from '@lersosa/reference-data/session-profile';
import {createReferenceReads} from '@lersosa/reference-data/reference-reads';
import {setSystemResourceMenuLabels} from '@lersosa/reference-data/navigation/labels';
import {createPermissionCacheScope, permissionStorage} from '@lersosa/platform-web-runtime/access-control/storage';
import {
    buildPermissionMenuData,
    type PermissionMenuData,
    resolveLoginPermissions,
    resolveSessionAuthorization
} from '@lersosa/platform-web-runtime/access-control/model';
import {generateSnowflakeIdString} from '@lersosa/platform-web-runtime/ids';
import {loadAuthorizedTenants} from '@lersosa/platform-web-runtime/tenancy';
import {publishMicroFrontendEvent, setWebRuntime} from '@lersosa/platform-web-runtime';
import {installMicroFrontendReactRuntime, normalizeDeploymentManifest} from '@lersosa/contracts-microfrontend';
import {localeRegistrations as uiLocales} from '@lersosa/web-ui/locales';
import {createWebAntdTheme} from '@lersosa/web-ui/theme';
import {
    readShellEnvironment,
    resolveShellRemotes,
    type ShellEnvironment,
    type ShellEnvironmentValues
} from '@/adapters/environment';
import {createRequestClient, installAuthApiProvider} from '@/adapters/request';
import {createShellI18n, type ShellI18n} from '@/adapters/i18n';
import {
    authorizationDomain,
    browserEventTarget,
    cancelFrame,
    createBrowserStorage,
    createVideo,
    isFullscreenSupported,
    observeRootStyle,
    observeViewport,
    openAuthorization,
    openNavbarLink,
    readRootStyle,
    removeInitialLoader,
    requestFrame,
    scheduleIdle,
    selectElement,
    setDocumentTitle,
    subscribeResize,
    toggleFullscreen,
    viewport
} from '@/adapters/browser';
import {type IdentityPorts, localeRegistrations as identityLocales} from '@/features/identity';
import {brandLogoUrl, localeRegistrations as navigationLocales, type NavigationPorts} from '@/features/navigation';
import {localeRegistrations as preferenceLocales, type PreferencesPorts} from '@/features/preferences';
import {localeRegistrations as workspaceLocales, WorkspaceHome, type WorkspacePorts} from '@/features/workspace';
import {localeRegistrations as notificationLocales, type NotificationsPorts} from '@/features/notifications';
import {
    localeRegistrations as remoteLocales,
    normalizeComponentKey,
    type PageLoader,
    type RemotesPorts
} from '@/features/remotes';
import {createShellStore, type ShellStore} from '../store/createStore';
import {createPlatformRuntime} from './createPlatformRuntime';
import App from '../App';

export type ShellBindings = {
    identity: IdentityPorts;
    navigation: NavigationPorts;
    preferences: PreferencesPorts;
    notifications: NotificationsPorts;
    remotes: RemotesPorts;
    workspace: WorkspacePorts;
    logoUrl: string;
    i18n: ShellI18n;
    store: ShellStore['store'];
    environment: ShellEnvironment;
    eventTarget: EventTarget;
    browser: {
        openAuthorization(this: void, url: string): void;
        openLink(this: void, url: string): void;
        fullscreenSupported(this: void): boolean;
        toggleFullscreen(this: void): Promise<boolean>;
        setDocumentTitle(this: void, title: string): void;
    };
};
export type ShellApplicationOptions = {
    createTransport?: typeof createRequestClient;
    env?: ShellEnvironmentValues;
    storage?: Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>;
    eventTarget?: EventTarget;
    createAuthentication?: () => AuthenticationService;
    render?: (bindings: ShellBindings, element: HTMLElement) => void | (() => void);
};
export type ShellApplication = {
    service: AuthenticationService;
    store: ShellStore['store'];
    bindings: ShellBindings;
    mount(this: void, element: HTMLElement): () => void;
    dispose(this: void): void;
};

export function createShellApplication(this: void, options: ShellApplicationOptions = {}): ShellApplication {
    const environment = readShellEnvironment(options.env);
    const storage = options.storage ?? createBrowserStorage();
    const eventTarget = options.eventTarget ?? browserEventTarget();
    const i18n = createShellI18n([
        ...uiLocales,
        ...identityLocales,
        ...navigationLocales,
        ...preferenceLocales,
        ...workspaceLocales,
        ...notificationLocales,
        ...remoteLocales,
        {owner: '@lersosa/authentication', resources: authLocales}
    ]);
    const transport = (options.createTransport ?? createRequestClient)({
        baseApi: environment.baseApi,
        clientFlag: createClientFlagProvider({
            key: String(environment.values.VITE_LERSOSA_CLIENT_KEY || ''),
            secret: String(environment.values.VITE_LERSOSA_CLIENT_SECRET || ''),
            keySetURL: `${environment.baseApi.replace(/\/$/, '')}/v1/auth/jwks`
        }),
        translate: (key) => String(i18n.t(key))
    });
    const hostStore = createShellStore();
    let runtime: ReturnType<typeof createPlatformRuntime> | undefined;
    const reads = createReferenceReads((url, body) => (runtime ? runtime.request.post(url, body) : (transport.request.post(url, body) as never)));
    const profile = createSessionProfile({readAccounts: reads.readAccounts});
    const service =
        options.createAuthentication?.() ??
        createAuthentication({
            request: {
                ...transport.request,
                post: (url: string, body?: unknown, config?: unknown) =>
                    runtime ? runtime.request.post(url, body, config) : transport.request.post(url, body, config as never)
            } as unknown as AuthRequestPort,
            storage: authStorage,
            defaultTenantId: environment.defaultTenantId,
            authorizationDomain,
            generateCaptchaId: generateSnowflakeIdString,
            translate: (key) => String(i18n.t(key)),
            enrichSession: async (user) => {
                const enriched = await profile.loadSessionProfile(user);
                return {...enriched, ...resolveSessionAuthorization(enriched.roles, enriched.permissions)};
            },
            onSessionCleared: () => {
                runtime?.graphql.reset();
                permissionStorage.clear();
                setSystemResourceMenuLabels([]);
                runtime?.runtimeConfig.resetRuntimeConfigCache();
                runtime?.dictionaries.reset();
            }
        });
    const releaseAuth = installAuthApiProvider(transport, service);
    runtime = createPlatformRuntime(service, environment, transport, i18n, eventTarget);
    const ownedRuntime = runtime;
    const entry = createAuthenticationEntry(service, {
        readRegistrationAccess: async () => (await ownedRuntime.runtimeConfig.loadRuntimeConfig()).registerUser,
        subscribeRegistration: (listener) => ownedRuntime.runtimeConfig.subscribeRuntimeConfig(listener)
    });
    const homeLoader: PageLoader = async () => ({default: WorkspaceHome});
    const cacheKey: (scope: Parameters<NavigationPorts['readCachedMenus']>[0]) => string = (scope) =>
        createPermissionCacheScope({...service.getSessionUser(), userId: scope.userId, tenantId: scope.tenantId});
    const bindings: ShellBindings = {
        environment,
        eventTarget,
        i18n,
        logoUrl: brandLogoUrl,
        store: hostStore.store,
        identity: {
            service,
            entry,
            onUnauthorized: transport.onApiUnauthorized,
            loadTenants: () => loadAuthorizedTenants(service.getLoginUser(), service.loadTenantList),
            switchTenant: ownedRuntime.tenancy.switchTenantContext
        },
        navigation: {
            homePath: '/app/dashboard',
            readMenus: async () => buildPermissionMenuData((await reads.readNavigationResources({
                page: 1,
                pageSize: 1000,
                navigation: true
            })).rows),
            readCachedMenus: (scope) => permissionStorage.getMenus<PermissionMenuData[]>(cacheKey(scope)) ?? [],
            writeCachedMenus: (scope, menus) => permissionStorage.setMenus(cacheKey(scope), menus),
            onMenusLoaded: (menus) => {
                setSystemResourceMenuLabels(menus);
                const user = service.getSessionUser();
                if (user) service.updateSessionPermissions(resolveLoginPermissions(user.permissions, user.roles));
            }
        },
        notifications: {readAnnouncements: async () => (await reads.readAnnouncements({page: 1, pageSize: 20})).rows},
        preferences: {
            storage,
            getConfig: ownedRuntime.runtimeConfig.getRuntimeConfig,
            subscribeConfig: ownedRuntime.runtimeConfig.subscribeRuntimeConfig,
            changeLanguage: (locale) => i18n.changeLanguage(locale),
            publishLocaleChanged: (locale) => publishMicroFrontendEvent(eventTarget, 'mf:locale-changed', {
                source: 'web-shell',
                locale
            }),
            readTheme: () => {
                const tokens: Record<string, string> = {};
                createWebAntdTheme((name) => (tokens[name] = readRootStyle(name)));
                return JSON.stringify(tokens);
            },
            subscribeTheme: observeRootStyle
        },
        workspace: {
            observeViewport,
            removeInitialLoader,
            background: {createVideo, viewport, subscribeResize, selectElement, requestFrame, cancelFrame}
        },
        remotes: {
            runtime: ownedRuntime,
            definitions: resolveShellRemotes(environment),
            loadRegistry: async () => {
                const input = await transport.readJson(String(environment.values.VITE_MICRO_FRONTEND_REMOTE_REGISTRY_URL || '/remotes/remote-registry.json'));
                if (!Array.isArray(input)) throw new Error('Remote registry is invalid');
                return input.map(normalizeDeploymentManifest);
            },
            readAuthorization: async () => {
                const user = service.getSessionUser();
                if (!user) throw new Error('Validated session is unavailable');
                return {
                    user,
                    menus: buildPermissionMenuData((await reads.readNavigationResources({
                        page: 1,
                        pageSize: 1000,
                        navigation: true
                    })).rows)
                };
            },
            loadModule: (url) => import(/* @vite-ignore */ url),
            registerReducers: hostStore.registerRemoteReducers,
            clearReducers: hostStore.clearRemoteReducers,
            resolveLocalPageLoader: (key) => (normalizeComponentKey(key) === 'dashboard/home' ? homeLoader : undefined),
            localPageLoaders: [homeLoader],
            scheduleIdle
        },
        browser: {
            openAuthorization,
            openLink: openNavbarLink,
            fullscreenSupported: isFullscreenSupported,
            toggleFullscreen,
            setDocumentTitle
        }
    };
    let disposed = false,
        mounted = false,
        releaseRender: void | (() => void),
        releaseRuntime: (() => void) | undefined;
    const dispose = () => {
        if (disposed) return;
        disposed = true;
        releaseRender?.();
        entry.dispose();
        ownedRuntime.graphql.dispose();
        hostStore.dispose();
        releaseAuth();
        transport.dispose();
        releaseRuntime?.();
    };
    return {
        service,
        store: hostStore.store,
        bindings,
        mount(element) {
            if (disposed) throw new Error('Shell application is disposed');
            if (mounted) throw new Error('Shell application is already mounted');
            mounted = true;
            releaseRuntime = setWebRuntime(ownedRuntime);
            installMicroFrontendReactRuntime({
                react: React,
                reactDom: ReactDOMRuntime,
                reactDomClient: ReactDOMClient,
                jsxRuntime: JSXRuntime,
                jsxDevRuntime: JSXDevRuntime,
                compilerRuntime: ReactCompilerRuntime
            });
            try {
                if (options.render) releaseRender = options.render(bindings, element);
                else {
                    const root = ReactDOMClient.createRoot(element);
                    releaseRender = () => root.unmount();
                    root.render(React.createElement(React.StrictMode, null, React.createElement(App, {bindings})));
                }
            } catch (error) {
                dispose();
                throw error;
            }
            return dispose;
        },
        dispose
    };
}
