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

import {describe, expect, test, vi} from 'vite-plus/test';
import {createInstance} from 'i18next';
import {createLocaleResourceRegistry} from '../../../src/adapters/i18n/resourceRegistry';

describe('remote locale ownership', () => {
    test('shares one bundle across repeated configure and releases it after the last consumer', async () => {
        const i18n = createInstance();
        await i18n.init({
            lng: 'zh-CN',
            fallbackLng: 'zh-CN',
            resources: {'zh-CN': {translation: {common: {save: '保存'}}}}
        });
        const registry = createLocaleResourceRegistry(i18n);
        const add = vi.spyOn(i18n, 'addResourceBundle');
        const resources = {'zh-CN': {demo: {table: '表格'}}, 'en-US': {demo: {table: 'Table'}}};
        const first = registry.registerResources('demo/table', resources);
        const second = registry.registerResources('demo/table', resources);
        expect(add).toHaveBeenCalledTimes(2);
        expect(i18n.t('demo.table')).toBe('表格');
        await i18n.changeLanguage('en-US');
        expect(i18n.t('demo.table')).toBe('Table');
        first();
        first();
        expect(i18n.t('demo.table')).toBe('Table');
        second();
        expect(i18n.hasResourceBundle('zh-CN', 'demo/table')).toBe(false);
        expect(i18n.t('demo.table')).toBe('demo.table');
        expect(i18n.t('common.save')).toBe('保存');
        const next = registry.registerResources('demo/table', resources);
        expect(i18n.t('demo.table')).toBe('Table');
        next();
    });

    test('preserves fixed fallback namespaces and another remote during disposal', async () => {
        const i18n = createInstance();
        await i18n.init({lng: 'zh-CN', fallbackNS: ['ui'], resources: {'zh-CN': {ui: {login: {title: '登录'}}}}});
        const registry = createLocaleResourceRegistry(i18n);
        const release = registry.registerResources('roles', {'zh-CN': {role: '角色'}, 'en-US': {role: 'Role'}});
        const other = registry.registerResources('users', {'zh-CN': {user: '用户'}, 'en-US': {user: 'User'}});
        release();
        expect(i18n.t('login.title')).toBe('登录');
        expect(i18n.t('user')).toBe('用户');
        expect(i18n.options.fallbackNS).toEqual(['ui', 'users']);
        other();
    });
});
