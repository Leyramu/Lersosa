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

import {type SetStateAction, useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {App} from 'antd';
import type {FormMode, SystemTable} from '../model';
import {exportSystemRowsCsv} from '../lib/csv';
import {exportSystemTemplate, MAX_IMPORT_FILE_SIZE, readSystemImport, saveSystemImport} from '../lib/import';
import type {ResourceDisplayDefinition, ResourceImportRow, ResourceManagementBindings} from '../model/resourceBindings';
import {getWebRuntime, useLocale} from '@lersosa/platform-web-runtime';
import {
    apiField,
    buildDictionaryDefaults,
    buildEditablePayload,
    buildExtraSubmitPayload,
    buildSubmitPayload,
    computeFormColumns,
    computeQueryColumns,
    computeTableColumns,
    getRowDisplayName,
    initFormData,
    recordId,
    resolveStatusTransition,
    toText
} from '../lib';

const DEFAULT_PAGE_SIZE = 10;
const DEFAULT_TABLE_COLUMN_LIMIT = 8;
const MAX_FORM_COLUMNS = 16;
function statusConfirmationKey(enabled: boolean): string {
  return enabled ? 'system.confirm.confirmDisable' : 'system.confirm.confirmEnable';
}

export interface UseSystemResourceManagementOptions {
  resource: string;
  bindings: ResourceManagementBindings;
  definition: ResourceDisplayDefinition;
  pageSize?: number;
  tableFields?: string[];
  queryFields?: string[];
  tableColumnLimit?: number;
  maxFormColumns?: number;
  hiddenColumns?: Set<string>;
  readonlyFields?: Set<string>;
  skipAutoLoad?: boolean;
  fixedFormValues?: Record<string, string>;
}

export function useSystemResourceManagement(options: UseSystemResourceManagementOptions) {
  const {
    resource,
    bindings,
    definition,
    pageSize = DEFAULT_PAGE_SIZE,
    tableFields = definition.tableFields,
    queryFields = definition.queryFields,
    tableColumnLimit = DEFAULT_TABLE_COLUMN_LIMIT,
    maxFormColumns = MAX_FORM_COLUMNS,
    hiddenColumns = definition.hiddenColumns,
    readonlyFields = definition.readonlyFields,
    skipAutoLoad = false,
    fixedFormValues = {}
  } = options;

  const { t } = useLocale();
  const { message, modal } = App.useApp();
  const {
    tables,
    table: currentTable,
    state: resourceState,
    dictionaries,
    loadRows: loadBoundRows,
    setPage: updatePage,
    setFilters: updateFilters,
    resetFilters: clearFilters,
    save,
      importBatch,
    modify,
    remove: removeRows
  } = bindings;

  const [saving, setSaving] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [mode, setMode] = useState<FormMode>('create');
  const [editingId, setEditingId] = useState('');
  const [form, setForm] = useState<Record<string, string>>({});
  const [searchVisible, setSearchVisible] = useState(true);
  const [selectedRowKeys, setSelectedRowKeys] = useState<(string | number)[]>([]);
  const [importOpen, setImportOpen] = useState(false);
  const [importRows, setImportRows] = useState<ResourceImportRow[]>([]);
  const [importError, setImportError] = useState('');
  const [importBusy, setImportBusy] = useState(false);
  const [importCompleted, setImportCompleted] = useState(false);
  const importRequest = useRef(false);
    const importFile = useRef<File | undefined>(undefined);
  const importFinished = useRef(false);
  const importVersion = useRef(0);
  const importScope = useRef('');

  const statusOptions = useMemo(() => {
    const statusColumn = currentTable?.columns.find((column) => apiField(column) === 'status');
    return statusColumn?.dict_type ? (dictionaries[statusColumn.dict_type] ?? []) : [];
  }, [currentTable, dictionaries]);
  const rows = resourceState.rows;
  const total = resourceState.total;
  const page = resourceState.page || 1;
  const filters = useMemo(() => resourceState.filters ?? {}, [resourceState.filters]);
  const loading = resourceState.loading;
  const pageCount = Math.max(1, Math.ceil(total / pageSize));
  const currentTableRef = useRef(currentTable);
  const filtersRef = useRef(filters);
  const pageRef = useRef(page);
  const lastLoadedRef = useRef<string>('');

  useEffect(() => {
    currentTableRef.current = currentTable;
  }, [currentTable]);

  useEffect(() => {
    filtersRef.current = filters;
  }, [filters]);

  useEffect(() => {
    pageRef.current = page;
  }, [page]);

  const tableColumns = useMemo(
    () => computeTableColumns(currentTable, tableFields, hiddenColumns, tableColumnLimit),
    [currentTable, hiddenColumns, tableColumnLimit, tableFields]
  );
  const queryColumns = useMemo(() => computeQueryColumns(currentTable, queryFields), [currentTable, queryFields]);
  const formColumns = useMemo(() => computeFormColumns(currentTable, readonlyFields, maxFormColumns), [currentTable, maxFormColumns, readonlyFields]);
    const importColumns = useMemo(
        () => definition.importRules?.fields
            ? (currentTable?.columns ?? []).filter((column) => definition.importRules?.fields?.includes(apiField(column)))
            : formColumns.filter((column) => !hiddenColumns.has(apiField(column))),
        [currentTable, definition.importRules?.fields, formColumns, hiddenColumns]
    );
    useEffect(
        () => () => {
            importVersion.current++;
        },
        []
    );
  const currentImportScope = useCallback(() => {
    try {
      const auth = getWebRuntime().auth;
        return JSON.stringify([resource, auth?.getTenantId(), auth?.service.getSessionUser()?.userId, !!auth?.getToken(), fixedFormValues]);
    } catch {
      return '';
    }
  }, [resource, fixedFormValues]);
  const selectedRows = useMemo(() => {
    if (!currentTable || selectedRowKeys.length === 0) {
      return [];
    }
    const selected = new Set(selectedRowKeys.map(String));
    return rows.filter((row) => selected.has(recordId(currentTable, row)));
  }, [currentTable, rows, selectedRowKeys]);

  const loadRowsWithParams = useCallback(
    async (nextPage?: number, nextFilters?: Record<string, string>) => {
      if (!currentTableRef.current) {
        return;
      }
      await loadBoundRows({
        page: nextPage ?? pageRef.current,
        pageSize,
        filters: nextFilters ?? filtersRef.current
      });
    },
    [loadBoundRows, pageSize]
  );

  const loadRows = useCallback(async () => {
    await loadRowsWithParams();
  }, [loadRowsWithParams]);

  useEffect(() => {
    if (skipAutoLoad || !currentTable) {
      return;
    }
    const trigger = `${page}|${pageSize}|${JSON.stringify(filters)}`;
    if (trigger === lastLoadedRef.current) {
      return;
    }
    lastLoadedRef.current = trigger;
    void loadBoundRows({ page, pageSize, filters });
  }, [currentTable, loadBoundRows, filters, page, pageSize, skipAutoLoad]);

  const setPage = useCallback(
    (nextPage: number) => {
      updatePage(nextPage);
    },
    [updatePage]
  );

  const setFilters = useCallback(
    (nextFilters: SetStateAction<Record<string, string>>) => {
      const value = typeof nextFilters === 'function' ? nextFilters(filtersRef.current) : nextFilters;
      updateFilters(value);
    },
    [updateFilters]
  );

  const resetFilters = useCallback(() => {
    clearFilters();
  }, [clearFilters]);

  const openCreate = useCallback(() => {
    setMode('create');
    setEditingId('');
    setForm({ ...buildDictionaryDefaults(formColumns, dictionaries), ...fixedFormValues });
    setDrawerOpen(true);
  }, [fixedFormValues, formColumns, dictionaries]);

  const openEdit = useCallback(
    (row: Record<string, unknown>) => {
      if (!currentTable) {
        return;
      }
      setMode('edit');
      setEditingId(recordId(currentTable, row));
      setForm({ ...initFormData(row, currentTable, formColumns), ...fixedFormValues });
      setDrawerOpen(true);
    },
    [currentTable, fixedFormValues, formColumns]
  );

    const submit = useCallback(
        async (formOverrides?: Record<string, string>) => {
            if (!currentTable) {
                return;
            }
            setSaving(true);
            try {
                const submitForm = {...form, ...formOverrides};
                const payload = {
                    ...buildSubmitPayload(submitForm, formColumns),
                    ...buildExtraSubmitPayload(submitForm, definition.extraSubmitFields),
                    ...fixedFormValues
                };
                if (mode === 'create') {
                    await save(payload);
                } else {
                    await modify(editingId, payload);
                }
                setDrawerOpen(false);
                await loadRows();
            } catch (error) {
                message.error(error instanceof Error ? error.message : String(error));
            } finally {
                setSaving(false);
            }
        },
        [save, modify, currentTable, definition.extraSubmitFields, editingId, fixedFormValues, form, formColumns, loadRows, message, mode]
    );

  const remove = useCallback(
    async (row: Record<string, unknown>) => {
      if (!currentTable) {
        return;
      }
      await removeRows([recordId(currentTable, row)]);
      await loadRows();
    },
    [removeRows, currentTable, loadRows]
  );

  const confirmDelete = useCallback(
    (row?: Record<string, unknown>) => {
      if (!currentTable) {
        return;
      }
      const ids = row ? [recordId(currentTable, row)] : selectedRowKeys.map(String);
      if (ids.length === 0) {
        message.warning(
          t('system.confirm.selectToDeleteMsg', {
            resource: t(definition.labelKey)
          })
        );
        return;
      }
      modal.confirm({
        title: t('system.confirm.confirmDelete'),
        content: t('system.confirm.confirmDeleteMsg', {
          resource: t(definition.labelKey),
          ids: ids.join(',')
        }),
        okText: t('system.confirm.ok'),
        cancelText: t('common.cancel'),
        onOk: async () => {
          try {
            await removeRows(ids);
            message.success(t('system.confirm.deleteSuccess'));
            setSelectedRowKeys([]);
            await loadRows();
          } catch {
            message.error(t('system.confirm.deleteError'));
          }
        }
      });
    },
    [removeRows, currentTable, definition.labelKey, loadRows, message, modal, selectedRowKeys, t]
  );

  const toggleStatus = useCallback(
    (row: Record<string, unknown>, label = resource) => {
      if (!currentTable) {
        return;
      }
      const id = recordId(currentTable, row);
      const enableField = currentTable.columns.some((column) => apiField(column) === 'isEnable');
      const field = enableField ? 'isEnable' : 'status';
      const transition = enableField
        ? { checked: row.isEnable === true, nextValue: row.isEnable !== true, interactive: true }
        : resolveStatusTransition(toText(row.status), statusOptions);
      if (!transition.interactive) {
        message.warning(t('common.operationFailed'));
        return;
      }
      const displayName = getRowDisplayName(row, currentTable.resource, definition.nameFields, {}) || label;
      modal.confirm({
        title: t('system.confirm.confirmAction'),
        content: t(statusConfirmationKey(transition.checked), { name: displayName }),
        okText: t('system.confirm.ok'),
        cancelText: t('common.cancel'),
        onOk: async () => {
          const payload = buildEditablePayload(currentTable.columns, row, { [field]: transition.nextValue }, hiddenColumns, readonlyFields);
          await modify(id, payload);
          message.success(t('system.confirm.actionSuccess'));
          await loadRows();
        }
      });
    },
    [modify, currentTable, definition.nameFields, hiddenColumns, loadRows, message, modal, readonlyFields, resource, statusOptions, t]
  );

  const exportRows = useCallback(() => {
    if (!currentTable) {
      return;
    }
      return exportSystemRowsCsv(currentTable.label, rows, tableColumns);
  }, [currentTable, rows, tableColumns]);

  const exportTemplate = useCallback(async () => {
    if (!currentTable) {
      return;
    }
    try {
      await exportSystemTemplate(currentTable.label, importColumns, dictionaries, t);
    } catch {
      message.error(t('components.importDialog.downloadFailed'));
    }
  }, [currentTable, importColumns, dictionaries, message, t]);

  const openImport = useCallback(() => {
    if (importRequest.current) return;
      importFile.current = undefined;
    importVersion.current++;
    importFinished.current = false;
    importScope.current = currentImportScope();
    setImportRows([]);
    setImportError('');
    setImportCompleted(false);
    setImportOpen(true);
  }, [currentImportScope]);

  const closeImport = useCallback(() => {
    if (importRequest.current) return;
      importFile.current = undefined;
    importVersion.current++;
    setImportOpen(false);
  }, []);

    const readImportFile = useCallback(
        async (file: File) => {
            if (importRequest.current || importFinished.current) return;
            importFile.current = undefined;
            setImportRows([]);
            setImportError('');
            if (!/\.xlsx$/i.test(file.name) || file.size > MAX_IMPORT_FILE_SIZE) {
                setImportError(t('components.importDialog.fileFormat'));
                return;
            }
            const version = importVersion.current;
            importRequest.current = true;
            setImportBusy(true);
            try {
                const parsed = await readSystemImport(await file.arrayBuffer(), importColumns, dictionaries, t, definition.importRules);
                if (version === importVersion.current) {
                    if (importScope.current !== currentImportScope()) throw new Error(t('components.importDialog.interrupted'));
                    setImportRows(parsed);
                    importFile.current = file;
                }
            } catch (error) {
                if (version === importVersion.current) setImportError(error instanceof Error ? error.message : t('components.importDialog.readFailed'));
            } finally {
                importRequest.current = false;
                if (version === importVersion.current) setImportBusy(false);
            }
        },
        [importColumns, dictionaries, t, definition.importRules, currentImportScope]
    );

  const submitImport = useCallback(async () => {
      if (!importBatch || importRequest.current || importFinished.current || !importRows.length || importRows.some((row) => row.errors.length)) return;
    const version = importVersion.current;
    importRequest.current = true;
    importFinished.current = true;
    setImportBusy(true);
    setImportError('');
    try {
        const result = await saveSystemImport(
            importRows,
            (rows) => importBatch(rows.map(({row, payload}) => ({
                row,
                payload: {...payload, ...fixedFormValues}
            })), importFile.current),
            (next) => {
                if (version === importVersion.current) setImportRows(next);
            },
            t,
            () => version === importVersion.current && importScope.current === currentImportScope(),
            (failure) => {
                if (version === importVersion.current) modal.error({
                    title: t('common.import'),
                    content: failure,
                    okText: t('common.confirm'),
                    centered: true
                });
            }
        );
      if (version === importVersion.current && result.some((row) => row.status === 'success')) {
        try {
          await loadRows();
        } catch {
          setImportError(t('components.importDialog.refreshFailed'));
        }
      }
    } catch (error) {
      if (version === importVersion.current) setImportError(error instanceof Error ? error.message : t('components.importDialog.failed'));
    } finally {
      importRequest.current = false;
      if (version === importVersion.current) {
        setImportBusy(false);
        setImportCompleted(true);
      }
    }
  }, [importRows, importBatch, fixedFormValues, t, currentImportScope, loadRows, modal]);

  return {
    tables,
    currentTable: currentTable as SystemTable | undefined,
    tableColumns,
    queryColumns,
    formColumns,
    rows,
    total,
    page,
    pageCount,
    filters,
    loading,
      error: resourceState.error,
      dictionaries,
    saving,
    drawerOpen,
    mode,
    editingId,
    form,
    setPage,
    setFilters,
    resetFilters,
    setDrawerOpen,
    setForm,
    loadRows,
    loadRowsWithParams,
    selectedRowKeys,
    selectedRows,
    searchVisible,
    setSearchVisible,
    handleSelectionChange: setSelectedRowKeys,
    openCreate,
    openEdit,
    submit,
    remove,
    confirmDelete,
    toggleStatus,
    exportRows,
    exportTemplate,
    importOpen,
    importRows,
    importColumns,
      importSensitiveFields: definition.importRules?.sensitiveFields ?? [],
    importError,
    importBusy,
    importCompleted,
    openImport,
    closeImport,
    readImportFile,
    submitImport
  };
}

export type { ResourceManagementBindings, ResourceDisplayDefinition, SystemResourcePageState } from '../model/resourceBindings';
