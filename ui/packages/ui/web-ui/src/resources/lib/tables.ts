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

import type {SystemColumn, SystemDictOption, SystemTable} from '../model';
import {rowValue, toCamel, toSnake, toStringValue, toText} from './fields';
import {resolveStatusTransition} from './status';
import {translateWebRuntime} from '@lersosa/platform-web-runtime';

// ==================== 字段处理函数 ====================

export function apiField(column: SystemColumn): string {
  return toCamel(column.json_name || column.name);
}

export function isSortColumn(column: SystemColumn): boolean {
  return ['sort', 'orderNum', 'dictSort', 'postSort', 'roleSort'].includes(apiField(column));
}

export function recordId(table: SystemTable, row: Record<string, unknown>): string {
  const primary = table.columns.find((column) => column.primary) ?? table.columns[0];
  if (primary) {
    const value = rowValue(row, apiField(primary));
    if (value !== undefined && value !== '') {
      return toText(value);
    }
  }
  for (const field of table.primary_key) {
    const value = row[toCamel(field)] ?? row[field];
    if (value !== undefined && value !== '') {
      return toText(value);
    }
  }
  return toText(row.id);
}

// ==================== 状态判断函数 ====================

export function isStatusEnabled(value: string, statusOptions: SystemDictOption[]): boolean {
  return resolveStatusTransition(value, statusOptions).checked;
}

export function getNextStatus(value: string, statusOptions: SystemDictOption[]): string {
  return resolveStatusTransition(value, statusOptions).nextValue;
}

// ==================== 列处理函数 ====================

export function sortByFields(columns: SystemColumn[], fields: string[]): SystemColumn[] {
  return [...columns].sort((left, right) => {
    const leftIndex = fields.indexOf(apiField(left));
    const rightIndex = fields.indexOf(apiField(right));
    return (leftIndex < 0 ? 99 : leftIndex) - (rightIndex < 0 ? 99 : rightIndex);
  });
}

export function normalizeColumnValue(column: SystemColumn, value: unknown): unknown {
  if (isSortColumn(column) && (!Number.isInteger(Number(value)) || Number(value) < 1 || Number(value) > 2147483647)) {
    throw new Error(translateWebRuntime('system.validation.positiveSort', { field: column.label }));
  }
  if (column.kind === 'bool') {
    if (typeof value === 'boolean') {
      return value;
    }
    const normalized = String(value).trim().toLowerCase();
    if (normalized === 'true' || normalized === '1') {
      return true;
    }
    if (normalized === 'false' || normalized === '0') {
      return false;
    }
    return value;
  }
  if (column.kind !== 'number') {
    return value;
  }
  if (column.type.toLowerCase() === 'int64' || apiField(column).endsWith('Id')) {
    return value === undefined || value === null ? value : toText(value);
  }
  if (typeof value === 'number') {
    return value;
  }
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : value;
}

export function normalizeEditableFormValue(_resource: string, _field: string, value: string): string {
  return value;
}

export function createSyntheticColumn(spec: { field: string; label: string; kind?: SystemColumn['kind'] }): SystemColumn {
  const name = toSnake(spec.field);
  return {
    name,
    json_name: name,
    label: spec.label,
    type: spec.kind === 'number' ? 'int64' : spec.kind === 'bool' ? 'bool' : spec.kind === 'time' ? 'datetime' : 'varchar',
    kind: spec.kind ?? 'string',
    required: false,
    primary: false
  };
}

// ==================== 列计算函数 ====================

export function computeTableColumns(
  currentTable: SystemTable | undefined,
  tableFields: string[],
  hiddenColumns: Set<string>,
  defaultLimit: number = 8
): SystemColumn[] {
  if (!currentTable) {
    return [];
  }
  const columns = currentTable.columns.filter((column) => !hiddenColumns.has(apiField(column)));
  return sortByFields(columns, tableFields).slice(0, Math.max(5, tableFields.length || defaultLimit));
}

export function computeQueryColumns(currentTable: SystemTable | undefined, queryFields: string[]): SystemColumn[] {
  if (!currentTable) {
    return [];
  }
  const columns = currentTable.columns.filter((column) => column.kind === 'string' && !column.primary);
  if (queryFields.length > 0) {
    const allowed = new Set(queryFields);
    return sortByFields(
      columns.filter((column) => allowed.has(apiField(column))),
      queryFields
    );
  }
  return sortByFields(columns, queryFields).slice(0, Math.max(2, queryFields.length || 4));
}

export function computeFormColumns(currentTable: SystemTable | undefined, readonlyFields: Set<string>, maxColumns: number = 16): SystemColumn[] {
  if (!currentTable) {
    return [];
  }
  return currentTable.columns
    .filter((column) => {
      const field = apiField(column);
      return !column.primary && column.kind !== 'bytes' && !readonlyFields.has(field);
    })
    .slice(0, maxColumns);
}

export function selectResourceTableColumns(
  table: SystemTable,
  resourceTableColumnSpecs: Record<string, { field: string; label: string; defaultHidden?: boolean; kind?: SystemColumn['kind'] }[]>
): SystemColumn[] {
  const specs = resourceTableColumnSpecs[table.resource];
  if (!specs) {
    return [];
  }
  const columnsByField = new Map<string, SystemColumn>();
  for (const column of table.columns) {
    const field = apiField(column);
    if (!columnsByField.has(field)) {
      columnsByField.set(field, column);
    }
  }
  return specs.map((spec) => {
    const base = columnsByField.get(spec.field) ?? createSyntheticColumn(spec);
    return {
      ...base,
      label: spec.label,
      defaultHidden: Boolean(spec.defaultHidden),
      kind: spec.kind ?? base.kind
    };
  });
}

// ==================== 显示名称函数 ====================

export function getRowDisplayName(
  row: Record<string, unknown>,
  resource: string,
  commonNameFields: readonly string[],
  resourceSpecificFields: Record<string, string[]>,
  fallback: string = ''
): string {
  for (const field of commonNameFields) {
    const value = row[field];
    if (value !== undefined && value !== null && value !== '') {
      return toText(value);
    }
  }
  const fields = resourceSpecificFields[resource] || [];
  for (const field of fields) {
    const value = row[field];
    if (value !== undefined && value !== null && value !== '') {
      return toText(value);
    }
  }
  return fallback;
}

export function getResourceLabel(resource: string, resourceLabels: Record<string, string>): string {
  return resourceLabels[resource] || resource;
}

// ==================== ID 处理函数 ====================

export function normalizeIdList(value: unknown): (string | number)[] {
  if (Array.isArray(value)) {
    return value.flatMap(normalizeIdList);
  }
  if (typeof value === 'number') {
    return Number.isFinite(value) ? [String(Math.trunc(value))] : [];
  }
  if (typeof value === 'string') {
    return value
      .split(',')
      .map((item) => item.trim())
      .filter(Boolean);
  }

  return [];
}

export function normalizeDataScope(value: unknown, legacyMap: Record<string, string>): string {
  const text = toStringValue(value, 'ALL').toUpperCase();
  return legacyMap[text] || 'ALL';
}
