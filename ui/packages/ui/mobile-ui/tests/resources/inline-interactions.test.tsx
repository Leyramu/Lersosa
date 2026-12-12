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

import type * as React from 'react';
import {Children, isValidElement, type ReactElement, type ReactNode} from 'react';
import {beforeEach, expect, test, vi} from 'vite-plus/test';
import {SearchFields, SearchPanel} from '../../src/components/SearchPanel';
import {NativeOptions, SchemaForm} from '../../src/components/SchemaForm';
import {NativeFormDialog, NativeResourceDialog} from '../../src/components/FormDrawer';
import {Toolbar} from '../../src/components/Toolbar';
import {DataPager, usePullToRefresh} from '../../src/components/DataPager';
import {FlatList} from 'react-native';

vi.mock('react-native', () => vi.importActual('react-native-web'));
vi.mock('@lersosa/platform-web-runtime', () => ({useLocale: () => ({t: (key: string) => key})}));
vi.mock('react-native-paper', () => ({
    Switch: 'Switch',
    TouchableRipple: 'TouchableRipple',
    List: {Item: 'ListItem'},
    Checkbox: 'Checkbox',
    RadioButton: 'RadioButton'
}));

const state = vi.hoisted(() => ({values: [] as unknown[], index: 0, effects: [] as (() => void)[]}));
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
    },
    useRef: (current: unknown) => {
        const index = state.index++;
        if (!(index in state.values)) state.values[index] = {current};
        return state.values[index];
    },
    useContext: () => undefined,
    useMemo: (factory: () => unknown) => factory(),
    useCallback: (callback: unknown) => callback,
    useEffect: (effect: () => void) => state.effects.push(effect)
}));
vi.mock('@lersosa/mobile-ui', async () => ({
    ClientActionContext: (await import('react')).createContext(null),
    ClientButton: 'ClientButton',
    ClientField: 'ClientField',
    ClientText: 'ClientText',
    Surface: 'Surface',
    useMobilePalette: () => ({text: '#111'})
}));

beforeEach(() => {
    state.values = [];
    state.index = 0;
    state.effects = [];
});

function button(node: ReactNode, label: string): () => void | Promise<void> {
    const nodes = Children.toArray(node).filter(isValidElement) as ReactElement<{
        label?: string;
        accessibilityLabel?: string;
        onPress?: () => void;
        children?: ReactNode;
        footer?: ReactNode;
    }>[];
    for (const element of nodes) {
        if ((element.props.label === label || element.props.accessibilityLabel === label) && element.props.onPress) return element.props.onPress;
        const nested = button([element.props.children, element.props.footer], label);
        if (nested !== missing) return nested;
    }
    return missing;
}

function missing() {
    throw new Error('Missing action');
}

function elements(node: ReactNode): ReactElement<Record<string, unknown>>[] {
    return Children.toArray(node).flatMap((child) =>
        isValidElement<Record<string, unknown>>(child) ? [child, ...elements(child.props.children as ReactNode)] : []
    );
}

test('toolbar opens filters and more in overlays without inserting them into the page flow', () => {
    const render = () => {
        state.index = 0;
        return Toolbar({
            filterLabel: 'Filter',
            moreLabel: 'More',
            children: ['Primary', <ViewMarker key="filter"/>, 'Commands']
        });
    };
    const trigger = elements(render()).find((element) => element.props.accessibilityLabel === 'Filter');
    expect(trigger).toBeDefined();
    (required(trigger).props.onPress as () => void)();
    const opened = elements(render());
    const dialog = opened.find((element) => element.type === NativeResourceDialog);
    expect(dialog?.props.title).toBe('Filter');
    expect(opened.filter((element) => element.type === ViewMarker)).toHaveLength(1);
    expect(elements(dialog?.props.children as ReactNode).some((element) => element.type === ViewMarker)).toBe(true);
    (required(dialog).props.onClose as () => void)();
    const closing = elements(render()).find((element) => element.type === NativeResourceDialog);
    expect(closing?.props.visible).toBe(false);
    (required(closing).props.onDismiss as () => void)();
    expect(elements(render()).some((element) => element.type === NativeResourceDialog)).toBe(false);
});

test('a More command waits for the native modal dismissal before running', () => {
    const action = vi.fn();
    const render = () => {
        state.index = 0;
        return Toolbar({moreLabel: 'More', children: [null, null, 'Commands']});
    };
    const trigger = elements(render()).find((element) => element.props.accessibilityLabel === 'More');
    (required(trigger).props.onPress as () => void)();
    const scope = elements(render()).find((element) => typeof element.props.value === 'function');
    (required(scope).props.value as (action: () => void) => void)(action);
    expect(action).not.toHaveBeenCalled();
    const modal = elements(render()).find((element) => element.type === NativeResourceDialog);
    expect(modal?.props.visible).toBe(false);
    (required(modal).props.onDismiss as () => void)();
    expect(action).toHaveBeenCalledOnce();
});

function ViewMarker() {
    return null;
}

test('an option field opens a choice list and single choice closes it without a separate select command', () => {
    const onChange = vi.fn();
    const render = () => {
        state.index = 0;
        return NativeOptions({
            label: 'Status',
            value: 'a',
            options: [
                {value: 'a', label: 'Alpha'},
                {value: 'b', label: 'Beta'}
            ],
            onChange
        });
    };
    const initial = elements(render());
    expect(initial.some((element) => element.props.label === 'Beta')).toBe(false);
    const field = initial.find((element) => element.props.accessibilityRole === 'combobox');
    expect(field).toBeDefined();
    (required(field).props.onPress as () => void)();
    const choices = elements(render());
    const beta = choices.find((element) => element.props.accessibilityRole === 'radio' && element.props.accessibilityLabel === 'Beta');
    expect(beta).toBeDefined();
    (required(beta).props.onPress as () => void)();
    expect(onChange).toHaveBeenCalledWith('b');
    expect(elements(render()).some((element) => element.type === NativeResourceDialog)).toBe(false);
});

test('reaching the list end requests the next page once and retains previous records', () => {
    const onLoadMore = vi.fn();
    const render = (page: number, rows: string[]) => {
        state.index = 0;
        return DataPager({
            page,
            rows,
            rowKey: (row) => row,
            renderRow: (row) => <ViewMarker key={row}/>,
            moreLabel: 'More',
            onLoadMore,
            children: rows.map((row) => <ViewMarker key={row}/>)
        });
    };
    const initial = render(1, ['a']);
    const list = elements(initial).find((element) => element.type === FlatList);
    expect(list).toBeDefined();
    (required(list).props.onEndReached as () => void)();
    (required(list).props.onEndReached as () => void)();
    expect(onLoadMore).toHaveBeenCalledOnce();
    const next = elements(render(2, ['b'])).find((element) => element.type === FlatList);
    expect(required(next).props.data as unknown[]).toHaveLength(2);
    expect(required(next).props.showsVerticalScrollIndicator).toBe(false);
    expect(button(initial, 'More')).toBe(missing);
});

test('the next page cannot be requested while the previous page rows are still displayed', () => {
    const onLoadMore = vi.fn();
    const rows = ['a'];
    const render = (page: number) => {
        state.index = 0;
        return DataPager({
            page,
            rows,
            rowKey: (row) => row,
            renderRow: (row) => <ViewMarker key={row}/>,
            moreLabel: 'More',
            onLoadMore,
            children: rows.map((row) => <ViewMarker key={row}/>)
        });
    };
    const first = elements(render(1)).find((element) => element.type === FlatList);
    (required(first).props.onEndReached as () => void)();
    const pending = elements(render(2)).find((element) => element.type === FlatList);
    (required(pending).props.onEndReached as () => void)();
    expect(onLoadMore).toHaveBeenCalledOnce();
});

test('reloading a later page invalidates earlier cached records and refreshes from the beginning', () => {
    const onRefresh = vi.fn();
    const render = (page: number, rows: string[]) => {
        state.index = 0;
        state.effects = [];
        const view = DataPager({
            page,
            rows,
            rowKey: (row) => row,
            renderRow: (row) => <ViewMarker key={row}/>,
            moreLabel: 'More',
            onLoadMore: () => {
            },
            onRefresh,
            children: rows.map((row) => <ViewMarker key={row}/>)
        });
        state.effects.splice(0).forEach((effect) => effect());
        return view;
    };
    const first = elements(render(1, ['a'])).find((element) => element.type === FlatList);
    (required(first).props.onEndReached as () => void)();
    render(2, ['b']);
    expect(onRefresh).not.toHaveBeenCalled();
    render(2, ['updated-b']);
    expect(onRefresh).toHaveBeenCalledOnce();
});

test('pull to refresh requires a downward gesture from the top and ignores repeated release', () => {
    const onRefresh = vi.fn();
    const pull = usePullToRefresh(onRefresh);
    const event = (pageX: number, pageY: number) =>
        ({
            nativeEvent: {
                pageX,
                pageY
            }
        }) as Parameters<NonNullable<typeof pull.panHandlers.onStartShouldSetResponder>>[0];
    pull.panHandlers.onStartShouldSetResponder?.(event(20, 100));
    expect(pull.panHandlers.onMoveShouldSetResponderCapture?.(event(20, 180))).toBe(true);
    pull.panHandlers.onResponderRelease?.(event(20, 180));
    pull.panHandlers.onResponderRelease?.(event(20, 180));
    expect(onRefresh).toHaveBeenCalledOnce();
    pull.onScroll({nativeEvent: {contentOffset: {y: 50}}} as Parameters<typeof pull.onScroll>[0]);
    pull.panHandlers.onStartShouldSetResponder?.(event(20, 100));
    expect(pull.panHandlers.onMoveShouldSetResponderCapture?.(event(20, 180))).toBe(false);
    pull.panHandlers.onResponderRelease?.(event(20, 180));
    expect(onRefresh).toHaveBeenCalledOnce();
});

test('filter fields keep edits local until search and preserve caller commands', () => {
    let filters = {status: 'true'};
    const search = vi.fn();
    const reset = vi.fn();
    const render = () => {
        state.index = 0;
        return SearchFields({
            fields: [{name: 'status', label: 'Status', kind: 'bool'}],
            filters,
            onChange: (change) => {
                filters = {status: (typeof change === 'function' ? change(filters) : change).status};
            },
            onSearch: search,
            onReset: reset,
            t: (key) => key
        });
    };
    const view = render();
    const schema = Children.toArray(view.props.children).find((node) => isValidElement(node) && node.type === SchemaForm);
    if (!isValidElement<React.ComponentProps<typeof SchemaForm>>(schema)) throw new Error('Missing search form');
    schema.props.onChange('status', 'false');
    expect(filters).toEqual({status: 'true'});
    expect(search).not.toHaveBeenCalled();
    void button(render(), 'common.search')();
    expect(filters).toEqual({status: 'false'});
    void button(render(), 'common.search')();
    void button(view, 'common.reset')();
    expect(search).toHaveBeenCalledOnce();
    expect(reset).toHaveBeenCalledOnce();
});

test('cancel discards advanced edits and applying preserves the current search', () => {
    let filters = {name: 'old', status: 'enabled'};
    let setDraftField = (_key: string, _value: string) => {
    };
    const render = () => {
        state.index = 0;
        return SearchPanel({
            searchKey: 'name',
            searchLabel: 'Name',
            hasAdvanced: true,
            filters,
            onChange: (change) => Object.assign(filters, typeof change === 'function' ? change(filters) : change),
            renderAdvanced: (_draft, update) => {
                setDraftField = update;
                return null;
            },
            t: (key) => key
        });
    };
    void button(render(), 'common.filter')();
    render();
    setDraftField('status', 'disabled');
    void button(render(), 'common.cancel')();
    expect(filters.status).toBe('enabled');
    void button(render(), 'common.filter')();
    render();
    setDraftField('status', 'disabled');
    filters = {...filters, name: 'new'};
    void button(render(), 'common.confirm')();
    expect(filters).toEqual({name: 'new', status: 'disabled'});
});

test('save is single flight and a rejected submission keeps the editor open', async () => {
    let reject!: (error: Error) => void;
    const onSubmit = vi.fn(
        () =>
            new Promise<void>((_, fail) => {
                reject = fail;
            })
    );
    const onClose = vi.fn();
    const render = () => {
        state.index = 0;
        return NativeFormDialog({title: 'Edit', children: 'draft', onSubmit, onClose, t: (key) => key});
    };
    const save = button(render(), 'common.save');
    const pending = save();
    void save();
    expect(onSubmit).toHaveBeenCalledTimes(1);
    reject(new Error('Save failed'));
    await pending;
    expect(onClose).not.toHaveBeenCalled();
    expect(state.values).toContain('Save failed');
    expect(button(render(), 'common.save')).not.toBe(missing);
});

function required<T>(value: T | undefined): T {
    if (value === undefined) throw new Error('Missing expected control');
    return value;
}
