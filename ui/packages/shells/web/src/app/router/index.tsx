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

import {useEffect, useMemo} from 'react';
import {Navigate, useLocation, useNavigate, useRoutes} from 'react-router-dom';
import {useTranslation} from 'react-i18next';
import {AccountProfile, authenticationMessage, LoginForm, RegisterForm, useIdentity} from '@/features/identity';
import {type PermissionMenu, useNavigation} from '@/features/navigation';
import {useRemotes} from '@/features/remotes';
import {WorkspaceHome} from '@/features/workspace';
import {
    findMenuByPath as findPermissionMenu,
    flattenMenuTree as flattenPermissionMenus
} from '@lersosa/platform-web-runtime/access-control/model';
import type {LoginUser, RegisterPayload} from '@lersosa/authentication';
import type {EntryLogin} from '@lersosa/authentication/entry';
import type {ShellBindings} from '../bootstrap';
import {connectShellEvents} from '../bootstrap';
import {WorkspaceRoute} from './WorkspaceRoute';
import {RemoteRoute} from './RemoteRoute';
import {ROUTES} from './routes';

type RoutePermissionMenu = PermissionMenu & { component?: string };
export default function AppRoutes({bindings}: { bindings: ShellBindings }) {
    const {entry, state, user, hasToken} = useIdentity();
    const navigation = useNavigation(),
        remotes = useRemotes();
    const {refresh} = navigation;
    const {retry} = remotes;
    const location = useLocation(),
        navigate = useNavigate();
    const {t} = useTranslation();
    const mode = location.pathname === ROUTES.LOGIN ? 'login' : location.pathname === ROUTES.REGISTER ? 'register' : undefined;
    const tenantId = mode === 'register' ? new URLSearchParams(location.search).get('tenantId') || undefined : undefined;
  useEffect(() => {
      if (mode) void entry.enter(mode, tenantId);
      else entry.leave();
      return () => entry.leave();
  }, [entry, mode, tenantId]);
    useEffect(
        () =>
            connectShellEvents(bindings.eventTarget, {
                navigate: (path, options) => {
                    void navigate(path, options);
                },
                refreshShell: () => {
                    void refresh(true);
                    void retry();
                }
            }),
        [bindings, navigate, refresh, retry]
    );
    const submitLogin = async (values: EntryLogin) => {
        const ok = await entry.login(values);
        if (ok) void navigate(ROUTES.LOGIN + location.search, {replace: true});
        return ok;
    };
    const submitRegister = async (values: RegisterPayload) => {
        const ok = await entry.register(values);
        if (ok) void navigate(ROUTES.LOGIN, {replace: true});
        return ok;
    };
    const selectTenant = (value: string) => {
        void entry.selectTenant(value);
    };
    const reload = () => {
        void entry.reloadBootstrap();
    };
    const authorize = async (source: 'github' | 'gitee') => {
        const url = await entry.authorize(source);
        if (url) bindings.browser.openAuthorization(url);
    };
    const appChildren = useMemo(() => buildAppChildren(navigation.menus, navigation.ready, user), [navigation.menus, navigation.ready, user]);
  return useRoutes([
      {path: ROUTES.HOME, element: <Navigate to={ROUTES.APP.DASHBOARD} replace/>},
    {
      path: ROUTES.LOGIN,
        element:
            state.mode === 'login' ? (
                <LoginForm
                    state={state}
                    pending={hasToken}
                    message={authenticationMessage(state.error, 'login', (key) => String(t(key)))}
                    registerPath={state.tenantId ? ROUTES.REGISTER + '?tenantId=' + encodeURIComponent(state.tenantId) : ROUTES.REGISTER}
                    onSubmit={submitLogin}
                    onTenantChange={selectTenant}
                    onReload={reload}
                    onSocial={authorize}
                />
            ) : null
    },
    {
      path: ROUTES.REGISTER,
        element:
            state.mode !== 'register' ? null : state.registration.ready && !state.registration.enabled ? (
                <Navigate to={ROUTES.LOGIN} replace/>
            ) : (
                <RegisterForm
                    visible={state.registration.ready}
                    state={state}
                    message={authenticationMessage(state.error, 'register', (key) => String(t(key)))}
                    loginPath={ROUTES.LOGIN}
                    onSubmit={submitRegister}
                    onTenantChange={selectTenant}
                    onReload={reload}
                />
            )
    },
      {path: ROUTES.APP.BASE, element: <WorkspaceRoute bindings={bindings}/>, children: appChildren}
  ]);
}

function buildAppChildren(menus: PermissionMenu[], menusReady: boolean, user: LoginUser) {
  const flatMenus = flattenPermissionMenus(menus);
  const routeMenus = flatMenus
    .filter((menu): menu is RoutePermissionMenu => {
      if (menu.hidden && !menu.component) {
        return false;
      }
      if (menu.children?.length) {
        return false;
      }
      return menu.path.startsWith(ROUTES.APP.BASE) && !/^https?:\/\//i.test(menu.path);
    })
    .filter((menu) => menu.path !== ROUTES.APP.DASHBOARD);
  const routes = uniqueByPath(routeMenus).map((menu) => ({
    path: toRelativeAppPath(menu.path),
      element: <RemoteRoute key={menu.path} component={menu.component} title={menu.title}/>
  }));

  return [
    { index: true, element: <Navigate to={ROUTES.APP.DASHBOARD} replace /> },
      {path: 'dashboard', element: <WorkspaceHome/>},
      {path: 'profile', element: <AccountProfile user={user}/>},
    ...routes,
    { path: '*', element: <DatabaseRouteFallback menus={menus} ready={menusReady} /> }
  ];
}

function DatabaseRouteFallback({ menus, ready }: { menus: PermissionMenu[]; ready: boolean }) {
  const location = useLocation();
  if (!ready) {
    return null;
  }
  const menu = findPermissionMenu(location.pathname, menus);
  if (!menu) {
    return <Navigate to={ROUTES.APP.DASHBOARD} replace />;
  }
    return <RemoteRoute key={menu.path} component={menu.component} title={menu.title}/>;
}

function uniqueByPath(menus: PermissionMenu[]): PermissionMenu[] {
  const seen = new Set<string>();
  return menus.filter((menu) => {
    if (seen.has(menu.path)) {
      return false;
    }
    seen.add(menu.path);
    return true;
  });
}

function toRelativeAppPath(path: string): string {
  return path.replace(`${ROUTES.APP.BASE}/`, '');
}
