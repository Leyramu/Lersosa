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

import {createInstance} from 'i18next';
import {initReactI18next} from 'react-i18next';
import LanguageDetector from 'i18next-browser-languagedetector';
import type {LocaleRegistration, ShellI18n} from './types';

export function createShellI18n(fixedLocales: readonly LocaleRegistration[]): ShellI18n {
    const i18n = createInstance();

    void i18n
        .use(LanguageDetector)
        .use(initReactI18next)
        .init({
            resources: {
                'zh-CN': {
                    translation: {}, ...Object.fromEntries(fixedLocales.map(({
                                                                                 owner,
                                                                                 resources
                                                                             }) => [owner, resources['zh-CN']]))
                },
                'en-US': {
                    translation: {}, ...Object.fromEntries(fixedLocales.map(({
                                                                                 owner,
                                                                                 resources
                                                                             }) => [owner, resources['en-US']]))
                }
            },
            fallbackNS: fixedLocales.map(({owner}) => owner),
            fallbackLng: 'zh-CN',
            initAsync: false,
            react: {bindI18nStore: 'added removed'},
            interpolation: {
                escapeValue: false
            },
            detection: {
                order: ['localStorage', 'navigator'],
                lookupLocalStorage: 'lersosa-locale'
            }
        });

    return i18n;
}
