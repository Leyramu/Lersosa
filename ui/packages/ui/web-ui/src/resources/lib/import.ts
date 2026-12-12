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

import type {SystemColumn, SystemDictionaryMap} from '../model';
import type {ResourceImportResult, ResourceImportRow, ResourceImportRules} from '../model/resourceBindings';
import type {WebTranslate} from '@lersosa/platform-web-runtime';
import {apiField} from './tables';
import {toText} from './fields';
import {buildDictionaryDefaults, getDictTypeForColumn} from './dictionaries';
import {buildSubmitPayload} from './payloads';
import {exportSystemTemplateCsv} from './csv';

export const MAX_IMPORT_ROWS = 500;
export const MAX_IMPORT_FILE_SIZE = 5 * 1024 * 1024;

export async function createSystemImportTemplate(columns: SystemColumn[], dictionaries: SystemDictionaryMap, t: WebTranslate): Promise<ArrayBuffer> {
    const {default: ExcelJS} = await import('exceljs');
    const workbook = new ExcelJS.Workbook();
    const sheet = workbook.addWorksheet('Data', {views: [{state: 'frozen', ySplit: 1}]});
    sheet.columns = columns.map((column) => ({header: `${column.label} (${apiField(column)})`, width: 30}));
    sheet.getRow(1).height = 36;
    sheet.getRow(1).font = {bold: true, color: {argb: 'FFFFFFFF'}};
    sheet.getRow(1).fill = {type: 'pattern', pattern: 'solid', fgColor: {argb: 'FF244A73'}};
    sheet.getRow(1).alignment = {vertical: 'middle', wrapText: true};
    columns.forEach((column, index) => {
        const options = (dictionaries[getDictTypeForColumn(column)] ?? []).filter((option) => option.isEnable);
        const labels = column.kind === 'bool' ? [t('common.enabled'), t('common.disabled')] : options.map((option) => option.label);
        const list = `"${labels.join(',').replace(/"/g, '""')}"`;
        for (let row = 2; row <= MAX_IMPORT_ROWS + 1; row++) {
            const cell = sheet.getCell(row, index + 1);
            cell.numFmt = '@';
            if (labels.length && list.length <= 255 && !labels.some((label) => /[,\r\n]/.test(label))) {
                cell.dataValidation = {type: 'list', allowBlank: !column.required, formulae: [list]};
            }
        }
    });
    return new Uint8Array(await workbook.xlsx.writeBuffer()).buffer;
}

export async function exportSystemTemplate(
    filename: string,
    columns: SystemColumn[],
    dictionaries: SystemDictionaryMap,
    t: WebTranslate
): Promise<void> {
    // The native host already replaces CSV fileDownload with its Share adapter.
    if (typeof document === 'undefined') return exportSystemTemplateCsv(filename, columns);
    const data = await createSystemImportTemplate(columns, dictionaries, t);
    const url = URL.createObjectURL(new Blob([data], {type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'}));
    const link = document.createElement('a');
    try {
        link.href = url;
        link.download = `${filename}-template.xlsx`;
        document.body.appendChild(link);
        link.click();
    } finally {
        link.remove();
        URL.revokeObjectURL(url);
    }
}

export async function readSystemImport(
    data: ArrayBuffer,
    columns: SystemColumn[],
    dictionaries: SystemDictionaryMap,
    t: WebTranslate,
    rules: ResourceImportRules = {}
): Promise<ResourceImportRow[]> {
    const {default: ExcelJS} = await import('exceljs');
    const workbook = new ExcelJS.Workbook();
    try {
        await workbook.xlsx.load(data);
    } catch {
        throw new Error(t('components.importDialog.readFailed'));
    }
    const sheet = workbook.worksheets[0];
    if (!sheet) throw new Error(t('components.importDialog.templateMismatch'));
    const positions = new Map<string, number>();
    sheet.getRow(1).eachCell((cell, index) => {
        const header = typeof cell.value === 'string' ? cell.value.trim() : '';
        const column = columns.find(
            (item) =>
                header === item.label ||
                header === apiField(item) ||
                header === `${item.label} (${apiField(item)})` ||
                header.match(/\((\w+)\)$/)?.[1] === apiField(item)
        );
        if (!column || positions.has(apiField(column))) throw new Error(t('components.importDialog.templateMismatch'));
        positions.set(apiField(column), index);
    });
    if (positions.size !== columns.length) throw new Error(t('components.importDialog.templateMismatch'));
    const rows: ResourceImportRow[] = [];
    sheet.eachRow((row, rowNumber) => {
        if (rowNumber === 1) return;
        const errors: string[] = [];
        const form = {...buildDictionaryDefaults(columns, dictionaries), ...rules.defaults};
        let populated = false;
        for (const column of columns) {
            const field = apiField(column);
            const cell = row.getCell(positions.get(field) ?? 0).value;
            if (cell === null || cell === undefined || cell === '') continue;
            populated = true;
            const invalid = () => errors.push(t('components.importDialog.invalidValue', {field: column.label}));
            if (typeof cell === 'object' || (typeof cell === 'number' && !Number.isSafeInteger(cell) && column.type === 'int64')) {
                invalid();
                continue;
            }
            let value = toText(cell).trim();
            if (column.kind === 'bool') {
                if (value === t('common.enabled')) value = 'true';
                if (value === t('common.disabled')) value = 'false';
                if (!['true', 'false', '0', '1'].includes(value.toLowerCase())) invalid();
            } else {
                const options = dictionaries[getDictTypeForColumn(column)];
                if (options?.length) {
                    const values = rules.arrayFields?.includes(field) ? value.split(',').map((item) => item.trim()) : [value];
                    value = values.map((item) => {
                        const option = options.find((option) => option.isEnable && (option.value === item || option.label === item));
                        if (option) return option.value;
                        invalid();
                        return item;
                    }).join(',');
                }
            }
            if (column.kind === 'number') {
                if (column.type.toLowerCase() === 'int64') {
                    if (typeof cell === 'number' || !/^-?\d+$/.test(value) || BigInt(value) < -9223372036854775808n || BigInt(value) > 9223372036854775807n)
                        invalid();
                } else if (!Number.isFinite(Number(value))) invalid();
            }
            form[field] = value;
        }
        if (!populated) return;
        if (rows.length >= MAX_IMPORT_ROWS) throw new Error(t('components.importDialog.tooManyRows', {max: MAX_IMPORT_ROWS}));
        let payload: Record<string, unknown> = {};
        try {
            payload = buildSubmitPayload(form, columns);
            errors.push(...(rules.validate?.(payload) ?? []));
        } catch (error) {
            errors.push(error instanceof Error ? error.message : t('components.importDialog.invalidRow'));
        }
        rows.push({row: rowNumber, payload, errors, status: 'pending'});
    });
    if (!rows.length) throw new Error(t('components.importDialog.empty'));
    for (const fields of [...(rules.uniqueFields ?? []).map((field) => [field]), ...(rules.uniqueKeys ?? [])]) {
        const groups = new Map<string, ResourceImportRow[]>();
        for (const row of rows) {
            const values = fields.map((field) => toText(row.payload[field]));
            if (values.every(Boolean)) {
                const key = JSON.stringify(values);
                groups.set(key, [...(groups.get(key) ?? []), row]);
            }
        }
        for (const group of groups.values())
            if (group.length > 1) for (const row of group) row.errors.push(t('components.importDialog.duplicate', {field: fields.join(' + ')}));
    }
    return rows;
}

export async function saveSystemImport(
    rows: ResourceImportRow[],
    save: (rows: Pick<ResourceImportRow, 'row' | 'payload'>[]) => Promise<ResourceImportResult[]>,
    update: (rows: ResourceImportRow[]) => void,
    t: WebTranslate,
    sameScope: () => boolean = () => true,
    reportError?: (message: string) => void
): Promise<ResourceImportRow[]> {
    if (rows.some((row) => row.errors.length)) throw new Error(t('components.importDialog.fixErrors'));
    const result = rows.map((row) => ({...row}));
    const pending = result.filter((row) => row.status === 'pending');
    if (!pending.length) return result;
    if (!sameScope()) {
        for (const row of pending) {
            row.status = 'skipped';
            delete row.message;
        }
        reportError?.(t('components.importDialog.interrupted'));
    } else {
        try {
            const reply = await save(pending.map(({row, payload}) => ({row, payload})));
            const byRow = new Map(reply.map((row) => [row.row, row]));
            if (
                reply.length !== pending.length ||
                byRow.size !== pending.length ||
                pending.some((row) => !['success', 'failed', 'skipped'].includes(byRow.get(row.row)?.status ?? ''))
            ) {
                throw new Error('Invalid import response');
            }
            for (const row of pending) {
                const saved = byRow.get(row.row);
                if (!saved) throw new Error('Missing import result');
                row.status = saved.status;
                row.message = t(
                    saved.status === 'success'
                        ? 'components.importDialog.success'
                        : saved.code === 'CONFLICT'
                            ? 'components.importDialog.conflict'
                            : saved.status === 'skipped' || ['INTERRUPTED', 'FORBIDDEN'].includes(saved.code ?? '')
                                ? 'components.importDialog.interrupted'
                                : 'components.importDialog.failed'
                );
            }
        } catch {
            // 传输失败不能证明服务端未写入；不自动重试，也不把任何行标为成功。
            for (const row of pending) {
                row.status = 'failed';
                delete row.message;
            }
            reportError?.(t('components.importDialog.interrupted'));
        }
    }
    update(result);
    return result;
}
