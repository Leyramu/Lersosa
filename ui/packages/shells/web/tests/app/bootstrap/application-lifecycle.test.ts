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

import {expect, test, vi} from 'vite-plus/test';
import type {AuthenticationService} from '@lersosa/authentication';
import {createShellApplication} from '../../../src/app/bootstrap';

const storage = () => ({
    getItem: () => null, setItem: () => {
    }, removeItem: () => {
    }
});

function auth() {
    return {
        getToken: () => '',
        getTenantId: () => '',
        getSessionUser: () => undefined,
        isLoggedIn: () => false
    } as unknown as AuthenticationService;
}

test('application instances own their service and store and release a render exactly once', () => {
    const release = vi.fn();
    const createAuthentication = vi.fn(auth);
    const a = createShellApplication({
        createAuthentication,
        storage: storage(),
        eventTarget: new EventTarget(),
        render: () => release
    });
    const b = createShellApplication({
        createAuthentication,
        storage: storage(),
        eventTarget: new EventTarget(),
        render: () => {
        }
    });
    expect(a.service).not.toBe(b.service);
    expect(a.store).not.toBe(b.store);
    a.mount({} as HTMLElement);
    a.dispose();
    a.dispose();
    b.dispose();
    expect(createAuthentication).toHaveBeenCalledTimes(2);
    expect(release).toHaveBeenCalledTimes(1);
});
test('render failure leaves the application disposed and cannot leak a mounted root', () => {
    const app = createShellApplication({
        createAuthentication: auth,
        storage: storage(),
        eventTarget: new EventTarget(),
        render: () => {
            throw new Error('render failed');
        }
    });
    expect(() => app.mount({} as HTMLElement)).toThrow('render failed');
    expect(() => app.mount({} as HTMLElement)).toThrow('disposed');
    app.dispose();
});
