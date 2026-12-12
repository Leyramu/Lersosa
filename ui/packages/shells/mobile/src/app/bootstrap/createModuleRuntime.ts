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

import {useCallback, useSyncExternalStore} from 'react';
import {buildAuthHeaders} from '@lersosa/platform-http';
import type {WebRuntime} from '@lersosa/platform-web-runtime';
import type {TenantClientProfile, TenantRemoteClientContext} from '@lersosa/platform-mobile-runtime';
import {createDictionaryService} from '@lersosa/reference-data/dictionary-service';
import {createRuntimeConfigService} from '@lersosa/reference-data/runtime-config';
import {createReferenceReads} from '@lersosa/reference-data/reference-reads';
import {readRuntimeConfiguration} from '@lersosa/reference-data/runtime-config/read';
import type {MobilePublicConfig} from '../../adapters/environment';
import type {MobileLocalization} from '../../adapters/i18n/createMobileI18n';
import type {IdentitySession} from '../../features/identity';

export function createModuleRuntime(config: MobilePublicConfig, localization: MobileLocalization, navigation: NonNullable<WebRuntime['navigation']>) {
    const {i18n} = localization;
    const t: WebRuntime['t'] = (key, options) => String(i18n.t(key, options));
    const useLocale = () => {
        const locale = useSyncExternalStore(
            (listener) => {
                i18n.on('languageChanged', listener);
                return () => i18n.off('languageChanged', listener);
            },
            () => i18n.resolvedLanguage ?? i18n.language,
            () => i18n.resolvedLanguage ?? i18n.language
        );
        const translate = useCallback<WebRuntime['t']>((key, options) => String(i18n.t(key, {
            ...options,
            lng: locale
        })), [locale]);
        return {t: translate};
    };
    const create = (context: IdentitySession) => {
        const service = context.authentication.service;
        const request: WebRuntime['request'] = {
            get: (url, options) => context.request.get(url, options as Parameters<typeof context.request.get>[1]),
            post: (url, body, options) => context.request.post(url, body, options as Parameters<typeof context.request.post>[2]),
            put: (url, body, options) => context.request.put(url, body, options as Parameters<typeof context.request.put>[2]),
            delete: (url) => context.request.delete(url)
        };
        const reads = createReferenceReads((url, body) => request.post(url, body));
        let snapshot: Record<string, unknown> = {};
        const runtimeConfig = createRuntimeConfigService({
            isAuthenticated: () => Boolean(service.getToken() && service.getSessionUser()?.userId),
            contextKey: () => `${service.getSessionUser()?.userId || 'anonymous'}:${service.getTenantId()}`,
            readRows: () => readRuntimeConfiguration((url, body) => request.post(url, body)),
            readSnapshot: () => snapshot,
            writeSnapshot: (value) => {
                snapshot = value;
            },
            clearSnapshot: () => {
                snapshot = {};
            }
        });
        const getCurrentUserId = () => service.getSessionUser()?.userId || 'anonymous';
        return {
            tenantId: service.getTenantId(),
            clientId: config.clientId,
            clientKey: config.clientKey,
            displayName: 'Lersosa',
            remotes: [],
            request,
            t,
            useLocale,
            localization,
            navigation,
            runtimeConfig,
            dictionaries: createDictionaryService(async () => (await reads.readDictionarySnapshot()).rows),
            auth: {service, getToken: service.getToken, getTenantId: service.getTenantId, buildAuthHeaders},
            baseApi: config.apiBaseUrl,
            getCurrentUserId,
            client: {request, getCurrentUserId}
        } satisfies WebRuntime & Omit<TenantClientProfile, 'navigation'> & { client: TenantRemoteClientContext };
    };
    const runtimes = new WeakMap<IdentitySession, ReturnType<typeof create>>();
    return (context: IdentitySession) => {
        let runtime = runtimes.get(context);
        if (!runtime) {
            runtime = create(context);
            runtimes.set(context, runtime);
        }
        return runtime;
    };
}
