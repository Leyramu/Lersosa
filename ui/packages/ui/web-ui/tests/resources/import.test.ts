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

import ExcelJS from 'exceljs';
import {expect, test, vi} from 'vite-plus/test';
import type {SystemColumn} from '../../src/resources/model';
import {
    createSystemImportTemplate,
    exportSystemTemplate,
    readSystemImport,
    saveSystemImport
} from '../../src/resources/lib/import';

const t = (key: string) => key;
const column = (name: string, kind: SystemColumn['kind'] = 'string', type = 'string'): SystemColumn => ({
    name,
    json_name: name,
    label: name,
    kind,
    type,
    primary: false,
    required: name === 'name'
});
const columns = [column('name'), column('deptId', 'number', 'int64'), column('isEnable', 'bool')];

test('composite identities allow shared parts and reject only repeated tuples', async () => {
    const schema = [column('sourceCatalog'), column('sourceObjectId')];
    const value = await workbook(schema);
    value.worksheets[0].getRow(2).values = ['catalog-a', 'object-1'];
    value.worksheets[0].getRow(3).values = ['catalog-a', 'object-2'];
    value.worksheets[0].getRow(4).values = ['catalog-b', 'object-1'];
    value.worksheets[0].getRow(5).values = ['catalog-a', 'object-1'];
    const rows = await readSystemImport(new Uint8Array(await value.xlsx.writeBuffer()).buffer, schema, {}, t, {
        uniqueKeys: [['sourceCatalog', 'sourceObjectId']]
    });
    expect(rows.map((row) => row.errors.length)).toEqual([1, 0, 0, 1]);
});

async function workbook(schema = columns) {
    const value = new ExcelJS.Workbook();
    await value.xlsx.load(await createSystemImportTemplate(schema, {}, t));
    return value;
}

async function read(value: ExcelJS.Workbook, schema = columns) {
    return readSystemImport(new Uint8Array(await value.xlsx.writeBuffer()).buffer, schema, {}, t, {uniqueFields: ['name']});
}

test('declared dictionary collections decode multiple labels without changing scalar columns', async () => {
    const schema = [{...column('grantTypes'), dict_type: 'grants'}];
    const value = await workbook(schema);
    value.worksheets[0].getRow(2).values = ['密码认证,短信认证'];
    const dictionaries = {
        grants: [
            {label: '密码认证', value: 'password', isEnable: true, sort: 1},
            {label: '短信认证', value: 'sms', isEnable: true, sort: 2}
        ]
    };
    const data = new Uint8Array(await value.xlsx.writeBuffer()).buffer;
    const rows = await readSystemImport(data, schema, dictionaries, t, {arrayFields: ['grantTypes']});
    expect(rows[0]).toMatchObject({errors: [], payload: {grantTypes: 'password,sms'}});
    const scalar = await readSystemImport(data, schema, dictionaries, t);
    expect(scalar[0].errors).toContain('components.importDialog.invalidValue');
});

test('the same template and reader work for different resource schemas without a second field definition', async () => {
    for (const schema of [columns, [column('name'), column('sort', 'number', 'int32')]]) {
        const value = await workbook(schema);
        const sheet = value.worksheets[0];
        expect(sheet.getRow(1).cellCount).toBe(schema.length);
        sheet.getRow(3).values = schema === columns ? ['Alpha', '315428890103255050', 'false'] : ['Beta', '2'];
        const rows = await read(value, schema);
        expect(rows).toHaveLength(1);
        expect(rows[0]).toMatchObject({row: 3, errors: [], status: 'pending'});
        expect(rows[0].payload).toEqual(
            schema === columns
                ? {
            name: 'Alpha',
            deptId: '315428890103255050',
            isEnable: false
                }
                : {name: 'Beta', sort: 2}
        );
    }
});

test('empty templates, incorrect headers and excessive row counts are rejected', async () => {
    const empty = await workbook();
    await expect(read(empty)).rejects.toThrow('components.importDialog.empty');
    empty.worksheets[0].getCell('A1').value = 'password';
    await expect(read(empty)).rejects.toThrow('components.importDialog.templateMismatch');
    const large = await workbook();
    for (let row = 2; row <= 502; row++) large.worksheets[0].getRow(row).values = [`name${row}`];
    await expect(read(large)).rejects.toThrow('components.importDialog.tooManyRows');
});

test('reports original row numbers, all duplicate names, numeric IDs, formulas and required fields', async () => {
    const value = await workbook();
    value.worksheets[0].getRow(2).values = ['duplicate', Number('315428890103255050')];
    value.worksheets[0].getRow(5).values = ['duplicate', '', 'invalid'];
    value.worksheets[0].getRow(6).values = [{formula: '"test"', result: 'test'}];
    const rows = await read(value);
    expect(rows.map((row) => row.row)).toEqual([2, 5, 6]);
    expect(rows[0].errors).toEqual(expect.arrayContaining(['components.importDialog.invalidValue', 'components.importDialog.duplicate']));
    expect(rows[1].errors).toEqual(expect.arrayContaining(['components.importDialog.invalidValue', 'components.importDialog.duplicate']));
    expect(rows[2].errors.length).toBeGreaterThan(0);
});

test('dictionary labels are mapped back to values and disabled choices are rejected', async () => {
    const schema = [{...column('name'), dict_type: 'kinds'}];
    const dictionaries = {
        kinds: [
            {value: 'a', label: 'Alpha', sort: 1, isEnable: true},
            {value: 'b', label: 'Beta', sort: 2, isEnable: false}
        ]
    };
    const value = await workbook(schema);
    value.worksheets[0].getRow(2).values = ['Alpha'];
    value.worksheets[0].getRow(3).values = ['Beta'];
    const rows = await readSystemImport(new Uint8Array(await value.xlsx.writeBuffer()).buffer, schema, dictionaries, t);
    expect(rows[0].payload.name).toBe('a');
    expect(rows[1].errors).toContain('components.importDialog.invalidValue');
});

test('submits one batch, matches results by template row and never resubmits completed rows', async () => {
    const value = await workbook();
    value.worksheets[0].getRow(2).values = ['First'];
    value.worksheets[0].getRow(5).values = ['Second'];
    const rows = await read(value);
    const save = vi.fn().mockResolvedValue([
        {row: 5, status: 'failed', code: 'CONFLICT'},
        {row: 2, status: 'success', code: ''}
    ]);
    const result = await saveSystemImport(rows, save, vi.fn(), t);
    expect(save).toHaveBeenCalledTimes(1);
    expect(save).toHaveBeenCalledWith([
        {row: 2, payload: {name: 'First', isEnable: true}},
        {row: 5, payload: {name: 'Second', isEnable: true}}
    ]);
    expect(result.map((row) => row.status)).toEqual(['success', 'failed']);
    expect(result[1].message).toBe('components.importDialog.conflict');
    await saveSystemImport(result, save, vi.fn(), t);
    expect(save).toHaveBeenCalledTimes(1);
});

test('invalid rows or changed scope prevent batch submission and network failures never retry', async () => {
    const value = await workbook();
    value.worksheets[0].getRow(2).values = ['First'];
    value.worksheets[0].getRow(3).values = ['Second'];
    const rows = await read(value);
    const save = vi.fn().mockRejectedValue({timeout: true});
    await expect(
        saveSystemImport(
            rows.map((row) => ({...row, errors: ['invalid']})),
            save,
            vi.fn(),
            t
        )
    ).rejects.toThrow('components.importDialog.fixErrors');
    const reportError = vi.fn();
    const changed = await saveSystemImport(rows, save, vi.fn(), t, () => false, reportError);
    expect(changed.map((row) => row.status)).toEqual(['skipped', 'skipped']);
    expect(changed.every((row) => row.message === undefined)).toBe(true);
    expect(reportError).toHaveBeenCalledExactlyOnceWith('components.importDialog.interrupted');
    expect(save).not.toHaveBeenCalled();
    reportError.mockClear();
    const denied = await saveSystemImport(rows, save, vi.fn(), t, () => true, reportError);
    expect(denied.map((row) => row.status)).toEqual(['failed', 'failed']);
    expect(denied.every((row) => row.message === undefined)).toBe(true);
    expect(reportError).toHaveBeenCalledExactlyOnceWith('components.importDialog.interrupted');
    expect(save).toHaveBeenCalledTimes(1);
});

test('missing or repeated response rows are treated as uncertain results', async () => {
    const value = await workbook();
    value.worksheets[0].getRow(2).values = ['First'];
    value.worksheets[0].getRow(3).values = ['Second'];
    const rows = await read(value);
    for (const reply of [
        [{row: 2, status: 'success' as const}],
        [
            {row: 2, status: 'success' as const},
            {row: 2, status: 'success' as const}
        ]
    ]) {
        const result = await saveSystemImport(rows, async () => reply, vi.fn(), t);
        expect(result.map((row) => row.status)).toEqual(['failed', 'failed']);
    }
});

test('the existing template download path produces real Excel bytes and releases the object URL', async () => {
    let downloaded: Blob | undefined;
    const link = {href: '', download: '', click: vi.fn(), remove: vi.fn()};
    const createURL = vi.spyOn(URL, 'createObjectURL').mockImplementation((blob) => {
        downloaded = blob as Blob;
        return 'blob:template';
    });
    const revokeURL = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {
    });
    vi.stubGlobal('document', {createElement: () => link, body: {appendChild: vi.fn()}});
    try {
        await exportSystemTemplate('Resource', columns, {}, t);
        expect(link.download).toBe('Resource-template.xlsx');
        expect(downloaded?.type).toBe('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet');
        const value = new ExcelJS.Workbook();
        if (!downloaded) throw new Error('Template was not downloaded');
        await value.xlsx.load(await downloaded.arrayBuffer());
        expect(value.worksheets[0].getCell('B2').numFmt).toBe('@');
        expect(link.click).toHaveBeenCalledOnce();
        expect(link.remove).toHaveBeenCalledOnce();
        expect(revokeURL).toHaveBeenCalledWith('blob:template');
    } finally {
        createURL.mockRestore();
        revokeURL.mockRestore();
        vi.unstubAllGlobals();
    }
});
