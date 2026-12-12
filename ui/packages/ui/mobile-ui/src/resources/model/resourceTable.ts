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

import type {ResourceOption} from './table';

export interface ResourceColumn {
    name: string;
    json_name?: string;
    label: string;
    kind?: string;
    dict_type?: string;
}

export type ResourceRecord = Record<string, unknown>;
type Dictionaries = Readonly<Record<string, readonly (ResourceOption & { isEnable?: boolean })[]>>;
type Options = Readonly<Record<string, readonly ResourceOption[]>>;
type Table = { primary_key: readonly string[]; columns: readonly ResourceColumn[] };

const camel = (name: string) => name.replace(/_([a-z])/g, (_, letter: string) => letter.toUpperCase());
export const resourceField = (column: ResourceColumn) => camel(column.json_name || column.name);

function read(row: ResourceRecord, column: ResourceColumn) {
    return row[resourceField(column)] ?? row[column.json_name || column.name] ?? row[column.name];
}

function text(value: unknown): string {
    if (Array.isArray(value)) return value.map(text).join(',');
    return typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint' ? String(value) : '';
}

export function resourceRowKey(row: ResourceRecord, table?: Table) {
    const keys = table?.primary_key.map((name) => {
        const column = table.columns.find((entry) => entry.name === name || entry.json_name === name);
        return text(column ? read(row, column) : (row[camel(name)] ?? row[name]));
    });
    return keys?.some(Boolean) ? keys.join(',') : text(row.id ?? row.key);
}

export function resourceFields(columns: readonly ResourceColumn[], dictionaries?: Dictionaries, options: Options = {}) {
    return columns.map((column) => {
        const name = resourceField(column);
        return {
            name,
            label: column.label,
            kind: column.kind,
            options:
                options[name] ??
                (column.dict_type
                    ? (dictionaries?.[column.dict_type] ?? []).map((option) => ({
                        ...option,
                        disabled: option.disabled || option.isEnable === false
                    }))
                    : undefined)
        };
    });
}

export function resourceCells(
    row: ResourceRecord,
    columns: readonly ResourceColumn[],
    dictionaries: Dictionaries | undefined,
    options: Options | undefined,
    t: (key: string) => string
) {
    return resourceFields(columns, dictionaries, options).map((field, index) => {
        const value = read(row, columns[index]);
        return {
            name: field.name,
            label: field.label,
            status: field.name === 'status' || field.name === 'isEnable',
            value:
                field.options?.find((option) => String(option.value) === text(value))?.label ??
                (typeof value === 'boolean' ? t(value ? 'common.yes' : 'common.no') : text(value))
        };
    });
}

export interface ResourceCollection {
    rows: readonly ResourceRecord[];
    page: number;
    pageCount: number;
    filters: Readonly<Record<string, string>>;
    loading: boolean;
    saving?: boolean;
    error?: string | null;
    tableColumns: readonly ResourceColumn[];
    currentTable?: Table;
    dictionaries?: Dictionaries;
}

export function resourceCollection({
                                       rows,
                                       page,
                                       pageCount,
                                       filters,
                                       loading,
                                       saving,
                                       error,
                                       tableColumns,
                                       currentTable,
                                       dictionaries
                                   }: ResourceCollection) {
    return {rows, page, pageCount, filters, loading, saving, error, tableColumns, currentTable, dictionaries};
}
