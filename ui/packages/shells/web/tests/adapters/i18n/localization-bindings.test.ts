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

type LocalizationModule = {
    backendText: (text: string) => string;
    frontendText: (translate: (key: string) => string, key: string) => string;
};

async function loadLocalizationModule(): Promise<LocalizationModule | null> {
    return import('../../../src/adapters/i18n/resourceRegistry').catch(() => null);
}

function translateFrom(values: Record<string, string>) {
    return (key: string) => values[key] ?? key;
}

describe('localization bindings', () => {
    test('translates frontend keys and preserves backend display text', async () => {
        const localization = await loadLocalizationModule();
        expect(localization).not.toBeNull();
        if (!localization) return;

        const translate = translateFrom({
            'layout.home': '首页',
            'system.user.userName': '用户名'
        });

        expect(localization.frontendText(translate, 'layout.home')).toBe('首页');
        expect(localization.frontendText(translate, 'system.user.userName')).toBe('用户名');
        expect(localization.backendText('后端原始标签')).toBe('后端原始标签');
        expect(localization.backendText('menu.dashboardLabel')).toBe('menu.dashboardLabel');
    });

    test('does not expose backend text mapping helpers', async () => {
        const localization = await loadLocalizationModule();
        expect(localization).not.toBeNull();
        if (!localization) return;

        expect('menuLabelKey' in localization).toBe(false);
        expect('systemColumnLabelKey' in localization).toBe(false);
        expect('localizeLabel' in localization).toBe(false);
    });

    test('keeps backend text untouched when a business locale owner is unavailable', async () => {
        const localization = await loadLocalizationModule();
        expect(localization?.backendText('Related Menus')).toBe('Related Menus');
        expect(localization?.frontendText(translateFrom({}), 'system.tenantPackage.associatedMenu')).toBe('system.tenantPackage.associatedMenu');
    });
});
