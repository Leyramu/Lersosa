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

export function createRouteState(prepare?: (path: string) => Promise<void> | undefined) {
    const tabs = ['/app/dashboard', '/app/search', '/app/notifications', '/app/profile'];
    const stacks = new Map(tabs.map((tab) => [tab, [tab]]));
    let activeTab = tabs[0],
        request = 0;
    const listeners = new Set<() => void>();
    const emit = () => listeners.forEach((listener) => listener());
    const tabFor = (location: string) => {
        const path = location.split(/[?#]/, 1)[0];
        return path === '/app/dashboard'
            ? tabs[0]
            : path.startsWith('/app/notifications')
                ? tabs[2]
                : path === '/app/profile' || path === '/app/settings'
                    ? tabs[3]
                    : tabs[1];
    };
    const history = () => stacks.get(activeTab) ?? [activeTab];
    return {
        getSnapshot: () => history().at(-1) ?? activeTab,
        getActiveTab: () => activeTab,
        subscribe(this: void, listener: () => void) {
            listeners.add(listener);
            return () => {
                listeners.delete(listener);
            };
        },
        navigate(this: void, path: string, replace = false) {
            if (!path.startsWith('/app/') || path.includes('\\')) return;
            const current = ++request;
            if (history().at(-1) === path) return;
            const commit = () => {
                if (current !== request) return;
                activeTab = tabFor(path);
                const previous = history();
                const existing = replace ? -1 : previous.lastIndexOf(path);
                stacks.set(activeTab, existing >= 0 ? previous.slice(0, existing + 1) : replace ? [...previous.slice(0, -1), path] : [...previous, path]);
                emit();
            };
            const pending = prepare?.(path);
            if (pending) void pending.then(commit, commit);
            else commit();
        },
        selectTab(this: void, path: string) {
            if (!tabs.includes(path)) return;
            request++;
            if (activeTab === path) return;
            activeTab = path;
            emit();
        },
        back(this: void, fallback?: string) {
            request++;
            const previous = history();
            if (previous.length > 1) stacks.set(activeTab, previous.slice(0, -1));
            else if (fallback && previous[0] !== fallback) {
                activeTab = tabFor(fallback);
                stacks.set(activeTab, [fallback]);
            } else return false;
            emit();
            return true;
        },
        reset(this: void) {
            request++;
            for (const tab of tabs) stacks.set(tab, [tab]);
            activeTab = tabs[0];
            emit();
        },
        dispose(this: void) {
            request++;
            listeners.clear();
        }
    };
}
