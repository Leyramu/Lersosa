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
import {createElement, type PropsWithChildren} from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {
    ClientButton,
    ClientText,
    mobilePalettes,
    MobileThemeProvider,
    Surface,
    TenantBrandProvider,
    useMobilePalette
} from '../../src/components/ClientComponents';

vi.mock('react-native', () => vi.importActual('react-native-web'));
vi.mock('react-native-paper', () => ({
    MD3DarkTheme: {colors: {}},
    MD3LightTheme: {colors: {}},
    PaperProvider: ({
                        children,
                        settings
                    }: PropsWithChildren<{
        settings?: {
            icon: (props: { name: string; size: number; color: string; direction: string }) => React.ReactNode
        }
    }>) =>
        createElement('div', null, children, settings?.icon({
            name: 'checkbox-marked',
            size: 24,
            color: '#111',
            direction: 'ltr'
        })),
    Button: ({children, textColor}: PropsWithChildren<{
        textColor: string
    }>) => createElement('button', {style: {color: textColor}}, children),
    Surface: 'section'
}));
vi.mock('@expo/vector-icons/MaterialCommunityIcons', () => ({
    default: ({name}: {
        name: string
    }) => createElement('i', {'data-icon': name})
}));

test('Paper selection controls receive the icon renderer rather than falling back to a missing glyph', () => {
    expect(renderToStaticMarkup(createElement(MobileThemeProvider, {palette: mobilePalettes.light}, 'content'))).toContain(
        'data-icon="checkbox-marked"'
    );
});
test('the same generic Native components consume the injected light or dark palette', () => {
    function Probe() {
        expect(useMobilePalette()).toBe(mobilePalettes.dark);
        return createElement(Surface, null, createElement(ClientText, null, 'native-theme'));
    }

    expect(renderToStaticMarkup(createElement(MobileThemeProvider, {palette: mobilePalettes.dark}, createElement(Probe)))).toContain('native-theme');
    expect(mobilePalettes.dark.surface).not.toBe(mobilePalettes.light.surface);
});

test('primary button text adapts to light and dark tenant colors', () => {
    const buttonWith = (primaryColor: string) =>
        renderToStaticMarkup(createElement(TenantBrandProvider, {primaryColor}, createElement(ClientButton, {label: 'Apply'})));
    expect(buttonWith('#5b9cf6')).toContain('color:#000');
    expect(buttonWith('#3153a4')).toContain('color:#fff');
});
