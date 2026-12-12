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

import {Appearance, BackHandler, Linking, Platform} from 'react-native';
import {randomValues} from './randomValues';

export const device = {
    target: Platform.OS === 'web' ? ('web' as const) : Platform.OS === 'ios' ? ('ios' as const) : ('android' as const),
    generateId(this: void) {
        const words = randomValues(new Uint32Array(2));
        return ((BigInt(words[0] & 0x7fffffff) << 32n) | BigInt(words[1]) | (1n << 60n)).toString();
    },
    openURL: async (url: string) => {
        if (!/^(https?:|mailto:|tel:)/i.test(url)) throw new Error('Unsupported link');
        await Linking.openURL(url);
    },
    colorScheme: () => Appearance.getColorScheme() || 'light',
    subscribeColorScheme: (listener: () => void) => {
        const sub = Appearance.addChangeListener(listener);
        return () => sub.remove();
    },
    subscribeBack: (listener: () => boolean) => {
        if (Platform.OS === 'web') return () => {
        };
        const sub = BackHandler.addEventListener('hardwareBackPress', listener);
        return () => sub.remove();
    },
    subscribeURL: (listener: (url: string) => void) => {
        const sub = Linking.addEventListener('url', (event) => listener(event.url));
        return () => sub.remove();
    },
    initialURL: async () => (await Linking.getInitialURL()) ?? null
};

export {cryptography} from './randomValues';
