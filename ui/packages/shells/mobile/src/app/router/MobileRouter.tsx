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

import {useEffect, useState, useSyncExternalStore} from 'react';
import {useTranslation} from 'react-i18next';
import {ClientState, useMobilePalette} from '@lersosa/mobile-ui';
import {findMenuByPath} from '@lersosa/platform-web-runtime/access-control/model';
import {AccountProfile, AuthenticationForm, useIdentity} from '../../features/identity';
import {
    ApplicationLauncher,
    BottomNavigation,
    LauncherSearch,
    LauncherShortcut,
    NavigationBack,
    RecentPages,
    useNavigation
} from '../../features/navigation';
import {WorkspaceFrame, WorkspaceHome} from '../../features/workspace';
import {SettingsPanel, usePreferences} from '../../features/preferences';
import {NoticePanel, useNotifications} from '../../features/notifications';
import {RemoteView} from '../../features/remotes';
import type {MobileApplication} from '../bootstrap/createMobileApplication';

export function MobileRouter({application}: { application: MobileApplication }) {
    const identity = useIdentity(),
        navigation = useNavigation(),
        {unread} = useNotifications(),
        {preferences} = usePreferences(),
        {t} = useTranslation(),
        palette = useMobilePalette();
    const location = useSyncExternalStore(application.routes.subscribe, application.routes.getSnapshot, application.routes.getSnapshot),
        [mode, setMode] = useState<'login' | 'register'>('login');
    const path = location.split(/[?#]/, 1)[0];
    const isLauncher = path === '/app/search' || path === '/app/menu';
    const noticeId = path.startsWith('/app/notifications/') ? path.slice('/app/notifications/'.length) : undefined;
    const unreadOnly = location === '/app/notifications?filter=unread';
    const activeTab = application.routes.getActiveTab();
    const isSubpage = !isLauncher && path !== activeTab;
    const selectTab = (target: string) => {
        application.routes.selectTab(target);
    };
    const back = () => application.routes.back(isSubpage ? activeTab : undefined);
    const navigate = (target: string) => {
        if (/^(https?:|mailto:|tel:)/i.test(target)) void application.device.openURL(target);
        else application.routes.navigate(target);
    };
    const openNotice = (id: string) => navigate('/app/notifications/' + encodeURIComponent(id));
    const {visit} = navigation;
    useEffect(() => {
        visit(path);
    }, [visit, path]);
    useEffect(
        () => application.device.subscribeBack(() => application.routes.back(isSubpage ? activeTab : undefined)),
        [application, isSubpage, activeTab]
    );
    useEffect(() => {
        const follow = (url: string, replace = false) => {
            try {
                const parsed = new URL(url);
                if (parsed.pathname.startsWith('/app/')) application.routes.navigate(parsed.pathname + parsed.search + parsed.hash, replace);
            } catch {
                /* Ignore malformed external navigation. */
            }
        };
        void application.device.initialURL().then((url) => {
            if (url) follow(url, application.routes.getSnapshot() === '/app/dashboard');
        });
        return application.device.subscribeURL(follow);
    }, [application]);
    if (identity.session.phase === 'checking' && identity.entryState.busy !== 'login') return <ClientState
        title={t('identity.checking')} loading/>;
    if (identity.session.phase !== 'authenticated')
        return (
            <WorkspaceFrame backgroundColor={palette.surface} keyboardAvoidance>
                <AuthenticationForm mode={mode} onMode={setMode} openAuthorization={application.device.openURL}/>
            </WorkspaceFrame>
        );
    const menu = findMenuByPath(path, navigation.routes);
    const content =
        path === '/app/dashboard' ? (
            <WorkspaceHome
                launcher={<LauncherShortcut onPress={() => selectTab('/app/search')}/>}
                recent={
                    preferences.visitedTabs && navigation.history.length ?
                        <RecentPages navigate={navigate} compact={preferences.compactNavigation}/> : null
                }
            />
        ) : isLauncher ? (
            <ApplicationLauncher navigate={navigate}/>
        ) : path === '/app/settings' ? (
            <SettingsPanel/>
        ) : activeTab === '/app/notifications' ? (
            <NoticePanel
                key={identity.revision}
                noticeId={noticeId}
                unreadOnly={unreadOnly}
                onFilter={(filterUnread) => application.routes.navigate(filterUnread ? '/app/notifications?filter=unread' : '/app/notifications', true)}
                onOpen={openNotice}
            />
        ) : path === '/app/profile' ? (
            <AccountProfile loadTenants={application.loadTenants} clientKey={application.config.clientKey}
                            openSettings={() => navigate('/app/settings')}/>
        ) : navigation.loading ? (
            <ClientState loading title={t('workspace.loading')}/>
        ) : menu?.component ? (
            <RemoteView key={identity.revision + ':' + menu.component} component={menu.component}/>
        ) : (
            <ClientState title={t('workspace.error')}/>
        );
    const title =
        menu?.title ||
        t(
            path === '/app/dashboard'
                ? 'workspace.home'
                : path === '/app/settings'
                    ? 'workspace.settings'
                    : activeTab === '/app/notifications'
                        ? 'workspace.notices'
                        : activeTab === '/app/profile'
                            ? 'workspace.account'
                            : isLauncher
                                ? 'workspace.apps'
                                : 'workspace.home'
        );
    return (
        <WorkspaceFrame
            title={title}
            subtitle={path === '/app/dashboard' ? identity.tenantName : undefined}
            headerContent={isLauncher ? <LauncherSearch/> : null}
            keyboardAvoidance={isLauncher}
            scrollable={!isLauncher && !menu?.component && !(activeTab === '/app/notifications' && !noticeId)}
            backgroundColor={isSubpage || isLauncher ? palette.surface : palette.background}
            toolbar={isSubpage ? <NavigationBack onPress={back}/> : null}
            navigation={<BottomNavigation current={activeTab} unread={unread} navigate={selectTab}/>}
        >
            {content}
        </WorkspaceFrame>
    );
}
