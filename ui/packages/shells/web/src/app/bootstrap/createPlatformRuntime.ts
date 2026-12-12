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

import {createDictionaryService} from '@lersosa/reference-data/dictionary-service';
import {createRuntimeConfigService} from '@lersosa/reference-data/runtime-config';
import {readRuntimeConfiguration} from '@lersosa/reference-data/runtime-config/read';
import {createReferenceReads} from '@lersosa/reference-data/reference-reads';
import type {RuntimeConfigAccess} from '@lersosa/platform-web-runtime/config';
import {
    clearRuntimeConfigSnapshot,
    readRuntimeConfigSnapshot,
    writeRuntimeConfigSnapshot
} from '@lersosa/platform-web-runtime/config';
import {createWebGraphQLRuntime} from '@lersosa/platform-web-runtime/query';
import {createGraphQLSSETransport} from '@lersosa/platform-http/subscription';
import {createTenantContext} from '@lersosa/platform-web-runtime/tenancy';
import {publishMicroFrontendEvent, type WebRuntime} from '@lersosa/platform-web-runtime';
import {permissionStorage} from '@lersosa/platform-web-runtime/access-control/storage';
import {buildAuthHeaders, type ShellTransport} from '@/adapters/request';
import type {AuthenticationService} from '@lersosa/authentication';
import type {GraphQLPayload, GraphQLPostOptions} from '@lersosa/platform-http/query';
import {createLocaleResourceRegistry, type ShellI18n} from '@/adapters/i18n';
import type {ShellEnvironment} from '@/adapters/environment';
import {clearTenantScopedPreferences} from '@/adapters/browser';
import {useLocale} from '@/features/preferences';

export type PlatformRuntime = WebRuntime & {
    graphql: ReturnType<typeof createWebGraphQLRuntime>;
    runtimeConfig: RuntimeConfigAccess;
    dictionaries: ReturnType<typeof createDictionaryService>;
    tenancy: ReturnType<typeof createTenantContext>;
};

export function createPlatformRuntime(
    service: AuthenticationService,
    environment: ShellEnvironment,
    transport: ShellTransport,
    i18n: ShellI18n,
    eventTarget: EventTarget
): PlatformRuntime {
    const request = transport.request;
    const graphql = createWebGraphQLRuntime(
        service,
        (url, body, options) => request.post(url, body, options),
        (error, token) => transport.emitUnauthorized(error, {headers: {Authorization: `Bearer ${token}`}}),
        createGraphQLSSETransport(transport.fetch)
    );
    const webRequest: WebRuntime['request'] = {
        post: <T>(url: string, body?: unknown, options?: unknown) => {
            if (
                url.endsWith('/graphql') &&
                ((body instanceof FormData && typeof body.get('operations') === 'string') ||
                    (body && typeof body === 'object' && 'query' in body && typeof body.query === 'string'))
            )
                return graphql.post(url, body as GraphQLPayload, options as GraphQLPostOptions) as Promise<T>;
            return request.post(url, body, options as Parameters<typeof request.post>[2]) as Promise<T>;
        },
        get: request.get.bind(request) as WebRuntime['request']['get'],
        put: request.put.bind(request) as WebRuntime['request']['put'],
        delete: request.delete.bind(request) as WebRuntime['request']['delete']
    };
    const reads = createReferenceReads((url, body) => webRequest.post(url, body));
    const runtimeConfig = createRuntimeConfigService({
        isAuthenticated: () => service.isLoggedIn() && Boolean(service.getSessionUser()?.userId),
        contextKey: () => `${service.getSessionUser()?.userId || 'anonymous'}:${service.getTenantId()}`,
        readRows: () => readRuntimeConfiguration((url, body) => webRequest.post(url, body)),
        readSnapshot: readRuntimeConfigSnapshot,
        writeSnapshot: writeRuntimeConfigSnapshot,
        clearSnapshot: clearRuntimeConfigSnapshot
    });
    const dictionaries = createDictionaryService(async () => (await reads.readDictionarySnapshot()).rows);
    const reset = () => {
        graphql.reset();
        runtimeConfig.resetRuntimeConfigCache();
        dictionaries.reset();
    };
    const tenancy = createTenantContext({
        getCurrentUser: service.getSessionUser,
        updateSessionTenant: service.updateSessionTenant,
        clearPermissions: () => permissionStorage.clear(),
        clearTenantPreferences: clearTenantScopedPreferences,
        resetRuntimeConfig: reset,
        reloadPermissions: async () => {
            await reads.readNavigationResources({page: 1, pageSize: 1000, navigation: true});
        },
        publishContextChanged: (detail) => publishMicroFrontendEvent(eventTarget, 'mf:tenant-context-changed', detail)
    });
    return {
        graphql,
        localization: createLocaleResourceRegistry(i18n),
        runtimeConfig,
        dictionaries,
        request: webRequest,
        t: (key: string, options?: Record<string, unknown>) => String(i18n.t(key, options)),
        useLocale,
        baseApi: environment.baseApi,
        auth: {service, getToken: service.getToken, getTenantId: service.getTenantId, buildAuthHeaders},
        tenancy,
        getCurrentUserId: () => String(service.getSessionUser()?.userId || service.getSessionUser()?.username || 'anonymous')
    } satisfies WebRuntime;
}
