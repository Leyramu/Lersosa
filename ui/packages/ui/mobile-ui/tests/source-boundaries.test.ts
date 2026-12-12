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
import {readdirSync, readFileSync} from 'node:fs';
import {resolve} from 'node:path';

test('System native pages compose controls without the whole-page UI export', () => {
    const featureRoot = resolve(import.meta.dirname, '../../../modules/system/src/features');
    for (const name of readdirSync(featureRoot, {
        recursive: true,
        encoding: 'utf8'
    }).filter((file) => file.endsWith('.native.tsx'))) {
        expect(readFileSync(resolve(featureRoot, name), 'utf8'), name).not.toContain('@lersosa/mobile-ui/resource-view');
    }
    const manifest: {
        exports: Record<string, string>
    } = JSON.parse(readFileSync(resolve(import.meta.dirname, '../package.json'), 'utf8'));
    expect(manifest.exports['./resource-view']).toBeUndefined();
});
test('Mobile UI contains generic components and theme data, with no product pages or host services', () => {
    const root = resolve(import.meta.dirname, '../src');
    const webRoot = resolve(root, '../../web-ui/src');
    const directories = (path: string) =>
        readdirSync(path, {withFileTypes: true})
            .filter((entry) => entry.isDirectory())
            .map((entry) => entry.name);
    for (const directory of directories(root)) expect(directories(webRoot)).toContain(directory);
    for (const directory of directories(resolve(root, 'resources'))) expect(directories(resolve(webRoot, 'resources'))).toContain(directory);
    expect(readdirSync(resolve(root, 'theme'))).toContain('MobileThemeProvider.tsx');
    const source = readFileSync(resolve(root, 'components/ClientComponents.tsx'), 'utf8');
    for (const name of ['@lersosa/platform-mobile-runtime', '/api/', '/services/']) expect(source).not.toContain(name);
    expect(source).not.toContain('PaperProvider');
    for (const file of readdirSync(root, {recursive: true, encoding: 'utf8'}).filter((name) => /\.tsx?$/.test(name))) {
        expect(readFileSync(resolve(root, file), 'utf8'), file).not.toContain('@lersosa/web-ui');
    }
});

test('independent Mobile controls use the Web UI component paths', () => {
    const readPackage = (path: string): {
        exports: Record<string, string>
    } => JSON.parse(readFileSync(resolve(import.meta.dirname, path), 'utf8'));
    const mobile = readPackage('../package.json');
    const web = readPackage('../../web-ui/package.json');
    for (const key of [
        './cell-text',
        './data-pager',
        './data-table',
        './dept-tree',
        './form-drawer',
        './info-panel',
        './page-provider',
        './rich-text-editor',
        './schema-form',
        './search-panel',
        './toolbar'
    ]) {
        expect(mobile.exports[key], key).toBe(web.exports[key]);
        expect(readFileSync(resolve(import.meta.dirname, '..', mobile.exports[key]), 'utf8')).toContain('export ');
    }
});

test('visual components own their native styles and share mobile dimensions', () => {
    const src = resolve(import.meta.dirname, '../src');
    const components = readdirSync(resolve(src, 'components')).filter((file) => file.endsWith('.tsx') && file !== 'ResourcePageProvider.tsx');
    for (const file of components) {
        const name = file.replace(/\.tsx$/, '');
        expect(readFileSync(resolve(src, 'components', file), 'utf8'), name).toContain(`'./${name}.styles'`);
        expect(readFileSync(resolve(src, 'components', `${name}.styles.ts`), 'utf8'), name).toContain('StyleSheet.create(');
    }
    expect(readFileSync(resolve(src, 'styles/variables.ts'), 'utf8')).toContain('touchTarget');
});
