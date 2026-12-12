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

import { useLocale } from '@lersosa/platform-web-runtime';
import { ossDefinition } from '../model/resourceDefinition';
import { useState, useCallback, useEffect, useMemo, useRef } from 'react';
import { Modal, message } from 'antd';
import { readOss, removeOss } from '../api/ossApi';
import { getOssTable } from '../model/resourceTable';
import {apiField, recordId, sortByFields, toText} from '@lersosa/web-ui/lib';

import { translateWebRuntime as t } from '@lersosa/platform-web-runtime';
import { useRuntimeConfig } from '@lersosa/platform-web-runtime/config';

export function useOssManagement() {
  const { t: translateTable } = useLocale();
  const runtimeConfig = useRuntimeConfig(false);
  const currentTable = useMemo(() => getOssTable(translateTable), [translateTable]);
  const [rows, setRows] = useState<Record<string, unknown>[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [searchVisible, setSearchVisible] = useState(true);
  const [selectedRowKeys, setSelectedRowKeys] = useState<(string | number)[]>([]);

  // OSS-specific upload state
  const [uploadOpen, setUploadOpen] = useState(false);
  const [uploadType, setUploadType] = useState<'file' | 'image'>('file');
  const [previewOverride, setPreviewOverride] = useState<boolean | null>(null);
  const previewEnabled = runtimeConfig.ossPreviewListResource && (previewOverride ?? true);
  const setPreviewEnabled = useCallback((value: boolean) => {
    setPreviewOverride(value);
  }, []);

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
    const columns = currentTable.columns.filter((column) => !ossDefinition.hiddenColumns.has(apiField(column)));
    return sortByFields(columns, ossDefinition.tableFields).slice(0, Math.max(5, ossDefinition.tableFields.length || 8));
  }, [currentTable]);

  const queryColumns = useMemo(() => {
    if (!currentTable) return [];
    const columns = currentTable.columns.filter((column) => column.kind === 'string' && !column.primary);
    const allowed = new Set(ossDefinition.queryFields);
    return sortByFields(
      columns.filter((column) => allowed.has(apiField(column))),
      ossDefinition.queryFields
    );
  }, [currentTable]);

  const fetchRows = useCallback(async () => {
    if (!currentTable) return null;
    return readOss({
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

  const remove = useCallback(
    async (row: Record<string, unknown>) => {
      if (!currentTable) return;
      const id = recordId(currentTable, row);
      await removeOss(id);
      await loadRows();
    },
    [currentTable, loadRows]
  );

  const handleDelete = useCallback(
    (row?: Record<string, unknown>) => {
      const ossId = row ? row.ossId : selectedRowKeys;
      if (!ossId || (Array.isArray(ossId) && ossId.length === 0)) {
        message.warning(t('oss.selectFilesToDelete'));
        return;
      }
      const ossIds = Array.isArray(ossId) ? ossId.join(',') : toText(ossId);
      Modal.confirm({
        title: t('system.confirm.confirmDelete'),
        content: t('oss.confirmDeleteObjects', { ids: ossIds }),
        okText: t('common.confirm'),
        cancelText: t('common.cancel'),
        onOk: async () => {
          try {
            if (row) await remove(row);
            else {
              for (const id of Array.isArray(ossId) ? ossId : [ossId]) {
                await remove({ ossId: id });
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

  const handleDownload = useCallback((row: Record<string, unknown>) => {
    const url = row.url as string;
    if (!url) {
      message.warning(t('oss.fileUrlMissing'));
      return;
    }
    const link = document.createElement('a');
    link.href = url;
    link.download = (row.originalName as string) || (row.fileName as string) || 'download';
    link.target = '_blank';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  }, []);

  const handleUploadFile = useCallback(() => {
    setUploadType('file');
    setUploadOpen(true);
  }, []);

  const handleUploadImage = useCallback(() => {
    setUploadType('image');
    setUploadOpen(true);
  }, []);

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
  return {
    queryColumns,
    tableColumns,
    rows,
    total,
    page,
    pageCount,
    filters,
    loading,
    selectedRowKeys,
    uploadOpen,
    uploadType,
    previewEnabled,
    setUploadOpen,
    setPreviewEnabled,
    setFilters,
    setPage,
    loadRows,
    resetFilters,
    handleDelete,
    handleDownload,
    handleUploadFile,
    handleUploadImage,
    handleSelectionChange: setSelectedRowKeys,
    searchVisible,
    setSearchVisible
  };
}
