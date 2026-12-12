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

import {useEffect} from 'react';
import {Outlet, useLocation, useNavigate} from 'react-router-dom';
import {AccountMenu, TenantSwitcher, useIdentity} from '@/features/identity';
import {SearchControl, Sidebar, TagsView, TopNavigation, useNavigation} from '@/features/navigation';
import {LanguageSelector, SettingsPanel, usePreferences} from '@/features/preferences';
import {AppMain, Topbar, useWorkspace, WorkspaceFrame} from '@/features/workspace';
import {NoticePanel} from '@/features/notifications';
import type {ShellBindings} from '../bootstrap';
import {ROUTES} from './routes';

export function WorkspaceRoute({bindings}: { bindings: ShellBindings }) {
    const location = useLocation(),
        routeNavigate = useNavigate();
    const identity = useIdentity(),
        navigation = useNavigation(),
        preferenceAccess = usePreferences();
    const {preferences} = preferenceAccess;
    const {visit} = navigation;
    const layout = useWorkspace(bindings.workspace, preferences);
    const navigate = (path: string) => {
        if (/^(https?:|mailto:|tel:)/i.test(path)) bindings.browser.openLink(path);
        else void routeNavigate(path);
    };
    useEffect(() => {
        visit(location.pathname);
    }, [location.pathname, visit]);
    useEffect(() => {
        const title = navigation.routeMeta(location.pathname).title;
        bindings.browser.setDocumentTitle(preferences.dynamicTitle ? `${title} - Lersosa` : 'Lersosa');
    }, [location.pathname, navigation, preferences.dynamicTitle, bindings]);
    const toggleSidebar = () => layout.setSidebarOpened((opened) => !opened);
    return (
        <WorkspaceFrame
            className={layout.className}
            device={layout.device}
            sidebarOpened={layout.sidebarOpened}
            tagsVisible={preferences.tagsView}
            onCloseSidebar={() => layout.setSidebarOpened(false)}
            sidebar={
                <Sidebar
                    opened={layout.sidebarOpened}
                    showLogo={preferences.sidebarLogo}
                    lightTheme={preferences.sideTheme === 'light'}
                    menus={navigation.menus}
                    pathname={location.pathname}
                    homePath={ROUTES.APP.DASHBOARD}
                    navigate={navigate}
                />
            }
            navbar={
                <Topbar
                    onToggleSidebar={toggleSidebar}
                    onOpenSettings={() => layout.setSettingsOpen(true)}
                    navigation={
                        <TopNavigation
                            topNav={preferences.topNav}
                            pathname={location.pathname}
                            menus={navigation.menus}
                            breadcrumbs={navigation.breadcrumbs(location.pathname)}
                            navigate={navigate}
                        />
                    }
                    tenant={<TenantSwitcher/>}
                    search={<SearchControl menus={navigation.menus} navigate={navigate}/>}
                    notice={<NoticePanel onViewAll={() => navigate(ROUTES.APP.NOTICES)}/>}
                    language={<LanguageSelector/>}
                    account={
                        <AccountMenu
                            username={identity.user.username}
                            onProfile={() => navigate(ROUTES.APP.PROFILE)}
                            onOpenSettings={() => layout.setSettingsOpen(true)}
                            onLogout={async () => {
                                await identity.logout();
                                void routeNavigate(ROUTES.LOGIN, {replace: true});
                            }}
                        />
                    }
                    onGithub={() => bindings.browser.openLink(bindings.environment.links.github)}
                    onDocs={() => bindings.browser.openLink(bindings.environment.links.docs)}
                    fullscreenSupported={bindings.browser.fullscreenSupported()}
                    onFullscreen={() => void bindings.browser.toggleFullscreen()}
                />
            }
            tags={
                <TagsView
                    tags={navigation.visitedTags}
                    showIcons={preferences.tagsIcon}
                    menus={navigation.menus}
                    pathname={location.pathname}
                    homePath={ROUTES.APP.DASHBOARD}
                    navigate={navigate}
                    onClose={(path) => {
                        const next = navigation.closeTag(path, location.pathname);
                        if (next) void routeNavigate(next, {replace: true});
                    }}
                    onCloseOthers={navigation.closeOthersTags}
                    onCloseAll={() => {
                        const next = navigation.closeAllTags();
                        if (next) void routeNavigate(next, {replace: true});
                    }}
                />
            }
            settings={
                <SettingsPanel
                    {...preferenceAccess}
                    open={layout.settingsOpen}
                    sidebarCollapsed={!layout.sidebarOpened}
                    onToggleSidebar={toggleSidebar}
                    onClose={() => layout.setSettingsOpen(false)}
                />
            }
        >
            <AppMain pathname={location.pathname}>
                <Outlet/>
            </AppMain>
        </WorkspaceFrame>
    );
}
