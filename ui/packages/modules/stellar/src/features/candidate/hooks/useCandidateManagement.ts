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

import {toText} from '@lersosa/web-ui/normalization';
import { table } from '../model/resourceTable';
import { candidateDefinition } from '../model/resourceDefinition';
import {apiField, sortByFields} from '@lersosa/web-ui/lib';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { Form, Modal, message } from 'antd';
import type { UploadFile } from 'antd';
import { useWebRuntimeLocale } from '@lersosa/platform-web-runtime';
import { createStellarData, deleteStellarData, queryStellarData, updateStellarData } from '../api/candidateApi';
const pageSize = 10;
export function useCandidateManagement() {
  const { t } = useWebRuntimeLocale();
  const [form] = Form.useForm<Record<string, unknown>>();
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [searchVisible, setSearchVisible] = useState(true);
  const queryColumns = useMemo(
    () =>
      sortByFields(
        table.columns.filter((column) => candidateDefinition.queryFields.includes(apiField(column))),
        candidateDefinition.queryFields
      ).map((column) => ({ ...column, label: t(column.label) })),
    [t]
  );
  const tableColumns = useMemo(
    () =>
      sortByFields(
        table.columns.filter(
          (column) => !candidateDefinition.hiddenColumns.has(apiField(column)) && candidateDefinition.tableFields.includes(apiField(column))
        ),
        candidateDefinition.tableFields
      ).map((column) => ({ ...column, label: t(column.label) })),
    [t]
  );
  const [rows, setRows] = useState<Record<string, unknown>[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Record<string, unknown> | null>(null);
  const [selectedRowKeys, setSelectedRowKeys] = useState<(string | number)[]>([]);
  const [fileList, setFileList] = useState<UploadFile[]>([]);

  const loadRows = useCallback(
    async (nextPage = page, values = filters) => {
      setLoading(true);
      try {
        const result = await queryStellarData({ ...values, page: nextPage, pageSize });
        setRows(result.rows);
        setTotal(result.total);
        setPage(nextPage);
      } finally {
        setLoading(false);
      }
    },
    [page, filters]
  );

  useEffect(() => {
    void Promise.resolve().then(async () => {
      setLoading(true);
      try {
        const result = await queryStellarData({ page: 1, pageSize });
        setRows(result.rows);
        setTotal(result.total);
        setPage(1);
      } finally {
        setLoading(false);
      }
    });
  }, []);

  const openCreate = () => {
    setEditing(null);
    setFileList([]);
    form.resetFields();
    setModalOpen(true);
  };

  const openEdit = useCallback(
    (row: Record<string, unknown>) => {
      setEditing(row);
      setFileList([]);
      form.setFieldsValue({
        name: row.name,
        period: row.period,
        dispersionMeasure: row.dispersionMeasure,
        raDeg: row.raDeg,
        decDeg: row.decDeg,
        galacticLongitude: row.galacticLongitude,
        galacticLatitude: row.galacticLatitude,
        surveyName: row.surveyName,
        score: row.score
      });
      setModalOpen(true);
    },
    [form]
  );

  const submit = async () => {
    try {
      const values = await form.validateFields();
      const file = fileList[0]?.originFileObj;
      setSaving(true);
      if (editing) {
        await updateStellarData(toText(editing.id), values);
      } else {
        await createStellarData({ ...values, file });
      }
      message.success(t('stellar.operationSuccess'));
      setModalOpen(false);
      await loadRows(editing ? page : 1);
    } catch (error) {
      if (error instanceof Error) message.error(t('common.operationFailed'));
    } finally {
      setSaving(false);
    }
  };

  const removeRows = useCallback(
    async (ids: string[]) => {
      if (ids.length === 0) {
        message.warning(t('stellar.selectToDelete'));
        return;
      }
      Modal.confirm({
        title: t('stellar.confirmDelete'),
        content: t('stellar.candidate.confirmDeleteContent', { count: ids.length }),
        okText: t('stellar.ok'),
        cancelText: t('common.cancel'),
        onOk: async () => {
          await deleteStellarData(ids);
          message.success(t('stellar.deleteSuccess'));
          setSelectedRowKeys([]);
          await loadRows(1);
        }
      });
    },
    [loadRows, t]
  );

  return {
    form,
    filters,
    setFilters,
    searchVisible,
    setSearchVisible,
    resetFilters: () => {
      setFilters({});
      void loadRows(1, {});
    },
    queryColumns,
    tableColumns,
    rows,
    total,
    page,
    pageSize,
    pageCount: Math.max(1, Math.ceil(total / pageSize)),
    loading,
    saving,
    modalOpen,
    editing,
    selectedRowKeys,
    selectedRow: selectedRowKeys.length === 1 ? rows.find((row) => toText(row.id) === String(selectedRowKeys[0])) : undefined,
    fileList,
    setModalOpen,
    setSelectedRowKeys,
    setFileList,
    loadRows,
    openCreate,
    openEdit,
    submit,
    removeRows
  };
}
