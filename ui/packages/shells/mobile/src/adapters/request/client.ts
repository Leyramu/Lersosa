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

import type {ClientFlagProvider} from '@lersosa/platform-http/client-flag';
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
    ApiError,
    buildAuthHeaders,
    normalizeApiResponse,
    normalizeGraphQLEndpoint,
    parseJsonPreservingInt64
} from '@lersosa/platform-http';
import {scalarInputText} from '@lersosa/platform-http/resource-records';
import {AUTH_ENDPOINTS} from '@lersosa/authentication/endpoints';
import type {TenantClientProfile, TenantRequestOptions, TenantRequestPort} from '@lersosa/platform-mobile-runtime';

export function createTenantRequest(
    profile: TenantClientProfile,
    getToken: () => string,
    onUnauthorized: () => void,
    fetchRequest: typeof fetch = globalThis.fetch,
    apiBaseUrl = '/api',
    createFlag?: ClientFlagProvider
): TenantRequestPort & { dispose(this: void): void } {
    const base = apiBaseUrl.replace(/\/$/, '');
    const lifetime = new AbortController();
    const assertActive = () => {
        if (lifetime.signal.aborted) throw new Error('租户已切换，请在当前租户重新操作。');
    };

    async function request<T>(path: string, method: string, payload?: unknown, options?: TenantRequestOptions): Promise<T> {
        assertActive();
        const token = getToken();
        if (
            ![
                AUTH_ENDPOINTS.LOGIN,
                AUTH_ENDPOINTS.LOGOUT,
                AUTH_ENDPOINTS.CAPTCHA,
                AUTH_ENDPOINTS.VALIDATE_TOKEN,
                AUTH_ENDPOINTS.REGISTER,
                AUTH_ENDPOINTS.TENANT_LIST,
                AUTH_ENDPOINTS.SOCIAL_BINDING
            ].some((endpoint) => endpoint === path) &&
            !token &&
            !options?.allowAnonymous
        )
            throw new ApiError('请先登录所属租户。', {unauthorized: true});
        const query = new URLSearchParams();
        for (const [key, value] of Object.entries(options?.params ?? {})) if (value !== undefined) query.set(key, scalarInputText(value));
        const multipart = typeof FormData !== 'undefined' && payload instanceof FormData;
        const sourceHeaders: Record<string, string> = multipart ? {} : {'Content-Type': 'application/json'};
        for (const [key, value] of Object.entries(options?.headers ?? {})) if (value !== undefined) sourceHeaders[key] = value;
        if (!createFlag) throw new Error('Shell client credentials are not configured');
        sourceHeaders['X-Lersosa-Client-Flag'] = await createFlag();
        assertActive();
        if (token !== getToken()) throw new ApiError('Request session changed', {cancelled: true});
        const pending = new AbortController(),
            cancel = () => pending.abort();
        lifetime.signal.addEventListener('abort', cancel);
        const timeout = options?.timeout === 0 ? undefined : setTimeout(cancel, options?.timeout ?? 30000);
        try {
            const response = await fetchRequest(`${base}${normalizeGraphQLEndpoint(path)}${query.size ? `?${query}` : ''}`, {
                method,
                headers: buildAuthHeaders(sourceHeaders, token, profile.tenantId),
                ...(payload === undefined ? {} : {body: multipart ? (payload as FormData) : JSON.stringify(payload)}),
                signal: pending.signal
            });
            assertActive();
            const data = parseJsonPreservingInt64(await response.text()) as {
                code?: number;
                reason?: string;
                errors?: { extensions?: { code?: string } }[];
                msg?: string
            };
            assertActive();
            const unauthorized =
                response.status === 401 ||
                Number(data?.code) === 401 ||
                data?.errors?.some((error) => ['UNAUTHENTICATED', 'AUTH_TOKEN_INVALID', 'AUTH_TOKEN_MISSING'].includes(error.extensions?.code ?? ''));
            if (unauthorized && token === getToken()) onUnauthorized();
            if (!response.ok) throw new ApiError(data?.msg || '请求失败，请稍后重试。', {
                code: data?.reason,
                status: response.status,
                unauthorized
            });
            if (token !== getToken()) throw new ApiError('Session changed while the request was pending', {cancelled: true});
            return normalizeApiResponse({data}) as T;
        } finally {
            if (timeout !== undefined) clearTimeout(timeout);
            lifetime.signal.removeEventListener('abort', cancel);
        }
    }

    return {
        dispose: () => lifetime.abort(),
        get: (url, options) => request(url, 'GET', undefined, options),
        post: (url, payload, options) => request(url, 'POST', payload, options),
        put: (url, payload, options) => request(url, 'PUT', payload, options),
        delete: (url) => request(url, 'DELETE')
    };
}
