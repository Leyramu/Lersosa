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
import {renderToStaticMarkup} from 'react-dom/server';
import {
    type ResourceDisplayDefinition,
    type ResourceManagementBindings,
    useSystemResourceManagement
} from '../../src/resources/hooks/useSystemResourceManagement';
import type {SystemTable} from '../../src/resources/model';

vi.mock('antd', () => ({
    App: {useApp: () => ({message: {error: vi.fn()}, modal: {confirm: vi.fn()}})}
}));
vi.mock('@lersosa/platform-web-runtime', () => ({
    useLocale: () => ({t: (key: string) => key}),
    translateWebRuntime: (key: string) => key
}));

function mountManagement(importFields?: string[]) {
    const table: SystemTable = {
        resource: 'test',
        table_name: 'test',
        primary_key: ['id'],
        label: 'Test',
        columns: [{
            name: 'name',
            json_name: 'name',
            label: 'Name',
            type: 'string',
            kind: 'string',
            primary: false,
            required: false
        }, {
            name: 'client_secret',
            json_name: 'client_secret',
            label: 'Secret',
            type: 'string',
            kind: 'string',
            primary: false,
            required: false
        }]
    };
    const bindings: ResourceManagementBindings = {
        tables: [table],
        table,
        state: {rows: [], total: 0, page: 1, pageSize: 10, filters: {}, loading: false, error: 'Load failed'},
        dictionaries: {status: [{value: '1', label: 'Active', sort: 1, isEnable: true}]},
        loadRows: vi.fn().mockResolvedValue(undefined),
        setPage: vi.fn(),
        setFilters: vi.fn(),
        resetFilters: vi.fn(),
        save: vi.fn().mockResolvedValue(undefined),
        modify: vi.fn().mockResolvedValue(undefined),
        remove: vi.fn().mockResolvedValue(undefined)
    };
    const definition: ResourceDisplayDefinition = {
        tableFields: ['name'],
        queryFields: ['name'],
        nameFields: ['name'],
        labelKey: 'Test',
        extraSubmitFields: ['additional'],
        hiddenColumns: new Set(['clientSecret']),
        importRules: importFields ? {fields: importFields, sensitiveFields: ['clientSecret']} : undefined,
        readonlyFields: new Set()
    };
    const capture = vi.fn<(management: ReturnType<typeof useSystemResourceManagement>) => void>();

    function Harness() {
        capture(useSystemResourceManagement({resource: 'test', bindings, definition, skipAutoLoad: true}));
        return null;
    }

    renderToStaticMarkup(<Harness/>);
    const result = capture.mock.calls[0]?.[0];
    if (!result) throw new Error('Management hook did not render');
    return {management: result, bindings};
}

test('immediate form overrides feed both schema and extra fields into one submit', async () => {
    const {management, bindings} = mountManagement();
    await management.submit({name: 'Updated', additional: 'selected'});
    expect(bindings.save).toHaveBeenCalledWith({name: 'Updated', additional: 'selected'});
    expect(bindings.loadRows).toHaveBeenCalledOnce();
});

test('submit without overrides retains the existing form behavior', async () => {
    const {management, bindings} = mountManagement();
    await management.submit();
    expect(bindings.save).toHaveBeenCalledWith({});
});

test('both device views receive the same dictionary object and resource failure', () => {
    const {management, bindings} = mountManagement();
    expect(management.dictionaries).toBe(bindings.dictionaries);
    expect(management.error).toBe('Load failed');
});

test('explicit import fields include required secrets without changing editor columns', () => {
    const {management} = mountManagement(['name', 'clientSecret']);
    expect(management.formColumns.map((column) => column.name)).toEqual(['name', 'client_secret']);
    expect(management.importColumns.map((column) => column.name)).toEqual(['name', 'client_secret']);
    expect(management.importSensitiveFields).toEqual(['clientSecret']);
});
