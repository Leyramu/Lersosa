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

import type {ShellEnvironment, ShellEnvironmentValues} from './types';

export function readShellEnvironment(raw: ShellEnvironmentValues = import.meta.env): ShellEnvironment {
    const github = String(raw.VITE_APP_GITHUB_URL || '').trim() || 'https://github.com/leyramu/lersosa';
    return {
        values: {...raw},
        baseApi: String(raw.VITE_APP_BASE_API || '/api'),
        defaultTenantId: String(raw.VITE_APP_TENANT_ID || '315428890103255039'),
        links: {github, docs: String(raw.VITE_APP_DOCS_URL || '').trim() || `${github}/tree/master/doc`},
        development: raw.DEV === true
    };
}

const definitions = [
    {
        name: '@lersosa/module-system',
        enabledFlag: 'VITE_MICRO_FRONTEND_WEB_SYSTEM',
        entryFlag: 'VITE_WEB_REMOTE_SYSTEM_ENTRY',
        manifestExport: 'systemRemoteManifest',
        configureExport: 'configureSystemRemote',
        loadOption: 'loadSystemRemote'
    },
    {
        name: '@lersosa/module-gen',
        enabledFlag: 'VITE_MICRO_FRONTEND_WEB_DEVELOPER_TOOLS',
        entryFlag: 'VITE_WEB_REMOTE_DEVELOPER_TOOLS_ENTRY',
        manifestExport: 'genRemoteManifest',
        configureExport: 'configureGenRemote',
        loadOption: 'loadGenRemote'
    },
    {
        name: '@lersosa/module-demo',
        enabledFlag: 'VITE_MICRO_FRONTEND_WEB_DEMO',
        entryFlag: 'VITE_WEB_REMOTE_DEMO_ENTRY',
        manifestExport: 'demoRemoteManifest',
        configureExport: 'configureDemoRemote',
        loadOption: 'loadDemoRemote'
    },
    {
        name: '@lersosa/module-workflow',
        enabledFlag: 'VITE_MICRO_FRONTEND_WEB_WORKFLOW',
        entryFlag: 'VITE_WEB_REMOTE_WORKFLOW_ENTRY',
        manifestExport: 'workflowRemoteManifest',
        configureExport: 'configureWorkflowRemote',
        loadOption: 'loadWorkflowRemote'
    },
    {
        name: '@lersosa/module-ai',
        enabledFlag: 'VITE_MICRO_FRONTEND_WEB_AI',
        entryFlag: 'VITE_WEB_REMOTE_AI_ENTRY',
        manifestExport: 'aiRemoteManifest',
        configureExport: 'configureAiRemote',
        loadOption: 'loadAiRemote'
    },
    {
        name: '@lersosa/module-stellar',
        enabledFlag: 'VITE_MICRO_FRONTEND_WEB_STELLAR',
        entryFlag: 'VITE_WEB_REMOTE_STELLAR_ENTRY',
        manifestExport: 'stellarRemoteManifest',
        configureExport: 'configureStellarRemote',
        loadOption: 'loadStellarRemote'
    },
    {
        name: '@lersosa/module-oss',
        enabledFlag: 'VITE_MICRO_FRONTEND_WEB_SYSTEM_STORAGE',
        entryFlag: 'VITE_WEB_REMOTE_SYSTEM_STORAGE_ENTRY',
        manifestExport: 'ossRemoteManifest',
        configureExport: 'configureOssRemote',
        loadOption: 'loadOssRemote'
    }
];

export function resolveShellRemotes(env: ShellEnvironment) {
    return definitions.map((definition) => ({
        ...definition,
        enabled: env.values[definition.enabledFlag] === true || String(env.values[definition.enabledFlag]).trim().toLowerCase() === 'true',
        entry: typeof env.values[definition.entryFlag] === 'string' ? String(env.values[definition.entryFlag]) : undefined
    }));
}
