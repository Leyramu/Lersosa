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
import {existsSync, readFileSync} from 'node:fs';
import {resolve} from 'node:path';

const source = resolve(import.meta.dirname, '../../src');
test('authentication views render entry state and emit events without owning authentication commands', () => {
    for (const name of ['LoginForm', 'RegisterForm']) {
        const file = resolve(source, `features/identity/components/${name}/${name}.tsx`);
        expect(existsSync(file)).toBe(true);
        expect(readFileSync(file, 'utf8')).not.toMatch(
            /useLoginPage|useRegisterPage|getWebRuntimeAuth|loadAuthBootstrap|saveRememberedLogin|PageBindings/
        );
    }
});
test('session lifecycle publishes host state without deciding routes or rendering failures', () => {
    const file = resolve(source, 'features/identity/hooks/useIdentity.ts');
    expect(existsSync(file)).toBe(true);
    expect(readFileSync(file, 'utf8')).not.toMatch(/react-router|Navigate|useLocation|<Alert|<AppBootstrap/);
});
test('the reusable entry owns no Web, DOM or UI dependency', () => {
    const entry = readFileSync(resolve(source, '../../../platform/authentication/src/entry.ts'), 'utf8');
    expect(entry).not.toMatch(/antd|react-router|platform-web-runtime|window\.|document\.|localStorage/);
});
