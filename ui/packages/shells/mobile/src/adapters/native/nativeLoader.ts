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

import {Platform} from 'react-native';
import {loadRemote, registerRemotes} from '@module-federation/enhanced/runtime';
import type {ModuleArtifactDescriptor} from '@lersosa/contracts-microfrontend';
import {nativeRuntimeVersion} from './nativeRuntimeVersion';

type FederationPort = {
    registerRemotes(this: void, remotes: Array<{ name: string; entry: string }>, options: { force: boolean }): void;
    loadRemote(this: void, name: string): Promise<unknown>;
};

export function createNativeArtifactLoader(target: 'android' | 'ios', runtimeVersion: string, federation: FederationPort) {
    return async (artifact: ModuleArtifactDescriptor): Promise<Record<string, unknown>> => {
        if (artifact.target !== target) throw new Error('Native artifact target does not match this device');
        let secure = false;
        try {
            secure = new URL(artifact.entry).protocol === 'https:';
        } catch {
            /* Reject malformed URLs before registration. */
        }
        if (!secure) throw new Error('Native artifact entry must use HTTPS');
        if (artifact.runtimeVersion !== runtimeVersion) throw new Error('Native artifact runtime version is incompatible');
        if (!artifact.containerName || !/^[A-Za-z_$][\w$]*$/.test(artifact.containerName))
            throw new Error('Native container identity is missing or invalid');
        if (!artifact.exposedModule?.startsWith('./')) throw new Error('Native exposed module is missing or invalid');
        federation.registerRemotes([{name: artifact.containerName, entry: artifact.entry}], {force: true});
        const module = await federation.loadRemote(`${artifact.containerName}/${artifact.exposedModule.slice(2)}`);
        if (!module || typeof module !== 'object') throw new Error('Native remote did not expose a module');
        return module as Record<string, unknown>;
    };
}

export function loadNativeArtifact(artifact: ModuleArtifactDescriptor): Promise<Record<string, unknown>> {
    if (Platform.OS !== 'android' && Platform.OS !== 'ios') return Promise.reject(new Error('Native loader requires Android or iOS'));
    return createNativeArtifactLoader(Platform.OS, nativeRuntimeVersion, {registerRemotes, loadRemote})(artifact);
}
