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
import axios, {type AxiosError, AxiosHeaders, type AxiosRequestConfig, type InternalAxiosRequestConfig} from 'axios';
import {REQUEST_TIMEOUT} from './config';
import {isAuthenticationRequest} from '@lersosa/authentication/endpoints';
import {normalizeGraphQLEndpoint} from '@lersosa/platform-http';
import {
    ApiError,
    buildAuthHeaders,
    normalizeApiError,
    normalizeApiResponse,
    parseJsonPreservingInt64,
    stringifyJsonPreservingInt64
} from './core';

export function serializeApiRequestData(data: unknown): unknown {
    if (typeof FormData !== 'undefined' && data instanceof FormData) {
        return data;
    }
    if (data === undefined || data === null || typeof data === 'string') {
        return data;
    }
    if (typeof data === 'object' && 'query' in data && typeof data.query === 'string') {
        return JSON.stringify(data);
    }
    return stringifyJsonPreservingInt64(data);
}

export function createRequestClient(options: {
    baseApi: string;
    clientFlag?: ClientFlagProvider;
    translate?: (key: string) => string
}) {
    const i18n = {t: options.translate ?? ((key: string) => key)};
    type ApiAuthProvider = {
        getAccessToken: () => string;
        getTenantId: () => string;
        ensureAccessToken?: () => Promise<void>;
    };

    type UnauthorizedListener = (error: ApiError) => void;

    let authProvider: ApiAuthProvider = {
        getAccessToken: () => '',
        getTenantId: () => ''
    };
    const unauthorizedListeners = new Set<UnauthorizedListener>();

    function configureApiAuthProvider(provider: ApiAuthProvider): () => void {
        authProvider = provider;
        return () => {
            if (authProvider === provider) {
                authProvider = {
                    getAccessToken: () => '',
                    getTenantId: () => ''
                };
            }
        };
    }

    function onApiUnauthorized(listener: UnauthorizedListener): () => void {
        unauthorizedListeners.add(listener);
        return () => unauthorizedListeners.delete(listener);
    }

    function emitUnauthorized(error: ApiError, config?: AxiosRequestConfig): void {
        const token = authProvider.getAccessToken();
        if (!token || AxiosHeaders.from(config?.headers as AxiosHeaders | undefined)?.get('Authorization') !== `Bearer ${token}`) {
            return;
        }
        for (const listener of unauthorizedListeners) {
            listener(error);
        }
    }

    const request = axios.create({
        baseURL: options.baseApi,
        timeout: REQUEST_TIMEOUT,
        transformRequest: [serializeApiRequestData],
        transformResponse: [parseResponseData],
        headers: {
            'Content-Type': 'application/json;charset=utf-8'
        }
    });

    function parseResponseData(data: unknown): unknown {
        if (typeof data !== 'string' || !data.trim()) {
            return data;
        }
        try {
            return parseJsonPreservingInt64(data);
        } catch {
            return data;
        }
    }

    const requestInterceptor = request.interceptors.request.use((config: InternalAxiosRequestConfig) => {
        if (config.url) config.url = normalizeGraphQLEndpoint(config.url);
        const tenant = authProvider.getTenantId();
        const prepare = async () => {
            const token = authProvider.getAccessToken();
            if (!options.clientFlag) throw new Error('Shell client credentials are not configured');
            const flag = await options.clientFlag();
            if (token !== authProvider.getAccessToken()) throw new ApiError('Request session changed', {cancelled: true});
            if (tenant !== authProvider.getTenantId()) throw new ApiError('Request tenant changed', {cancelled: true});
            const source = AxiosHeaders.from(config.headers).toJSON() as Record<string, string>;
            config.headers = AxiosHeaders.from(buildAuthHeaders({
                ...source,
                'X-Lersosa-Client-Flag': flag
            }, token, authProvider.getTenantId()));
            return config;
        };
        return !isAuthenticationRequest(config.url) && authProvider.ensureAccessToken ? authProvider.ensureAccessToken().then(prepare) : prepare();
    });

    const responseInterceptor = request.interceptors.response.use(
        (response) => {
            try {
                return normalizeApiResponse({
                    data: response.data,
                    request: response.request as { responseType?: string },
                    responseType: response.config.responseType
                }) as typeof response;
            } catch (error) {
                const normalized = localizeApiError(normalizeApiError(error));
                if (normalized.unauthorized) {
                    emitUnauthorized(normalized, response.config);
                }
                return Promise.reject(normalized);
            }
        },
        (error: unknown) => {
            const normalized = localizeApiError(normalizeApiError(error));
            if (normalized.unauthorized) {
                emitUnauthorized(normalized, (error as AxiosError)?.config);
            }
            return Promise.reject(normalized);
        }
    );

    function localizeApiError(error: ApiError): ApiError {
        let message = i18n.t('request.unknownError');
        if (error.message === 'Network Error') {
            message = i18n.t('request.networkError');
        } else if (error.timeout) {
            message = i18n.t('request.timeoutError');
        } else if (error.unauthorized) {
            message = i18n.t('request.sessionExpired');
        }

        return new ApiError(message, {
            code: error.code,
            status: error.status,
            unauthorized: error.unauthorized,
            cancelled: error.cancelled,
            timeout: error.timeout,
            cause: error.cause
        });
    }

    return {
        request,
        configureApiAuthProvider,
        onApiUnauthorized,
        emitUnauthorized,
        async fetch(this: void, input: RequestInfo | URL, init?: RequestInit) {
            await authProvider.ensureAccessToken?.();
            const token = authProvider.getAccessToken(), tenant = authProvider.getTenantId();
            if (!options.clientFlag) throw new Error('Shell client credentials are not configured');
            const flag = await options.clientFlag();
            if (token !== authProvider.getAccessToken() || tenant !== authProvider.getTenantId()) throw new ApiError('Request session changed', {cancelled: true});
            return fetch(
                `${options.baseApi}${normalizeGraphQLEndpoint(typeof input === 'string' ? input : input instanceof URL ? input.href : input.url)}`,
                {
                    ...init,
                    headers: buildAuthHeaders({
                        ...Object.fromEntries(new Headers(init?.headers)),
                        'X-Lersosa-Client-Flag': flag
                    }, token, tenant)
                }
            );
        },
        async readJson(url: string): Promise<unknown> {
            const response = await fetch(url);
            if (!response.ok) throw new Error('Remote registry is unavailable');
            return response.json();
        },
        dispose() {
            unauthorizedListeners.clear();
            request.interceptors.request.eject(requestInterceptor);
            request.interceptors.response.eject(responseInterceptor);
        }
    };
}

export type ShellTransport = ReturnType<typeof createRequestClient>;
