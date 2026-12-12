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
import type * as ReactModule from 'react';
import {createElement} from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import type {ShellBindings} from '../../../src/app/bootstrap';
import {WorkspaceRoute} from '../../../src/app/router/WorkspaceRoute';
import {getRouteMeta} from '../../../src/features/navigation/model/routeMeta';

const fixture = vi.hoisted(() => ({
    menus: [{path: '/app/system', title: 'System', children: [{path: '/app/system/user', title: 'Users'}]}],
    routeMeta: vi.fn(),
    setTitle: vi.fn()
}));
vi.mock('react', async (original) => ({
    ...(await original<typeof ReactModule>()),
    useEffect: (effect: () => void) => effect()
}));
vi.mock('react-router-dom', () => ({
    useLocation: () => ({pathname: '/app/system/user'}),
    useNavigate: () => vi.fn(),
    Outlet: () => null
}));
vi.mock('../../../src/features/identity', () => ({
    useIdentity: () => ({user: {username: 'user'}}), AccountMenu: () => null, TenantSwitcher: () => null
}));
vi.mock('../../../src/features/navigation', () => ({
    useNavigation: () => ({
        menus: fixture.menus,
        routeMeta: fixture.routeMeta,
        visit: vi.fn(),
        breadcrumbs: () => [],
        visitedTags: []
    }),
    Sidebar: () => null, TagsView: () => null, SearchControl: () => null, TopNavigation: () => null
}));
vi.mock('../../../src/features/preferences', () => ({
    usePreferences: () => ({preferences: {dynamicTitle: true}}), SettingsPanel: () => null, LanguageSelector: () => null
}));
vi.mock('../../../src/features/notifications', () => ({NoticePanel: () => null}));
vi.mock('../../../src/features/workspace', () => ({
    WorkspaceFrame: () => null, Topbar: () => null, AppMain: () => null,
    useWorkspace: () => ({setSidebarOpened: vi.fn(), setSettingsOpen: vi.fn()})
}));

test('nested route titles use the navigation context route metadata', () => {
    fixture.routeMeta.mockImplementation((path: string) => getRouteMeta(path, fixture.menus));
    const bindings = {
        browser: {setDocumentTitle: fixture.setTitle, fullscreenSupported: () => false},
        environment: {links: {}}
    } as unknown as ShellBindings;
    renderToStaticMarkup(createElement(WorkspaceRoute, {bindings}));
    expect(fixture.setTitle).toHaveBeenCalledWith('Users - Lersosa');
});
