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

import type {SystemTable} from '../model';
import {toCamel, toText} from './fields';
import {downloadTextFile} from './fileDownload';

const auditFields = new Set(['createBy', 'createTime', 'updateBy', 'updateTime']);

export function exportSystemRowsCsv(filename: string, rows: Record<string, unknown>[], columns: SystemTable['columns']): void | Promise<void> {
    const visibleColumns = columns.filter((column) => !auditFields.has(toCamel(column.json_name || column.name)));
    const header = visibleColumns.map((column) => escapeCsv(column.label || column.json_name || column.name));
    const body = rows.map((row) =>
        visibleColumns
            .map((column) => {
                const field = toCamel(column.json_name || column.name);
                const value = row[field] ?? row[column.json_name] ?? row[column.name] ?? '';
                return escapeCsv(Array.isArray(value) ? value.join(',') : typeof value === 'object' ? JSON.stringify(value) : toText(value));
            })
            .join(',')
    );
    return downloadTextFile(`${filename || 'system-resource'}.csv`, [header.join(','), ...body].join('\n'));
}

export function exportSystemTemplateCsv(filename: string, columns: SystemTable['columns']): void | Promise<void> {
    const editableColumns = columns.filter((column) => {
        const field = toCamel(column.json_name || column.name);
        return !column.primary && !auditFields.has(field);
    });
    return downloadTextFile(
        `${filename || 'system-template'}-template.csv`,
        editableColumns.map((column) => escapeCsv(column.label || column.json_name || column.name)).join(',')
    );
}

export function toRowsCsv(rows: Record<string, unknown>[], columns: [string, string][]): string {
    const escape = (value: unknown) =>
        escapeCsv(value !== null && typeof value === 'object' ? (Array.isArray(value) ? value.join(',') : JSON.stringify(value)) : toText(value), true);
    return `\uFEFF${[columns.map(([, label]) => escape(label)).join(','), ...rows.map((row) => columns.map(([field]) => escape(row[field])).join(','))].join('\r\n')}`;
}

export function downloadRowsCsv(filename: string, rows: Record<string, unknown>[], columns: [string, string][]): void | Promise<void> {
    return downloadTextFile(filename, toRowsCsv(rows, columns).slice(1));
}

function escapeCsv(value: string, preserveLines = false): string {
    const normalized = preserveLines ? value : value.replace(/\r?\n/g, ' ');
    return /[",\r\n]/.test(normalized) ? `"${normalized.replace(/"/g, '""')}"` : normalized;
}
