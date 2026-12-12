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

import {useResourceImport} from '@lersosa/web-ui/resource-import';
import {translateWebRuntime as t, useLocale} from '@lersosa/platform-web-runtime';
import {ossConfigDefinition, ossConfigHiddenFormFields} from '../model/resourceDefinition';
import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {message, Modal} from 'antd';
import {
  getOssconfig,
  importOssConfigs,
  modifyOssconfig,
  readOssconfig,
  removeOssconfig,
  saveOssconfig
} from '../api/ossconfigApi';
import {getOssConfigTable} from '../model/resourceTable';
import {
  apiField,
  buildDictionaryDefaults,
  buildEditablePayload,
  buildSubmitPayload,
  normalizeEditableFormValue,
  recordId,
  rowValue,
  sortByFields,
  toText
} from '@lersosa/web-ui/lib';
import {useColumnDictionaryOptions} from '@lersosa/web-ui/column-dictionary';
import {useSystemDictionaries} from '@lersosa/platform-web-runtime/dictionaries';

export function useOssConfigManagement() {
  const { t: translateTable } = useLocale();
  const currentTable = useMemo(() => getOssConfigTable(translateTable), [translateTable]);
  const [rows, setRows] = useState<Record<string, unknown>[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [mode, setMode] = useState<'create' | 'edit'>('create');
  const [editingId, setEditingId] = useState('');
  const [form, setForm] = useState<Record<string, string>>({});
  const [searchVisible, setSearchVisible] = useState(true);
  const [selectedRowKeys, setSelectedRowKeys] = useState<(string | number)[]>([]);
  const serviceOptions = useColumnDictionaryOptions(currentTable, 'service');
  const accessPolicyOptions = useColumnDictionaryOptions(currentTable, 'accessPolicy');
  const yesNoOptions = useColumnDictionaryOptions(currentTable, 'isDefault');
  const dictionaries = useSystemDictionaries();

  const pageSize = 10;

  const pageRef = useRef(page);
  const filtersRef = useRef(filters);

  useEffect(() => {
    pageRef.current = page;
    filtersRef.current = filters;
  }, [page, filters]);

  const pageCount = Math.max(1, Math.ceil(total / pageSize));

  const tableColumns = useMemo(() => {
    if (!currentTable) return [];
    const columns = currentTable.columns.filter((column) => !ossConfigDefinition.hiddenColumns.has(apiField(column)));
    return sortByFields(columns, ossConfigDefinition.tableFields).slice(0, Math.max(5, ossConfigDefinition.tableFields.length || 8));
  }, [currentTable]);

  const queryColumns = useMemo(() => {
    if (!currentTable) return [];
    const columns = currentTable.columns.filter((column) => column.kind === 'string' && !column.primary);
    const allowed = new Set(ossConfigDefinition.queryFields);
    return sortByFields(
      columns.filter((column) => allowed.has(apiField(column))),
      ossConfigDefinition.queryFields
    );
  }, [currentTable]);

  const formColumns = useMemo(() => {
    if (!currentTable) return [];
    return currentTable.columns
      .filter((column) => {
        const field = apiField(column);
        return !column.primary && column.kind !== 'bytes' && !ossConfigDefinition.readonlyFields.has(field) && !ossConfigHiddenFormFields.has(field);
      })
      .slice(0, 16);
  }, [currentTable]);

  const fetchRows = useCallback(async () => {
    if (!currentTable) return null;
    return readOssconfig({
      page: pageRef.current,
      pageSize,
      ...filtersRef.current
    });
  }, [currentTable, pageSize]);

  const loadRows = useCallback(async () => {
    setLoading(true);
    try {
      const result = await fetchRows();
      if (result) {
        setRows(result.rows);
        setTotal(Number(result.total ?? 0));
      }
    } finally {
      setLoading(false);
    }
  }, [fetchRows]);

  const selectedRows = useMemo(() => {
    if (!currentTable || selectedRowKeys.length === 0) return [];
    const selected = new Set(selectedRowKeys.map(String));
    return rows.filter((row) => selected.has(recordId(currentTable, row)));
  }, [currentTable, rows, selectedRowKeys]);

  const openCreate = useCallback(() => {
    setMode('create');
    setEditingId('');
    setForm(buildDictionaryDefaults(formColumns, dictionaries));
    setDrawerOpen(true);
  }, [formColumns, dictionaries]);

  const openEdit = useCallback(
    async (row: Record<string, unknown>) => {
      if (!currentTable) return;
      try {
        const id = recordId(currentTable, row);
        const detail = await getOssconfig(id);
        const next: Record<string, string> = {};
        for (const column of formColumns) {
          const field = apiField(column);
          next[field] = normalizeEditableFormValue(currentTable.resource, field, toText(rowValue(detail, column)));
        }
        setMode('edit');
        setEditingId(id);
        setForm(next);
        setDrawerOpen(true);
      } catch (error) {
        message.error(error instanceof Error ? error.message : String(error));
      }
    },
    [currentTable, formColumns]
  );

  const submit = useCallback(async () => {
    if (!currentTable) return;
    setSaving(true);
    try {
      const payload = buildSubmitPayload(form, formColumns);
      if (mode === 'create') await saveOssconfig(payload);
      else await modifyOssconfig(editingId, payload);
      setDrawerOpen(false);
      await loadRows();
    } catch (error) {
      message.error(error instanceof Error ? error.message : String(error));
    } finally {
      setSaving(false);
    }
  }, [currentTable, formColumns, mode, form, editingId, loadRows]);

  const remove = useCallback(
    async (row: Record<string, unknown>) => {
      if (!currentTable) return;
      const id = recordId(currentTable, row);
      await removeOssconfig(id);
      await loadRows();
    },
    [currentTable, loadRows]
  );

  const toggleStatus = useCallback(
    (row: Record<string, unknown>, label = t('ossconfig.title')) => {
      if (!currentTable) return;
      const id = recordId(currentTable, row);
      const current = row.isEnable === true;
      const next = !current;
      Modal.confirm({
        title: t('system.confirm.confirmAction'),
        content: t(current ? 'system.confirm.confirmDisable' : 'system.confirm.confirmEnable', {
          name: toText(row.configKey ?? row.bucketName ?? id) || label
        }),
        okText: t('common.confirm'),
        cancelText: t('common.cancel'),
        onOk: async () => {
          const payload = buildEditablePayload(
            currentTable.columns,
            row,
            { isEnable: next },
            ossConfigDefinition.hiddenColumns,
            ossConfigDefinition.readonlyFields
          );
          await modifyOssconfig(id, payload);
          message.success(t('system.confirm.actionSuccess'));
          await loadRows();
        }
      });
    },
    [currentTable, loadRows]
  );

  const handleCreate = useCallback(() => {
    openCreate();
  }, [openCreate]);

  const handleEdit = useCallback(
    (row: Record<string, unknown>) => {
      void openEdit(row);
    },
    [openEdit]
  );

  const handleDelete = useCallback(
    (row?: Record<string, unknown>) => {
      const ossConfigId = row ? rowValue(row, 'ossConfigId') : selectedRowKeys;
      if (!ossConfigId || (Array.isArray(ossConfigId) && ossConfigId.length === 0)) {
        message.warning(t('ossconfig.selectConfigsToDelete'));
        return;
      }
      const ossConfigIds = Array.isArray(ossConfigId) ? ossConfigId.join(',') : toText(ossConfigId);
      Modal.confirm({
        title: t('system.confirm.confirmDelete'),
        content: t('ossconfig.confirmDeleteConfigs', { ids: ossConfigIds }),
        okText: t('common.confirm'),
        cancelText: t('common.cancel'),
        onOk: async () => {
          try {
            if (row) await remove(row);
            else {
              for (const id of Array.isArray(ossConfigId) ? ossConfigId : [ossConfigId]) {
                await remove({ ossConfigId: id });
              }
            }
            message.success(t('system.confirm.deleteSuccess'));
            setSelectedRowKeys([]);
          } catch {
            message.error(t('system.confirm.deleteError'));
          }
        }
      });
    },
    [selectedRowKeys, remove]
  );

  const handleStatusChange = useCallback(
    (row: Record<string, unknown>) => {
      toggleStatus(row, t('ossconfig.title'));
    },
    [toggleStatus]
  );

  useEffect(() => {
    let cancelled = false;
    const loadData = async () => {
      setLoading(true);
      try {
        const result = await fetchRows();
        if (!cancelled && result) {
          setRows(result.rows);
          setTotal(Number(result.total ?? 0));
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };
    void loadData();
    return () => {
      cancelled = true;
    };
  }, [fetchRows, filters, page]);

  const resetFilters = useCallback(() => {
    setFilters({});
    setPage(1);
  }, []);
  const exportRows = useCallback(() => {
    message.info(t('ossconfig.exportDeveloping'));
  }, []);

    const fileImport = useResourceImport({
        resource: 'ossconfig',
        label: translateTable('ossconfig.title'),
        columns: currentTable.columns.filter((column) => !column.primary && !ossConfigDefinition.readonlyFields.has(apiField(column))),
        dictionaries,
        rules: {uniqueFields: ['configKey'], sensitiveFields: ['accessKey', 'secretKey']},
        importFile: importOssConfigs,
        loadRows
    });
  return {
      ...fileImport,
    currentTable,
    tableColumns,
    queryColumns,
    formColumns,
    serviceOptions,
    accessPolicyOptions,
    yesNoOptions,
    rows,
    total,
    page,
    pageCount,
    filters,
    loading,
    saving,
    drawerOpen,
    mode,
    form,
    setPage,
    setFilters,
    setDrawerOpen,
    setForm,
    loadRows,
    selectedRowKeys,
    selectedRows,
    searchVisible,
    setSearchVisible,
    handleSelectionChange: setSelectedRowKeys,
    openCreate,
    openEdit,
    submit,
    remove,
    toggleStatus,
    handleCreate,
    handleEdit,
    handleDelete,
    handleStatusChange,
    resetFilters,
    exportRows
  };
}
