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
import {Children, type ComponentProps, isValidElement} from 'react';
import {DataTable, DataTableRow} from '../../src/components/DataTable';
import {DataPager} from '../../src/components/DataPager';
import {SchemaForm} from '../../src/components/SchemaForm';
import {
    resourceCells,
    resourceCollection,
    resourceFields,
    resourceRowKey
} from '../../src/resources/model/resourceTable';

vi.mock('react-native', () => vi.importActual('react-native-web'));
vi.mock('@expo/vector-icons/MaterialCommunityIcons', () => ({default: 'Icon'}));
vi.mock('react-native-paper', () => ({Button: 'Button', Surface: 'Surface', Switch: 'Switch', TextInput: 'TextInput'}));

const t = (key: string) => key;
const record = {record_id: '9223372036854775806', isEnable: false, category: 'a'};
const columns = [
    {name: 'is_enable', label: 'Enabled', kind: 'bool'},
    {name: 'category', label: 'Category', dict_type: 'groups'}
];
const dictionaries = {groups: [{value: 'a', label: 'Alpha', isEnable: false}]};
const currentTable = {primary_key: ['record_id'], columns};

test('metadata resolves snake case keys, exact IDs, dictionary labels and disabled options', () => {
    expect(resourceRowKey(record, currentTable)).toBe('9223372036854775806');
    expect(resourceFields(columns, dictionaries)[1].options).toEqual([{
        value: 'a',
        label: 'Alpha',
        isEnable: false,
        disabled: true
    }]);
    expect(resourceCells(record, columns, dictionaries, undefined, t).map(({value}) => value)).toEqual(['common.no', 'Alpha']);
});

test('a controlled collection forwards record actions, paging and selection', () => {
    const onPageChange = vi.fn();
    const onSelectionChange = vi.fn();
    const renderActions = vi.fn(() => null);
    const source = {
        rows: [record],
        filters: {},
        page: 1,
        pageCount: 2,
        loading: false,
        tableColumns: columns,
        currentTable,
        remove: vi.fn()
    };
    const data = resourceCollection(source);
    expect(data).not.toHaveProperty('remove');
    const view = DataTable({data, t, renderActions, onPageChange, onSelectionChange});
    const pager = Children.toArray(view.props.children).find((node) => isValidElement(node) && node.type === DataPager);
    if (!isValidElement<ComponentProps<typeof DataPager>>(pager)) throw new Error('Missing pager');
    pager.props.onLoadMore?.();
    expect(onPageChange).toHaveBeenCalledWith(2);
    expect(renderActions).toHaveBeenCalledWith(record);
    const row = pager.props.children[0];
    expect(row.type).toBe(DataTableRow);
    if (!isValidElement<ComponentProps<typeof DataTableRow>>(row)) throw new Error('Missing record row');
    expect(row.props.selectionMode).toBe(false);
    row.props.onToggleSelection?.();
    expect(onSelectionChange).toHaveBeenCalledWith(['9223372036854775806']);
});

test('a disabled schema locks inputs and delegates changes by field name', () => {
    const onChange = vi.fn();
    const fields = [{name: 'name', label: 'Name'}];
    const [locked] = SchemaForm({fields, values: {name: 'Old'}, onChange, disabled: true});
    expect(locked.props.editable).toBe(false);
    const [active] = SchemaForm({fields, values: {name: 'Old'}, onChange});
    active.props.onChangeText('New');
    expect(onChange).toHaveBeenCalledWith('name', 'New');
});
