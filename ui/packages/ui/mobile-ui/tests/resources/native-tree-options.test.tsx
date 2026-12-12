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

import {expect, test, vi} from 'vite-plus/test';
import type * as React from 'react';
import {Children, isValidElement, type ReactElement, type ReactNode} from 'react';
import {DeptTree as NativeTreeOptions} from '../../src/components/DeptTree';
import type {ResourceTreeNode} from '../../src/resources/model/tree';

const state = vi.hoisted(() => ({values: [] as unknown[], index: 0}));
vi.mock('react', async (original) => ({
    ...(await original<typeof React>()),
    useState(initial: unknown) {
        const index = state.index++;
        if (!(index in state.values)) state.values[index] = initial;
        return [
            state.values[index],
            (next: unknown) => {
                state.values[index] = typeof next === 'function' ? next(state.values[index]) : next;
            }
        ];
    }
}));

vi.mock('react-native', () => vi.importActual('react-native-web'));
vi.mock('@lersosa/platform-web-runtime', () => ({useLocale: () => ({t: (key: string) => key})}));
vi.mock('@lersosa/mobile-ui', () => ({
    ClientButton: 'ClientButton',
    ClientText: 'ClientText',
    Surface: 'Surface',
    useMobilePalette: () => ({border: '#ddd', muted: '#666'})
}));
vi.mock('@expo/vector-icons/MaterialCommunityIcons', () => ({default: 'Icon'}));
vi.mock('react-native-paper', () => ({
    Button: 'Button',
    Surface: 'Surface',
    TextInput: 'TextInput',
    Checkbox: 'Checkbox',
    TouchableRipple: 'TouchableRipple'
}));

function nodes(node: ReactNode): ReactElement<Record<string, unknown>>[] {
    return Children.toArray(node).flatMap((child) =>
        isValidElement<Record<string, unknown>>(child) ? [child, ...nodes(child.props.children as ReactNode)] : []
    );
}

const tree: ResourceTreeNode[] = [
    {
        id: 'root',
        label: 'Root',
        children: [
            {
                id: 'branch',
                label: 'Branch',
                children: [
                    {id: 'one', label: 'One'},
                    {id: 'two', label: 'Two'}
                ]
            },
            {id: 'locked', label: 'Locked', disabled: true, children: [{id: 'child', label: 'Child'}]}
        ]
    }
];

function press(value: string, label: string, linked?: boolean, entries = tree) {
    state.values = [];
    const render = () => {
        state.index = 0;
        return NativeTreeOptions({
            label: 'Tree',
            tree: entries,
            value,
            linked,
            onChange(value) {
                next = value;
            }
        });
    };
    let next = value;
    const field = nodes(render()).find((node) => node.props.accessibilityRole === 'combobox');
    expect(field).toBeDefined();
    (required(field).props.onPress as () => void)();
    for (let index = 0; index < 20; index++) {
        const branch = nodes(render()).find((node) => node.props['aria-expanded'] === false && node.props.accessibilityRole === 'button');
        if (!branch) break;
        (branch.props.onPress as () => void)();
    }
    const elements = nodes(render());
    const button = elements.find((element) => element.props.accessibilityLabel === label && element.props.accessibilityRole === 'checkbox');
    if (!button) throw new Error(`Missing tree option ${label}`);
    (button.props.onPress as () => void)();
    return {selected: new Set(next.split(',').filter(Boolean)), elements};
}

test('tree options independently toggle a node by default and deduplicate repeated identifiers', () => {
    const result = press('', 'Root', undefined, [...tree, {id: 'root', label: 'Duplicate'}]);
    expect(result.selected).toEqual(new Set(['root']));
    expect(result.elements.some((entry) => entry.props.label === 'Duplicate')).toBe(false);
});
test('linked selection toggles eligible descendants and preserves disabled selections', () => {
    expect(press('locked,child', 'Root', true).selected).toEqual(new Set(['root', 'branch', 'one', 'two', 'locked', 'child']));
    expect(press('root,branch,one,two,locked,child', 'Root', true).selected).toEqual(new Set(['locked', 'child']));
    expect(press('locked', 'Locked', true).selected).toEqual(new Set(['locked']));
});
test('linked leaf selection updates ancestor checks and preserves disabled unselected nodes', () => {
    expect(press('one', 'Two', true).selected).toEqual(new Set(['one', 'two', 'branch', 'root']));
    expect(press('root,branch,one,two', 'One', true).selected).toEqual(new Set(['two']));
});

function required<T>(value: T | undefined): T {
    if (value === undefined) throw new Error('Missing expected control');
    return value;
}
