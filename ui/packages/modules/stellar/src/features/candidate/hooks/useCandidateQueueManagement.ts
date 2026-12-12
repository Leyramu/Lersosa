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
import {apiField, sortByFields} from '@lersosa/web-ui/lib';
import {normalizeResourceTable} from '@lersosa/web-ui/resource-table';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Modal, message } from 'antd';
import { useLocale } from '@lersosa/platform-web-runtime';
import { queryStellarData, matchStellar, verifyStellar, screeningStellar, reviewStellar } from '../api/candidateApi';
import { table, matchTable } from '../model/resourceTable';
import { candidateDefinition, type CandidateQueueMode } from '../model/resourceDefinition';

export function useCandidateQueueManagement(mode: CandidateQueueMode) {
  const { t } = useLocale();
  const [rows, setRows] = useState<Record<string, unknown>[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [review, setReview] = useState('candidate');
  const [types, setTypes] = useState<{ value: string; label: string }[]>([]);
  const [selectedType, setSelectedType] = useState('');
  const [filters, setFilters] = useState<Record<string, string>>({});
  const [searchVisible, setSearchVisible] = useState(true);
  const [actingId, setActingId] = useState<string>();
  const [previewRow, setPreviewRow] = useState<Record<string, unknown>>();
  const [matchResult, setMatchResult] = useState<Record<string, unknown>[] | null>(null);
  const pageRef = useRef(1);
  const filtersRef = useRef(filters);
  const latestRequest = useRef(0);
  const gallery = mode === 'filter' || mode === 'screen';
  const pageSize = gallery ? 24 : 10;
  const currentTable = useMemo(() => normalizeResourceTable(table, { idField: 'id', label: table.label, virtualColumns: [], translate: t }), [t]);
  const tableColumns = useMemo(
    () =>
      sortByFields(
        currentTable.columns.filter((column) => apiField(column) !== 'url' && candidateDefinition.tableFields.includes(apiField(column))),
        candidateDefinition.tableFields
      ),
    [currentTable]
  );
  const queryColumns = useMemo(() => currentTable.columns.filter((column) => apiField(column) === 'name'), [currentTable]);
  const matchColumns = useMemo(
    () => normalizeResourceTable(matchTable, { idField: 'matchId', label: matchTable.label, virtualColumns: [], translate: t }).columns,
    [t]
  );
  const previewFields = currentTable.columns
    .filter((column) => apiField(column) !== 'url')
    .map((column) => ({ name: column.name, label: column.label, value: toText(previewRow?.[apiField(column)]) }));

  const loadRows = useCallback(
    async (nextPage = pageRef.current) => {
      const requestedPage = gallery ? 1 : nextPage;
      const request = ++latestRequest.current;
      setLoading(true);
      try {
        const flags =
          mode === 'filter' || mode === 'screen'
            ? {
                ...(mode === 'filter' ? { onlyUnknown: true } : review === 'noise' ? { onlyNoise: true } : { onlyCandidate: true }),
                reviewStatus: mode === 'filter' ? 'pending' : 'reviewing',
                currentStage: 'screening',
                randomize: true,
                includeTypes: true
              }
            : { [mode === 'match' ? 'matchQueue' : 'verifyQueue']: true };
        const result = await queryStellarData({ ...filtersRef.current, ...flags, page: requestedPage, pageSize });
        if (request !== latestRequest.current) return;
        setRows(result.rows);
        setTotal(result.total);
        setPage(requestedPage);
        pageRef.current = requestedPage;
        setTypes(
          (result.types ?? [])
            .filter((type) => !['unknown', 'candidate'].includes(toText(type.typeCode)))
            .map((type) => ({ value: toText(type.typeCode), label: toText(type.typeName) }))
        );
      } finally {
        if (request === latestRequest.current) setLoading(false);
      }
    },
    [mode, review, gallery, pageSize]
  );
  useEffect(() => {
    void Promise.resolve().then(() => loadRows(1));
  }, [loadRows]);
  const changeFilters = (next: Record<string, string>) => {
    filtersRef.current = next;
    setFilters(next);
  };
  const resetFilters = () => {
    changeFilters({});
    void loadRows(1);
  };
  const mark = async (row: Record<string, unknown>, direction: 'left' | 'right') => {
    if (mode === 'screen' && direction === 'left' && !selectedType) {
      message.warning(t('stellar.candidate.selectReviewType'));
      return;
    }
    setActingId(toText(row.id));
    try {
      if (mode === 'filter') await screeningStellar(toText(row.id), direction);
      else await reviewStellar(toText(row.id), selectedType, direction === 'right');
      message.success(t('stellar.candidate.marked'));
      await loadRows();
      setPreviewRow(undefined);
    } finally {
      setActingId(undefined);
    }
  };
  const generate = async (row: Record<string, unknown>) => {
    setActingId(toText(row.id));
    try {
      const result = await matchStellar(toText(row.id));
      setMatchResult(result);
      message.success(t(result.length > 0 ? 'stellar.candidate.matchGenerated' : 'stellar.candidate.matchNotFound'));
      await loadRows();
    } finally {
      setActingId(undefined);
    }
  };
  const submit = (row: Record<string, unknown>, status: 'confirmed_known' | 'confirmed_new' | 'rejected') => {
    const titles = {
      confirmed_known: 'stellar.candidate.confirmKnown',
      confirmed_new: 'stellar.candidate.confirmNew',
      rejected: 'stellar.candidate.confirmReject'
    };
    Modal.confirm({
      title: t(titles[status]),
      okText: t('common.confirm'),
      cancelText: t('common.cancel'),
      onOk: async () => {
        setActingId(toText(row.id));
        try {
          await verifyStellar(toText(row.id), status);
          message.success(t('stellar.candidate.verifyComplete'));
          await loadRows();
        } finally {
          setActingId(undefined);
        }
      }
    });
  };
  const movePreview = (offset: number) => {
    if (rows.length === 0) return;
    const index = rows.findIndex((row) => toText(row.id) === toText(previewRow?.id));
    setPreviewRow(rows[(index + offset + rows.length) % rows.length]);
  };
  return {
    rows,
    total,
    page,
    pageSize,
    pageCount: Math.max(1, Math.ceil(total / pageSize)),
    loading,
    review,
    setReview,
    types,
    selectedType,
    setSelectedType,
    filters,
    setFilters: changeFilters,
    searchVisible,
    setSearchVisible,
    resetFilters,
    tableColumns,
    queryColumns,
    matchColumns,
    previewRow,
    setPreviewRow,
    previewFields,
    movePreview,
    actingId,
    matchResult,
    setMatchResult,
    loadRows,
    mark,
    generate,
    submit
  };
}
