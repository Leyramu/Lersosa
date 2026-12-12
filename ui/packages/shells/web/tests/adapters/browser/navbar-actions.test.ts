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

import {readShellEnvironment} from '../../../src/adapters/environment';
import {expect, test} from 'vite-plus/test';

import {isFullscreenSupported, openNavbarLink, toggleFullscreen} from '../../../src/adapters/browser';

const resolveLinks = (env: Parameters<typeof readShellEnvironment>[0]) => readShellEnvironment(env).links;

test('resolves configurable repository and documentation links', () => {
    expect(
        resolveLinks({
            VITE_APP_GITHUB_URL: 'https://example.test/repository',
            VITE_APP_DOCS_URL: 'https://example.test/docs'
        })
    ).toEqual({
        github: 'https://example.test/repository',
        docs: 'https://example.test/docs'
    });
});

test('uses the repository default branch documentation directory', () => {
    expect(resolveLinks({})).toEqual({
        github: 'https://github.com/leyramu/lersosa',
        docs: 'https://github.com/leyramu/lersosa/tree/master/doc'
    });
});

test('opens navbar links in an isolated tab', () => {
    let received: unknown[] = [];
    openNavbarLink('https://example.test/docs', (...args) => {
        received = args;
        return null;
    });
    expect(received).toEqual(['https://example.test/docs', '_blank', 'noopener,noreferrer']);
});

test('enters and exits fullscreen', async () => {
    const calls: string[] = [];
    const documentLike = {
        fullscreenElement: null as Element | null,
        documentElement: {
            requestFullscreen: async () => void calls.push('enter')
        },
        exitFullscreen: async () => void calls.push('exit')
    };

    expect(await toggleFullscreen(documentLike)).toBe(true);
    documentLike.fullscreenElement = {} as Element;
    expect(await toggleFullscreen(documentLike)).toBe(true);

    expect(calls).toEqual(['enter', 'exit']);
});

test('reports unsupported fullscreen environments without throwing', async () => {
    const unsupportedDocument = {
        fullscreenElement: undefined,
        documentElement: {}
    };

    expect(isFullscreenSupported(unsupportedDocument)).toBe(false);
    expect(await toggleFullscreen(unsupportedDocument)).toBe(false);
});
