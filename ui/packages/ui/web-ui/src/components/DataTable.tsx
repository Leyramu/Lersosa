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

import type {ReactNode} from 'react';
import {memo, useCallback, useLayoutEffect, useMemo, useRef, useState} from 'react';
import {createPortal} from 'react-dom';
import {Button, Checkbox, Popover, Space, Switch, Table, Tooltip} from 'antd';
import type {ColumnsType} from 'antd/es/table';
import {
  AppstoreOutlined,
  CaretDownOutlined,
  CaretRightOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined
} from '@ant-design/icons';
import {
  apiField,
  findDictionaryOption,
  getDictTypeForColumn,
  resolveColumnDictLabel,
  resolveStatusTransition,
  rowValue,
  toText
} from '../resources/lib';
import {useCrudDictionaries} from '../resources/hooks/useCrudDictionaries';
import {formatDateTime} from '../resources/lib/dateTime';
import {getWebRuntimeCurrentUserId, useLocale} from '@lersosa/platform-web-runtime';
import {CellText} from './CellText';
import {renderSystemIcon} from '@lersosa/web-ui/icons';
import type {SystemColumn} from '../resources/model';
import {columnPreferenceKey, sanitizeVisibleColumns} from '../resources/model';
import {stableDataTableRowKey} from '../resources/model/dataTableRowKey';
import './DataTable.scss';

type Props = {
  resource: string;
  primaryFields?: string[];
  columns: SystemColumn[];
  rows: Record<string, unknown>[];
  cellRenderers?: Record<string, (value: unknown, row: Record<string, unknown>) => ReactNode>;
  onEdit?: (row: Record<string, unknown>) => void;
  onRemove?: (row: Record<string, unknown>) => void;
  isEditDisabled?: (row: Record<string, unknown>) => boolean;
  isRemoveDisabled?: (row: Record<string, unknown>) => boolean;
  isStatusDisabled?: (row: Record<string, unknown>) => boolean;
  isOperationHidden?: (row: Record<string, unknown>) => boolean;
  onStatusChange?: (row: Record<string, unknown>) => void;
  onCreateChild?: (row: Record<string, unknown>) => void;
  rowActions?: DataTableRowAction[];
  onRowClick?: (row: Record<string, unknown>) => void;
  activeRowKey?: string | number;
  onToggleTreeRow?: (row: Record<string, unknown>) => void;
  treeField?: string;
  loading?: boolean;
  rowSelection?: {
    selectedRowKeys?: (string | number)[];
    onChange?: (keys: (string | number)[]) => void;
    getCheckboxProps?: (row: Record<string, unknown>) => { disabled?: boolean };
    preserveSelectedRowKeys?: boolean;
  };
};

export type DataTableRowAction = {
  key: string;
  title: string;
  icon: ReactNode;
  danger?: boolean;
  disabled?: (row: Record<string, unknown>) => boolean;
  onClick: (row: Record<string, unknown>) => void;
};

const DataTable = memo(
  ({
    resource,
    primaryFields = [],
    columns,
    rows,
    cellRenderers,
    onEdit,
    onRemove,
    isEditDisabled,
    isRemoveDisabled,
    isStatusDisabled,
    isOperationHidden,
    onStatusChange,
    onCreateChild,
    rowActions = [],
    onRowClick,
    activeRowKey,
    onToggleTreeRow,
    treeField,
    loading,
    rowSelection
  }: Props) => {
    const { t } = useLocale();
    const dictionaries = useCrudDictionaries();
    const tableRef = useRef<HTMLDivElement>(null);
    const [toolbarTarget, setToolbarTarget] = useState<Element | null>(null);
    const validColumns = useMemo(() => columns.filter((column) => column && column.name), [columns]);
    const primaryRowKeyFields = useMemo(() => {
      const metadataFields = validColumns.filter((column) => column.primary).map(apiField);
      return metadataFields.length > 0 ? metadataFields : primaryFields;
    }, [primaryFields, validColumns]);
    const resolveRowKey = useCallback((row: Record<string, unknown>) => stableDataTableRowKey(row, primaryRowKeyFields), [primaryRowKeyFields]);
    const allColumnKeys = useMemo(() => validColumns.map((column) => column.name), [validColumns]);
    const defaultColumnKeys = useMemo(() => {
      if (validColumns.some((column) => column.defaultHidden !== undefined)) {
        return validColumns.filter((column) => !column.defaultHidden).map((column) => column.name);
      }
      const businessColumns = validColumns.filter(isDefaultVisibleColumn);
      const fallbackColumns = businessColumns.length > 0 ? businessColumns : validColumns.filter((column) => !column.primary);
      const sourceColumns = fallbackColumns.length > 0 ? fallbackColumns : validColumns;
      return sourceColumns.slice(0, Math.min(7, sourceColumns.length)).map((column) => column.name);
    }, [validColumns]);
    const requiredColumnKeys = useMemo(() => {
      const nameColumns = validColumns.filter((column) => {
        const field = apiField(column).toLowerCase();
        return !column.primary && (field.endsWith('name') || field.endsWith('title') || field.endsWith('label') || field.endsWith('code'));
      });
      const source = nameColumns.length > 0 ? nameColumns : validColumns.filter((column) => !column.primary);
      return source.slice(0, 2).map((column) => column.name);
    }, [validColumns]);
    const userId = getWebRuntimeCurrentUserId();
    const preferenceStorageKey = useMemo(() => columnPreferenceKey(userId, resource), [userId, resource]);
    const [columnPreference, setColumnPreference] = useState(() => ({
      key: preferenceStorageKey,
      columns: readStoredColumnKeys(preferenceStorageKey)
    }));

    useLayoutEffect(() => {
      const card = tableRef.current?.closest('.admin-card');
      const target = card?.querySelector('.system-toolbar > .ant-space:last-child');
      setToolbarTarget(target ?? null);
    }, []);

    const visibleColumnKeys = useMemo(() => {
      const stored = columnPreference.key === preferenceStorageKey ? columnPreference.columns : readStoredColumnKeys(preferenceStorageKey);
      return sanitizeVisibleColumns(stored, allColumnKeys, defaultColumnKeys.length > 0 ? defaultColumnKeys : allColumnKeys, requiredColumnKeys);
    }, [allColumnKeys, defaultColumnKeys, preferenceStorageKey, requiredColumnKeys, columnPreference.key, columnPreference.columns]);

    const visibleColumns = useMemo(() => {
      const visible = new Set(visibleColumnKeys);
      const next = validColumns.filter((column) => visible.has(column.name));
      return next.length > 0 ? next : validColumns.filter((column) => defaultColumnKeys.includes(column.name));
    }, [defaultColumnKeys, validColumns, visibleColumnKeys]);

    const operationButtonCount = Number(Boolean(onEdit)) + Number(Boolean(onCreateChild)) + Number(Boolean(onRemove)) + rowActions.length;
    const hasOperationColumn = operationButtonCount > 0;
    const operationWidth = hasOperationColumn ? operationButtonCount * 34 + 52 : 0;

    const tableColumns: ColumnsType<Record<string, unknown>> = useMemo(() => {
      const nextColumns: ColumnsType<Record<string, unknown>> = visibleColumns.map((column) => {
        const field = apiField(column);
        return {
          title: cleanColumnLabel(column.label),
          dataIndex: field,
          key: column.name,
          align: 'center',
          ellipsis: true,
          width: estimateColumnWidth(column, rows),
          render: (_value, row) => {
            const renderCell = cellRenderers?.[field];
            if (renderCell) return renderCell(rowValue(row, column), row);
            const value = toText(rowValue(row, column));
            const depth = Number(row.__treeDepth ?? 0);
            const hasChildren = Boolean(row.__treeHasChildren);
            const expanded = Boolean(row.__treeExpanded);
            const indent = treeField === field ? depth * 26 : 0;
            const displayValue = column.kind === 'time' ? formatDateTime(value) : resolveColumnDictLabel(column, value, dictionaries);
            const option = findDictionaryOption(dictionaries[getDictTypeForColumn(column)], value);

            if (field === 'isEnable' && onStatusChange) {
              return <Switch checked={rowValue(row, column) === true} disabled={isStatusDisabled?.(row)} onChange={() => onStatusChange(row)} />;
            }

            if (field === 'status' && onStatusChange) {
              const statusOptions = column.dict_type ? (dictionaries[column.dict_type] ?? []) : [];
              const transition = resolveStatusTransition(value, statusOptions);
              if (!transition.interactive) return <CellText field={field} value={value} displayValue={displayValue} option={option} />;
              return (
                <Switch
                  checked={transition.checked}
                  checkedChildren={transition.checkedLabel}
                  unCheckedChildren={transition.uncheckedLabel}
                  disabled={!onStatusChange || !transition.interactive || isStatusDisabled?.(row)}
                  onChange={() => onStatusChange?.(row)}
                />
              );
            }

            if (field === 'icon') {
              return <span className="data-table__icon-cell">{renderSystemIcon(value, 'data-table__menu-icon')}</span>;
            }

            return (
              <span className="data-table__tree-cell" style={{ paddingLeft: `${indent}px` }}>
                {treeField === field && hasChildren && (
                  <Button
                    type="text"
                    size="small"
                    className="data-table__tree-toggle"
                    icon={expanded ? <CaretDownOutlined /> : <CaretRightOutlined />}
                    onClick={(event) => {
                      event.stopPropagation();
                      onToggleTreeRow?.(row);
                    }}
                  />
                )}
                <CellText field={field} value={value} displayValue={displayValue} option={option} />
              </span>
            );
          }
        };
      });

      if (hasOperationColumn) {
        nextColumns.push({
          title: t('components.dataTable.operation'),
          key: 'operation',
          align: 'center',
          fixed: 'right',
          width: operationWidth,
          render: (_value, row) =>
            isOperationHidden?.(row) ? null : (
              <Space size={4} onClick={(event) => event.stopPropagation()}>
                {onEdit && (
                  <Tooltip title={t('components.dataTable.edit')}>
                    <Button type="link" size="small" disabled={isEditDisabled?.(row)} icon={<EditOutlined />} onClick={() => onEdit(row)} />
                  </Tooltip>
                )}
                {onCreateChild && (
                  <Tooltip title={t('components.dataTable.addChild')}>
                    <Button type="link" size="small" icon={<PlusOutlined />} onClick={() => onCreateChild(row)} />
                  </Tooltip>
                )}
                {onRemove && (
                  <Tooltip title={t('common.delete')}>
                    <Button
                      type="link"
                      size="small"
                      danger
                      disabled={isRemoveDisabled?.(row)}
                      icon={<DeleteOutlined />}
                      onClick={() => onRemove(row)}
                    />
                  </Tooltip>
                )}
                {rowActions.map((action) => (
                  <Tooltip key={action.key} title={action.title}>
                    <Button
                      type="link"
                      size="small"
                      danger={action.danger}
                      disabled={action.disabled?.(row)}
                      icon={action.icon}
                      onClick={() => action.onClick(row)}
                    />
                  </Tooltip>
                ))}
              </Space>
            )
        });
      }

      return nextColumns;
    }, [
      cellRenderers,
      dictionaries,
      hasOperationColumn,
      onCreateChild,
      onEdit,
      isEditDisabled,
      isOperationHidden,
      isRemoveDisabled,
      isStatusDisabled,
      onRemove,
      onStatusChange,
      onToggleTreeRow,
      operationWidth,
      rowActions,
      rows,
      t,
      treeField,
      visibleColumns
    ]);

    const handleColumnVisibleChange = useCallback(
      (keys: (string | number)[]) => {
        const next = sanitizeVisibleColumns(keys.map(String), allColumnKeys, defaultColumnKeys, requiredColumnKeys);
        if (next.length > 0) {
          setColumnPreference({ key: preferenceStorageKey, columns: next });
          writeStoredColumnKeys(preferenceStorageKey, next);
        }
      },
      [allColumnKeys, defaultColumnKeys, preferenceStorageKey, requiredColumnKeys]
    );

    const antdRowSelection = useMemo(
      () =>
        rowSelection
          ? {
              selectedRowKeys: rowSelection.selectedRowKeys || [],
              onChange: (keys: React.Key[]) => rowSelection.onChange?.(keys as (string | number)[]),
              columnWidth: 48,
              preserveSelectedRowKeys: rowSelection.preserveSelectedRowKeys,
              getCheckboxProps: (row: Record<string, unknown>) => rowSelection.getCheckboxProps?.(row) ?? { disabled: false }
            }
          : undefined,
      [rowSelection]
    );
    const tableScroll = useMemo(() => ({ x: 'max-content' as const }), []);

    const settingsNode = useMemo(
      () => (
        <div className="data-table__settings">
          <Popover
            trigger="click"
            placement="bottomRight"
            arrow
            overlayClassName="data-table-column-popover"
            content={
              <div className="data-table-column-panel">
                <div className="data-table-column-panel__title">{t('components.dataTable.showHideColumns')}</div>
                <Checkbox.Group value={visibleColumnKeys.length > 0 ? visibleColumnKeys : defaultColumnKeys} onChange={handleColumnVisibleChange}>
                  <Space direction="vertical" size={8}>
                    {validColumns.map((column) => (
                      <Checkbox key={column.name} value={column.name}>
                        {cleanColumnLabel(column.label)}
                      </Checkbox>
                    ))}
                  </Space>
                </Checkbox.Group>
              </div>
            }
          >
            <Button shape="circle" icon={<AppstoreOutlined />} />
          </Popover>
        </div>
      ),
      [defaultColumnKeys, handleColumnVisibleChange, t, validColumns, visibleColumnKeys]
    );

    return (
      <div ref={tableRef} className="admin-scrollbar system-table-body min-h-0 flex-1">
        {toolbarTarget ? createPortal(settingsNode, toolbarTarget) : settingsNode}
        <Table
          bordered
          size="middle"
          loading={loading}
          rowKey={resolveRowKey}
          rowSelection={antdRowSelection}
          columns={tableColumns}
          dataSource={rows}
          pagination={false}
          scroll={tableScroll}
          onRow={(row) => ({
            onClick: () => onRowClick?.(row)
          })}
          rowClassName={(row) => {
            const rowKey = resolveRowKey(row);
            return [
              'system-tree-row',
              `system-tree-row--depth-${Number(row.__treeDepth ?? 0)}`,
              onRowClick ? 'system-tree-row--clickable' : '',
              activeRowKey !== undefined && String(activeRowKey) === rowKey ? 'system-tree-row--active' : ''
            ]
              .filter(Boolean)
              .join(' ');
          }}
          className="system-data-table"
        />
      </div>
    );
  }
);

function cleanColumnLabel(label: string): string {
  return label
    .replace(/（[^）]*）/g, '')
    .replace(/\([^)]*\)/g, '')
    .trim();
}

function estimateColumnWidth(column: SystemColumn, rows: Record<string, unknown>[]): number {
  const field = apiField(column);
  if (column.kind === 'time') {
    return 180;
  }
  const labelWidth = cleanColumnLabel(column.label).length * 18 + 56;
  const sampleWidth = rows.slice(0, 20).reduce((max, row) => Math.max(max, toText(rowValue(row, column)).length * 11 + 56), 0);
  if (column.kind === 'number' || field.endsWith('Id')) {
    return Math.max(110, Math.min(180, Math.max(labelWidth, sampleWidth)));
  }
  return Math.max(120, Math.min(260, Math.max(labelWidth, sampleWidth)));
}

function isDefaultVisibleColumn(column: SystemColumn): boolean {
  if (column.defaultHidden !== undefined) {
    return !column.defaultHidden;
  }
  if (column.primary) {
    return false;
  }
  const field = apiField(column);
  const normalized = field.toLowerCase();
  return !(normalized === 'id' || normalized.endsWith('id'));
}

function readStoredColumnKeys(key: string): string[] {
  if (typeof window === 'undefined') {
    return [];
  }
  try {
    const value = window.localStorage.getItem(key);
    const parsed = value ? JSON.parse(value) : [];
    return Array.isArray(parsed) ? parsed.map(String) : [];
  } catch {
    return [];
  }
}

function writeStoredColumnKeys(key: string, columns: string[]): void {
  if (typeof window === 'undefined') {
    return;
  }
  window.localStorage.setItem(key, JSON.stringify(columns));
}

export default DataTable;

export { DataTable };
