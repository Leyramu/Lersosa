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

import {createContext, type PropsWithChildren, useContext, useMemo} from 'react';
import {MD3DarkTheme, MD3LightTheme, PaperProvider} from 'react-native-paper';
import MaterialCommunityIcons from '@expo/vector-icons/MaterialCommunityIcons';
import {ResourceFeedback} from './ResourceFeedback';
import {type MobilePalette, mobilePalettes} from './tokens';

const MobileThemeContext = createContext(mobilePalettes.light);

export function MobileThemeProvider({palette, children}: PropsWithChildren<{ palette: MobilePalette }>) {
    const theme = useMemo(() => {
        const base = palette === mobilePalettes.dark ? MD3DarkTheme : MD3LightTheme;
        return {
            ...base,
            colors: {
                ...base.colors,
                primary: palette.primary,
                onSurface: palette.text,
                surface: palette.surface,
                background: palette.background,
                outline: palette.border
            }
        };
    }, [palette]);
    return (
        <MobileThemeContext.Provider value={palette}>
            <PaperProvider
                theme={theme}
                settings={{
                    icon: ({name, ...props}) => <MaterialCommunityIcons {...props}
                                                                        name={name as keyof typeof MaterialCommunityIcons.glyphMap}/>
                }}
            >
                {children}
                <ResourceFeedback/>
            </PaperProvider>
        </MobileThemeContext.Provider>
    );
}

export function useMobilePalette() {
    return useContext(MobileThemeContext);
}

const defaultBrandColor = '#5b9cf6';

function brandColors(color: string) {
    const channels = [1, 3, 5].map((offset) => {
        const value = Number.parseInt(color.slice(offset, offset + 2), 16) / 255;
        return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
    });
    const luminance = channels[0] * 0.2126 + channels[1] * 0.7152 + channels[2] * 0.0722;
    const contrastOnBlack = (luminance + 0.05) / 0.05;
    const contrastOnWhite = 1.05 / (luminance + 0.05);
    return {color, foreground: contrastOnBlack >= contrastOnWhite ? '#000' : '#fff'};
}

const BrandContext = createContext(brandColors(defaultBrandColor));

export function TenantBrandProvider({primaryColor, children}: PropsWithChildren<{ primaryColor?: string }>) {
    const color = primaryColor && /^#[\da-f]{6}$/i.test(primaryColor) ? primaryColor : defaultBrandColor;
    const brand = useMemo(() => brandColors(color), [color]);
    return <BrandContext.Provider value={brand}>{children}</BrandContext.Provider>;
}

export function useMobileBrand() {
    return useContext(BrandContext);
}
