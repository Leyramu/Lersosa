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

import {type PropsWithChildren, useMemo} from 'react';
import {App as AntdApp, ConfigProvider} from 'antd';
import {Provider} from 'react-redux';
import {BrowserRouter} from 'react-router-dom';
import {I18nextProvider} from 'react-i18next';
import {IdentityProvider, useIdentity} from '@/features/identity';
import {NavigationProvider} from '@/features/navigation';
import {RemotesProvider} from '@/features/remotes';
import {NotificationsProvider} from '@/features/notifications';
import {PreferencesProvider, useLocale, useWebTheme} from '@/features/preferences';
import {AccessBoundary} from '../router/AccessBoundary';
import type {ShellBindings} from '../bootstrap';

function ThemedProviders({bindings, children}: PropsWithChildren<{ bindings: ShellBindings }>) {
    const {antdLocale} = useLocale();
    const webTheme = useWebTheme();

  return (
      <Provider store={bindings.store}>
          <ConfigProvider locale={antdLocale} theme={webTheme}>
        <AntdApp>
          <BrowserRouter>
              <IdentityProvider ports={bindings.identity}>
                  <ScopedProviders bindings={bindings}>{children}</ScopedProviders>
              </IdentityProvider>
          </BrowserRouter>
        </AntdApp>
      </ConfigProvider>
    </Provider>
  );
}

function ScopedProviders({bindings, children}: PropsWithChildren<{ bindings: ShellBindings }>) {
    const identity = useIdentity();
    const scope = useMemo(
        () => ({
            userId: String(identity.user.userId || identity.user.username || 'anonymous'),
            tenantId: identity.tenantId,
            clientId: String(bindings.environment.values.VITE_APP_CLIENT_ID || 'admin'),
            revision: identity.revision
        }),
        [identity.user.userId, identity.user.username, identity.tenantId, identity.revision, bindings.environment]
    );
  return (
      <NavigationProvider ports={bindings.navigation} scope={scope} authenticated={identity.session.isAuthenticated}>
          <NotificationsProvider ports={bindings.notifications} scope={scope}
                                 authenticated={identity.session.isAuthenticated}>
              <RemotesProvider ports={bindings.remotes} scope={scope} authenticated={identity.session.isAuthenticated}>
                  <AccessBoundary logoUrl={bindings.logoUrl}
                                  removeInitialLoader={bindings.workspace.removeInitialLoader}>
                      {children}
                  </AccessBoundary>
              </RemotesProvider>
          </NotificationsProvider>
      </NavigationProvider>
  );
}

export function AppProviders({bindings, children}: PropsWithChildren<{ bindings: ShellBindings }>) {
    return (
        <I18nextProvider i18n={bindings.i18n}>
            <PreferencesProvider ports={bindings.preferences}>
                <ThemedProviders bindings={bindings}>{children}</ThemedProviders>
            </PreferencesProvider>
        </I18nextProvider>
  );
}
