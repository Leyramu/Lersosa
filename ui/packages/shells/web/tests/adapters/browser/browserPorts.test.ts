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
import {
    createBrowserStorage,
    isFullscreenSupported,
    observeViewport,
    openNavbarLink
} from '../../../src/adapters/browser';

test('browser ports preserve storage and external link semantics', () => {
    const values = new Map<string, string>();
    const storage = createBrowserStorage({
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => {
            values.set(key, value);
        },
        removeItem: (key) => {
            values.delete(key);
        }
    });
    storage.setItem('lersosa-layout-preferences', '{}');
    expect(values.get('lersosa-layout-preferences')).toBe('{}');
    const open = vi.fn();
    openNavbarLink('https://docs.test', open);
    expect(open).toHaveBeenCalledWith('https://docs.test', '_blank', 'noopener,noreferrer');
    expect(isFullscreenSupported({})).toBe(false);
});
test('viewport observation releases the exact listener', () => {
    const target = {innerWidth: 600, addEventListener: vi.fn(), removeEventListener: vi.fn()};
    const change = vi.fn();
    const release = observeViewport(change, target);
    expect(change).toHaveBeenCalledWith(600);
    release();
    expect(target.removeEventListener).toHaveBeenCalledWith('resize', target.addEventListener.mock.calls[0][1]);
});
