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

import {describe, expect, test} from 'vite-plus/test';
import {ApiError, buildAuthHeaders, normalizeApiError, normalizeApiResponse} from '../../../src/adapters/request/core';
import {serializeApiRequestData} from '../../../src/adapters/request/client';

describe('shared API core', () => {
    test('adds token and tenant headers without mutating the source', () => {
        const source = {Accept: 'application/json'};
        expect(buildAuthHeaders(source, 'token-value', 'tenant-value')).toEqual({
            Accept: 'application/json',
            Authorization: 'Bearer token-value',
            'X-Tenant-Id': 'tenant-value',

        });
        expect(source).toEqual({Accept: 'application/json'});
    });

    test('normalizes successful envelopes and binary responses', () => {
        expect(normalizeApiResponse({data: {code: 200, data: {ok: true}}})).toEqual({
            code: 200,
            data: {ok: true}
        });
        expect(
            normalizeApiResponse({
                data: new Uint8Array([1, 2]),
                responseType: 'arraybuffer'
            })
        ).toEqual(new Uint8Array([1, 2]));
    });

    test('represents unauthorized responses without navigation side effects', () => {
        const error = normalizeApiError({
            response: {status: 401, data: {msg: 'expired'}},
            message: 'Request failed'
        });
        expect(error).toBeInstanceOf(ApiError);
        expect(error).toMatchObject({
            status: 401,
            code: 401,
            unauthorized: true,
            message: 'Session expired. Please sign in again.'
        });
    });

    test('normalizes cancellation and timeout errors', () => {
        expect(normalizeApiError({code: 'ERR_CANCELED', message: 'canceled'}).cancelled).toBe(true);
        expect(normalizeApiError({code: 'ECONNABORTED', message: 'timeout'}).timeout).toBe(true);
    });

    test('serializes Snowflake request fields without converting them to unsafe numbers', () => {
        expect(
            serializeApiRequestData({
                record: {
                    oss_config_id: '2011654592521196',
                    config_key: '2011654592521196'
                }
            })
        ).toBe('{"record":{"oss_config_id":2011654592521196,"config_key":"2011654592521196"}}');
        expect(serializeApiRequestData(undefined)).toBeUndefined();
    });

    test('keeps GraphQL ID variables as JSON strings', () => {
        expect(serializeApiRequestData({
            query: 'query($id: ID!) { user(id: $id) { id } }',
            variables: {id: '9223372036854775807'}
        })).toBe(
            '{"query":"query($id: ID!) { user(id: $id) { id } }","variables":{"id":"9223372036854775807"}}'
        );
    });

    test('passes multipart form data to the browser unchanged', () => {
        const form = new FormData();
        form.append('file', new File(['image'], 'candidate.png'));
        expect(serializeApiRequestData(form)).toBe(form);
    });
});
