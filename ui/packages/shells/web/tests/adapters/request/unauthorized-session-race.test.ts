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

import {afterEach, expect, test, vi} from 'vite-plus/test';
import {createRequestClient} from '../../../src/adapters/request';

const transport = createRequestClient({clientFlag: async () => 'encrypted-test-flag', baseApi: '/api'});
const {request, configureApiAuthProvider, onApiUnauthorized} = transport;

const originalAdapter = request.defaults.adapter;
let restoreProvider = () => {
};

afterEach(() => {
    request.defaults.adapter = originalAdapter;
    restoreProvider();
});

test('protected requests wait for refresh and send the rotated token', async () => {
    let token = 'expired';
    restoreProvider = configureApiAuthProvider({
        getAccessToken: () => token,
        getTenantId: () => '',
        ensureAccessToken: async () => {
            token = 'rotated';
        }
    });
    request.defaults.adapter = async (config) => {
        expect(config.headers.get('Authorization')).toBe('Bearer rotated');
        return {data: {}, status: 200, statusText: 'OK', headers: {}, config};
    };
    await request.get('/v1/system/config/graphql');
});

test('a pre-login 401 cannot invalidate a newly authenticated session', async () => {
    let token = '';
    restoreProvider = configureApiAuthProvider({getAccessToken: () => token, getTenantId: () => ''});
    let started = false;
    let rejectRequest: (error: unknown) => void = () => {
    };
    request.defaults.adapter = (config) =>
        new Promise((_resolve, reject) => {
            started = true;
            rejectRequest = (error) => reject({...(error as object), config});
        });
    let unauthorized = 0;
    const unsubscribe = onApiUnauthorized(() => unauthorized++);

    try {
        const pending = request.get('/v1/system/config/page').catch(() => undefined);
        await vi.waitFor(() => expect(started).toBe(true));
        token = 'fresh-token';
        rejectRequest({message: 'Request failed', response: {status: 401, data: {}}});
        await pending;
        expect(unauthorized).toBe(0);
    } finally {
        unsubscribe();
    }
});

test('a 401 for the current token still reports an expired session', async () => {
    restoreProvider = configureApiAuthProvider({getAccessToken: () => 'current-token', getTenantId: () => ''});
    request.defaults.adapter = async (config) => {
        throw {message: 'Request failed', config, response: {status: 401, data: {}}};
    };
    let unauthorized = 0;
    const unsubscribe = onApiUnauthorized(() => unauthorized++);
    try {
        await request.get('/v1/system/config/page').catch(() => undefined);
        expect(unauthorized).toBe(1);
    } finally {
        unsubscribe();
    }
});
