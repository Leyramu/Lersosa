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

import {useCallback, useEffect, useMemo, useState} from 'react';
import {message, Modal} from 'antd';
import {apiField, buildDictionaryDefaults, buildSubmitPayload, recordId, rowValue, toText} from '../lib';
import type {SystemTable} from '../model';
import {useWebRuntimeLocale} from '@lersosa/platform-web-runtime';
import type {ResourceCatalogBindings} from '../model/resourceBindings';
import {useCrudDictionaries} from './useCrudDictionaries';
import {useResourceImport} from './useResourceImport';

type FormMode = 'create' | 'edit';

export function useResourceCatalog(bindings: ResourceCatalogBindings, pageSize = 10) {
  const { resource } = bindings;
  const dictionaries = useCrudDictionaries();
  const [rows, setRows] = useState<Record<string, unknown>[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [mode, setMode] = useState<FormMode>('create');
  const [editingId, setEditingId] = useState('');
  const [form, setForm] = useState<Record<string, string>>({});
  const [selectedRowKeys, setSelectedRowKeys] = useState<(string | number)[]>([]);
  const [searchVisible, setSearchVisible] = useState(true);
  const { t } = useWebRuntimeLocale();
  const tables = useMemo<SystemTable[]>(
    () => [
      { ...bindings.table, label: t(bindings.table.label), columns: bindings.table.columns.map((column) => ({ ...column, label: t(column.label) })) }
    ],
    [bindings.table, t]
  );

  const currentTable = useMemo(() => tables.find((table) => table.resource === resource), [resource, tables]);
  const pageCount = Math.max(1, Math.ceil(total / pageSize));
  const tableColumns = useMemo(() => currentTable?.columns ?? [], [currentTable]);
  const queryColumns = useMemo(() => {
    if (!currentTable) return [];
    const allowed = new Set<string>(bindings.queryFields);
    return currentTable.columns.filter((column) => allowed.has(apiField(column)));
  }, [currentTable, bindings.queryFields]);
  const formColumns = useMemo(() => {
    if (!currentTable) return [];
    return currentTable.columns.filter((column) => {
      const field = apiField(column);
      return !column.primary && column.kind !== 'bytes' && !bindings.readonlyFields.has(field);
    });
  }, [currentTable, bindings.readonlyFields]);
  const loadRows = useCallback(async () => {
    if (!currentTable) return;
    setLoading(true);
    try {
      const result = await bindings.read({ page, pageSize, ...filters });
      setRows(result.rows);
      setTotal(result.total);
    } finally {
      setLoading(false);
    }
  }, [currentTable, filters, page, pageSize, bindings]);
  useEffect(() => {
    void Promise.resolve().then(() => {
      setPage(1);
      setFilters({});
      setSelectedRowKeys([]);
      setDrawerOpen(false);
    });
  }, [resource]);
  useEffect(() => {
    void Promise.resolve().then(() => {
      void loadRows();
    });
  }, [loadRows]);
  const resetFilters = () => {
    setFilters({});
    setPage(1);
  };
  const openCreate = () => {
    setMode('create');
    setEditingId('');
    setForm(buildDictionaryDefaults(formColumns, dictionaries));
    setDrawerOpen(true);
  };
  const openEdit = (row: Record<string, unknown>) => {
    if (!currentTable) return;
    const next: Record<string, string> = {};
    for (const column of formColumns) next[apiField(column)] = toText(rowValue(row, column));
    setMode('edit');
    setEditingId(recordId(currentTable, row));
    setForm(next);
    setDrawerOpen(true);
  };
  const submit = async () => {
    if (!currentTable) return;
    setSaving(true);
    try {
      const payload = buildSubmitPayload(form, formColumns);
      if (mode === 'create') await bindings.save?.(payload);
      else await bindings.modify?.(editingId, payload);
      message.success(t('system.confirm.actionSuccess'));
      setDrawerOpen(false);
      await loadRows();
    } catch (error) {
      message.error(error instanceof Error ? error.message : String(error));
    } finally {
      setSaving(false);
    }
  };
  const remove = async (row?: Record<string, unknown>) => {
    if (!currentTable) return;
    const ids = row ? [recordId(currentTable, row)] : selectedRowKeys;
    if (ids.length === 0) {
      message.warning(t('system.confirm.selectToDeleteMsg', { resource: currentTable.label }));
      return;
    }
    Modal.confirm({
      title: t('system.confirm.confirmDelete'),
      content: t('system.confirm.confirmDeleteMsg', { resource: currentTable.label, ids: ids.join(',') }),
      okText: t('common.confirm'),
      cancelText: t('common.cancel'),
      onOk: async () => {
        for (const id of ids) await bindings.remove?.(id);
        setSelectedRowKeys([]);
        message.success(t('system.confirm.deleteSuccess'));
        await loadRows();
      }
    });
  };
    const fileImport = useResourceImport({
        resource,
        label: currentTable?.label ?? resource,
        columns: formColumns,
        dictionaries,
        rules: bindings.importRules,
        importFile: bindings.importFile,
        loadRows
    });
  return {
      ...fileImport,
    currentTable,
    tableColumns,
    queryColumns,
    formColumns,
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
    selectedRowKeys,
    searchVisible,
    setSearchVisible,
    setFilters,
    setPage,
    setDrawerOpen,
    setForm,
    loadRows,
    resetFilters,
    handleSelectionChange: setSelectedRowKeys,
    openCreate,
    openEdit,
    submit,
    remove
  };
}
