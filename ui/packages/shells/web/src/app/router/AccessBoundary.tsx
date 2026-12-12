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

import {Fragment, type PropsWithChildren, useState} from 'react';
import {Navigate, useLocation} from 'react-router-dom';
import {useIdentity} from '@/features/identity';
import {RemoteStatus, useRemotes} from '@/features/remotes';
import {StartupBoundary} from '@/features/workspace';
import {resolveAuthenticatedRedirect, ROUTES} from './routes';

type SessionState = { phase: 'anonymous' } | { phase: 'checking'; token: string } | {
    phase: 'authenticated';
    token: string
};
const PUBLIC_ROUTES = new Set<string>([ROUTES.LOGIN, ROUTES.REGISTER]);

export function shouldRedirectAuthenticatedLogin(session: SessionState, token: string): boolean {
    return Boolean(token) && session.phase === 'authenticated' && session.token === token;
}

export function AccessBoundary({
                                   children,
                                   removeInitialLoader,
                                   logoUrl
                               }: PropsWithChildren<{ logoUrl?: string; removeInitialLoader?: () => () => void }>) {
    const location = useLocation();
    const {session, hasToken, revision} = useIdentity();
    const remotes = useRemotes();
    const ready = remotes.startupReady && (!hasToken || (session.isAuthenticated && remotes.ready));
    const [displayed, setDisplayed] = useState(-1);
    if (session.isAuthenticated && remotes.ready && displayed !== revision) setDisplayed(revision);
    const canDisplay = remotes.ready || displayed === revision;
    const publicRoute = PUBLIC_ROUTES.has(location.pathname);
    let content = children;
    if (publicRoute && location.pathname === ROUTES.LOGIN && session.isAuthenticated && hasToken && remotes.ready) {
        content = <Navigate to={resolveAuthenticatedRedirect(location.search)} replace/>;
    } else if (!publicRoute && !hasToken) {
        const redirect = `${location.pathname}${location.search}${location.hash}`;
        content = <Navigate to={`${ROUTES.LOGIN}?redirect=${encodeURIComponent(redirect)}`} replace/>;
    } else if ((!publicRoute || session.isAuthenticated) && remotes.error) {
        content = <RemoteStatus inline failed onRetry={() => void remotes.retry()}/>;
    } else if (!publicRoute && (!session.isAuthenticated || !canDisplay)) content = null;
    return (
        <StartupBoundary logoUrl={logoUrl} ready={ready} removeInitialLoader={removeInitialLoader}>
            <Fragment key={publicRoute ? 'public' : `${revision}:${remotes.revision}`}>{content}</Fragment>
        </StartupBoundary>
    );
}
