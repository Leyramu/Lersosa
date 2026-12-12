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

import {type PropsWithChildren, useMemo, useSyncExternalStore} from 'react';
import {SafeAreaProvider} from 'react-native-safe-area-context';
import {StatusBar} from 'expo-status-bar';
import {I18nextProvider} from 'react-i18next';
import {Provider as ReduxProvider} from 'react-redux';
import {mobilePalettes, MobileThemeProvider, TenantBrandProvider} from '@lersosa/mobile-ui';
import {TenantClientProfileProvider, TenantClientServicesProvider} from '@lersosa/platform-mobile-runtime';
import {IdentityProvider, useIdentity} from '../../features/identity';
import {NavigationProvider} from '../../features/navigation';
import {NotificationsProvider} from '../../features/notifications';
import {RemotesProvider} from '../../features/remotes';
import {PreferencesProvider, usePreferences} from '../../features/preferences';
import type {MobileApplication} from '../bootstrap/createMobileApplication';

function ScopedProviders({application, children}: PropsWithChildren<{ application: MobileApplication }>) {
    const identity = useIdentity();
    const scope = useMemo(
        () => ({
            userId: identity.session.userId,
            tenantId: identity.tenantId,
            clientId: application.config.clientId,
            revision: identity.revision
        }),
        [identity.session.userId, identity.tenantId, identity.revision, application.config.clientId]
    );
    const authenticated = identity.session.phase === 'authenticated';

    const profile = useMemo(
        () => ({
            tenantId: identity.tenantId,
            clientId: application.config.clientId,
            clientKey: application.config.clientKey,
            displayName: 'Lersosa',
            remotes: []
        }),
        [identity.tenantId, application.config]
    );
    const services = useMemo(
        () => ({
            request: {
                get: async <T, >(url: string, options?: Parameters<ReturnType<typeof application.identity.getContext>['request']['get']>[1]) =>
                    application.identity.getContext().request.get<T>(url, options),
                post: async <T, >(
                    url: string,
                    body?: unknown,
                    options?: Parameters<ReturnType<typeof application.identity.getContext>['request']['post']>[2]
                ) => application.identity.getContext().request.post<T>(url, body, options),
                put: async <T, >(url: string, body?: unknown) => application.identity.getContext().request.put<T>(url, body),
                delete: async <T, >(url: string) => application.identity.getContext().request.delete<T>(url)
            },
            getSession: () => application.identity.getSnapshot().session,
            subscribeSession: application.identity.subscribe,
            navigate: application.routes.navigate,
            getPath: application.routes.getSnapshot,
            subscribePath: application.routes.subscribe,
            logout: application.identity.logout
        }),
        [application]
    );
    return (
        <TenantClientProfileProvider profile={profile}>
            <TenantClientServicesProvider services={services}>
                <NavigationProvider store={application.navigation} scope={scope} authenticated={authenticated}>
                    <NotificationsProvider store={application.notifications} scope={scope}
                                           authenticated={authenticated}>
                        <RemotesProvider store={application.remotes} scope={scope} authenticated={authenticated}>
                            {children}
                        </RemotesProvider>
                    </NotificationsProvider>
                </NavigationProvider>
            </TenantClientServicesProvider>
        </TenantClientProfileProvider>
    );
}

function Theme({application, children}: PropsWithChildren<{ application: MobileApplication }>) {
    const {preferences} = usePreferences();
    const system = useSyncExternalStore(application.device.subscribeColorScheme, application.device.colorScheme, application.device.colorScheme);
    const theme = preferences.theme === 'system' ? (system === 'dark' ? 'dark' : 'light') : preferences.theme,
        palette = mobilePalettes[theme];
    return (
        <MobileThemeProvider palette={palette}>
            <StatusBar style={theme === 'dark' ? 'light' : 'dark'}/>
            <TenantBrandProvider primaryColor={palette.primary}>{children}</TenantBrandProvider>
        </MobileThemeProvider>
    );
}

export function AppProviders({application, children}: PropsWithChildren<{ application: MobileApplication }>) {
    return (
        <ReduxProvider store={application.hostStore.store}>
            <SafeAreaProvider>
                <I18nextProvider i18n={application.i18n}>
                    <PreferencesProvider store={application.preferences}
                                         changeLanguage={application.i18n.changeLanguage.bind(application.i18n)}>
                        <Theme application={application}>
                            <IdentityProvider store={application.identity}>
                                <ScopedProviders application={application}>{children}</ScopedProviders>
                            </IdentityProvider>
                        </Theme>
                    </PreferencesProvider>
                </I18nextProvider>
            </SafeAreaProvider>
        </ReduxProvider>
    );
}
