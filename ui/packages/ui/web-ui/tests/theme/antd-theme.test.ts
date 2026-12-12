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

import {afterEach, expect, test, vi} from 'vite-plus/test';
import {readFileSync} from 'node:fs';
import {applyWebTheme, clearWebTheme, createWebAntdTheme} from '../../src/theme';

afterEach(() => vi.unstubAllGlobals());

test('dark portals and Settings text consume the same dark palette as the root', () => {
  const css = readFileSync(new URL('../../src/theme/index.scss', import.meta.url), 'utf8');
  const dark = css.slice(css.indexOf('.dark {'), css.indexOf('@layer base'));
  expect(dark).toContain('--antd-drawer-bg: var(--antd-bg-elevated)');
  expect(dark).toContain('--antd-dropdown-bg: var(--antd-bg-elevated)');
    const settings = readFileSync(
        new URL('../../../../shells/web/src/features/preferences/components/SettingsPanel/SettingsPanel.scss', import.meta.url),
        'utf8'
    );
  expect(settings).toContain('color: var(--settings-title-color)');
  expect(settings).toContain('color: var(--settings-label-color)');
  expect(dark).toContain('--settings-title-color: var(--text-primary)');
  expect(dark).toContain('--settings-label-color: var(--text-secondary)');
});

test('maps the actual CSS palette to Ant tokens, including dark surfaces and status colors', () => {
  const tokens: Record<string, string> = {
    '--color-primary': '#aabbcc',
    '--color-success': '#67c23a',
    '--color-warning': '#e6a23c',
    '--color-danger': '#f56c6c',
    '--text-primary': '#e5eaf3',
    '--text-secondary': '#a3a6ad',
    '--text-muted': '#73767a',
    '--antd-bg-container': 'rgba(15, 23, 42, 0.78)',
    '--antd-bg-elevated': 'rgba(15, 23, 42, 0.92)',
    '--antd-border': 'rgba(148, 163, 184, 0.22)'
  };
  const result = createWebAntdTheme((name) => tokens[name] ?? 'fixture');
  expect(result.token).toMatchObject({
    colorPrimary: '#aabbcc',
    colorInfo: '#aabbcc',
    colorSuccess: '#67c23a',
    colorWarning: '#e6a23c',
    colorError: '#f56c6c',
    colorText: '#e5eaf3',
    colorBgElevated: 'rgba(15, 23, 42, 0.92)'
  });
  expect(result.components?.Breadcrumb?.linkHoverColor).toBe('#aabbcc');
});

test('default CSS and Sass aliases have one brand source', () => {
  const css = readFileSync(new URL('../../src/theme/index.scss', import.meta.url), 'utf8');
  const variables = readFileSync(new URL('../../src/styles/_variables.scss', import.meta.url), 'utf8');
  expect(css).toContain('--color-primary: #5b9cf6');
  expect(variables).toContain('$color-primary: var(--color-primary)');
  expect(variables).not.toMatch(/\$color-primary:\s*#/);
});

test('registered green skin and unknown skin keep their original primary colors', () => {
  const css = readFileSync(new URL('../../src/theme/index.scss', import.meta.url), 'utf8');
  expect(css).toMatch(/--color-success:\s*#67c23a/);
  expect(css).toMatch(/:root\[data-skin='skin-green'\]\s*\{\s*--color-primary:\s*var\(--color-success\)/);
  expect(css).toMatch(/--color-primary:\s*#5b9cf6/);
  expect(css).not.toContain("[data-skin='unknown']");
});

test('skin defaults, custom primary and dark mode share the root; reset removes overrides', () => {
  const style = new Map<string, string>();
  const classes = new Set<string>();
  const root = {
    dataset: {} as Record<string, string>,
    style: { setProperty: (key: string, value: string) => style.set(key, value), removeProperty: (key: string) => style.delete(key) },
    classList: {
      toggle: (name: string, on: boolean) => (on ? classes.add(name) : classes.delete(name)),
      remove: (name: string) => classes.delete(name)
    }
  };
  vi.stubGlobal('document', { documentElement: root });
  applyWebTheme({ skinName: 'skin-green', sideTheme: 'theme-light', dark: true, primaryColor: '#abc123' });
  expect(root.dataset).toEqual({ skin: 'skin-green', sideTheme: 'theme-light' });
  expect(classes.has('dark')).toBe(true);
  expect(style.get('--color-primary')).toBe('#abc123');
  applyWebTheme({ skinName: 'skin-green', sideTheme: 'theme-dark', dark: false });
  expect(style.has('--color-primary')).toBe(false);
  expect(classes.has('dark')).toBe(false);
  clearWebTheme();
  expect(root.dataset).toEqual({});
});
