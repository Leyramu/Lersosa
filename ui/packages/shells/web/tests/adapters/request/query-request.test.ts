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

import {expect, test} from 'vite-plus/test';
import {createGraphQLClient} from '@lersosa/platform-http/query';
import {createRequestClient} from '../../../src/adapters/request';

const transport = createRequestClient({clientFlag: async () => 'encrypted-test-flag', baseApi: '/api'});
const {request, configureApiAuthProvider, emitUnauthorized, onApiUnauthorized} = transport;

test('GraphQL QueryClient preserves the existing Axios Bearer and unauthorized lifecycle', async () => {
    const originalAdapter = request.defaults.adapter;
    const restore = configureApiAuthProvider({getAccessToken: () => 'authenticated-session', getTenantId: () => '2'});
    let unauthorized = 0;
    const unsubscribe = onApiUnauthorized(() => unauthorized++);
    const runtime = createGraphQLClient(
        (url, body, options) => request.post(url, body, options),
        '1:2',
        (error) => emitUnauthorized(error, {headers: {Authorization: 'Bearer authenticated-session'}})
    );
    const body = {
        query: 'query PackagesQuery($id:ID!) { tenantPackage(id:$id){id} }',
        operationName: 'PackagesQuery',
        variables: {id: '9007199254740993'}
    };
    try {
        request.defaults.adapter = async (config) => {
            expect(config.url).toBe('/v1/system/tenantpackage/graphql');
            expect(config.headers.get('Authorization')).toBe('Bearer authenticated-session');
            expect(config.signal).toBeInstanceOf(AbortSignal);
            expect(JSON.parse(config.data)).toMatchObject(body);
            return {
                data: {data: {tenantPackage: {id: '9007199254740993'}}},
                status: 200,
                statusText: 'OK',
                headers: {},
                config
            };
        };
        expect(await runtime.post('/system/tenantpackage/graphql', body)).toMatchObject({data: {tenantPackage: {id: '9007199254740993'}}});
        request.defaults.adapter = async (config) => {
            throw {message: 'Request failed', config, response: {status: 401, data: {}}};
        };
        await expect(runtime.post('/system/tenantpackage/graphql', body)).rejects.toMatchObject({
            unauthorized: true,
            status: 401
        });
        expect(unauthorized).toBe(1);
        request.defaults.adapter = async (config) => ({
            data: {errors: [{message: 'expired', extensions: {code: 'UNAUTHENTICATED'}}]},
            status: 200,
            statusText: 'OK',
            headers: {},
            config
        });
        await expect(runtime.post('/system/tenantpackage/graphql', body)).rejects.toMatchObject({unauthorized: true});
        expect(unauthorized).toBe(2);
    } finally {
        runtime.dispose();
        request.defaults.adapter = originalAdapter;
        restore();
        unsubscribe();
    }
});
