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
import {createElement} from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import AppMain from '../../../src/features/workspace/components/AppMain/AppMain';
import AppLayout from '../../../src/features/workspace/components/WorkspaceFrame/WorkspaceFrame';

test('the content view renders the route content supplied by the host', () => {
    const markup = renderToStaticMarkup(createElement(AppMain, {pathname: '/app/system/role'}, createElement('p', null, 'Provided role page')));
    expect(markup).toContain('Provided role page');
    expect(markup).toContain('app-main');
});

test('the layout renders supplied areas and respects the host preferences', () => {
    const markup = renderToStaticMarkup(
        <AppLayout
            className="app-wrapper hideSidebar"
            device="desktop"
            sidebarOpened={false}
            tagsVisible={true}
            onCloseSidebar={() => {
            }}
            sidebar={<span>Sidebar</span>}
            navbar={<span>Navbar</span>}
            tags={<span>Tags</span>}
            settings={<span>Settings</span>}
        >
            <span>Page</span>
        </AppLayout>
    );
    for (const area of ['Sidebar', 'Navbar', 'Tags', 'Settings', 'Page']) expect(markup).toContain(area);
    expect(markup).toContain('hideSidebar');
    expect(markup).toContain('hasTagsView');
    expect(markup).not.toContain('drawer-bg');
});

test('sidebar and color defaults consume the runtime config without requiring local preferences', async () => {
    const {setWebRuntime} = await import('@lersosa/platform-web-runtime');
    const {PreferencesProvider: LayoutPreferencesProvider, usePreferencesContext: useLayoutPreferences} =
        await import('../../../src/features/preferences/state/Provider');
    const config = {
        skinName: 'skin-green',
        sideTheme: 'theme-light' as const,
        themeColor: '#112233',
        darkMode: true,
        registerUser: false,
        ossPreviewListResource: false,
        initPassword: ''
    };
    const restore = setWebRuntime({runtimeConfig: {getRuntimeConfig: () => config}} as never);

    function Probe() {
        const {preferences} = useLayoutPreferences();
        return <p>{JSON.stringify(preferences)}</p>;
    }

    try {
        const markup = renderToStaticMarkup(
            <LayoutPreferencesProvider
                ports={{
                    storage: {
                        getItem: () => null, setItem: () => {
                        }, removeItem: () => {
                        }
                    },
                    getConfig: () => config,
                    subscribeConfig: () => () => {
                    },
                    changeLanguage: () => {
                    },
                    publishLocaleChanged: () => {
                    },
                    readTheme: () => '',
                    subscribeTheme: () => () => {
                    }
                }}
            >
                <Probe/>
            </LayoutPreferencesProvider>
        );
        expect(markup).toContain('&quot;sideTheme&quot;:&quot;light&quot;');
        expect(markup).toContain('#112233');
        expect(markup).toContain('&quot;darkMode&quot;:true');
    } finally {
        restore();
    }
});
