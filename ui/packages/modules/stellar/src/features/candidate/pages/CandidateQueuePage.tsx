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

import {toText, toNumber} from '@lersosa/web-ui/normalization';
import {DataTable, type DataTableRowAction} from '@lersosa/web-ui/data-table';
import {DataPager} from '@lersosa/web-ui/data-pager';
import {SearchPanel} from '@lersosa/web-ui/search-panel';
import {Toolbar} from '@lersosa/web-ui/toolbar';
import {SchemaForm} from '@lersosa/web-ui/schema-form';
import {InfoPanel} from '@lersosa/web-ui/info-panel';
import { Card, Image, List, Modal, Spin } from 'antd';
import {
  BranchesOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  EyeOutlined,
  LeftOutlined,
  RightOutlined,
  StarOutlined
} from '@ant-design/icons';
import { useLocale } from '@lersosa/platform-web-runtime';
import { useCandidateQueueManagement } from '../hooks/useCandidateQueueManagement';
import type { CandidateQueueMode } from '../model/resourceDefinition';

const CandidateQueuePage = ({ mode }: { mode: CandidateQueueMode }) => {
  const { t } = useLocale();
  const {
    rows,
    total,
    page,
    pageSize,
    pageCount,
    loading,
    review,
    setReview,
    types,
    selectedType,
    setSelectedType,
    filters,
    setFilters,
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
  } = useCandidateQueueManagement(mode);
  const gallery = mode === 'filter' || mode === 'screen';
  const disabled = (row: Record<string, unknown>) => actingId === toText(row.id);
  const rowActions: DataTableRowAction[] = [
    { key: 'preview', title: t('common.stellarDetail'), icon: <EyeOutlined />, onClick: setPreviewRow },
    ...(mode === 'filter' || mode === 'screen'
      ? [
          {
            key: 'left',
            title: t(mode === 'filter' ? 'common.noise' : 'common.markType'),
            icon: <CloseCircleOutlined />,
            disabled,
            onClick: (row: Record<string, unknown>) => void mark(row, 'left')
          },
          {
            key: 'right',
            title: t(mode === 'filter' ? 'common.candidate' : 'common.typeUnchanged'),
            icon: <CheckCircleOutlined />,
            disabled,
            onClick: (row: Record<string, unknown>) => void mark(row, 'right')
          }
        ]
      : mode === 'match'
        ? [
            {
              key: 'match',
              title: t('stellar.candidate.matchAction'),
              icon: <BranchesOutlined />,
              disabled,
              onClick: (row: Record<string, unknown>) => void generate(row)
            }
          ]
        : [
            {
              key: 'known',
              title: t('stellar.candidate.known'),
              icon: <CheckCircleOutlined />,
              disabled,
              onClick: (row: Record<string, unknown>) => submit(row, 'confirmed_known')
            },
            {
              key: 'new',
              title: t('stellar.candidate.newDiscovery'),
              icon: <StarOutlined />,
              disabled,
              onClick: (row: Record<string, unknown>) => submit(row, 'confirmed_new')
            },
            {
              key: 'reject',
              title: t('stellar.candidate.reject'),
              icon: <CloseCircleOutlined />,
              danger: true,
              disabled,
              onClick: (row: Record<string, unknown>) => submit(row, 'rejected')
            }
          ])
  ];
  return (
    <div className="admin-page flex flex-col">
      <div className={`search-panel-wrapper ${searchVisible ? 'search-panel-visible' : 'search-panel-hidden'}`}>
        <SearchPanel
          columns={queryColumns}
          filters={filters}
          loading={loading}
          onChange={setFilters}
          onSearch={() => void loadRows(1)}
          onReset={resetFilters}
          showCreateTime={false}
        />
      </div>
      <div className="admin-card flex min-h-0 flex-1 flex-col overflow-hidden">
        <Toolbar
          visible={{ create: false, edit: false, remove: false }}
          onRefresh={() => void loadRows()}
          onToggleSearch={() => setSearchVisible(!searchVisible)}
          loading={loading}
          extra={
            mode === 'screen'
              ? [
                  {
                    key: 'candidate',
                    label: t('stellar.candidate.candidateReview'),
                    disabled: review === 'candidate',
                    onClick: () => setReview('candidate')
                  },
                  { key: 'noise', label: t('stellar.candidate.noiseReview'), disabled: review === 'noise', onClick: () => setReview('noise') }
                ]
              : []
          }
        />
        {mode === 'screen' && (
          <SchemaForm
            mode="edit"
            form={{ typeCode: selectedType }}
            onChange={(form) => setSelectedType(form.typeCode ?? '')}
            extraFields={[{ name: 'typeCode', label: t('common.type'), widget: 'select', options: types }]}
          />
        )}
        {gallery ? (
          <div className="resource-gallery min-h-0 flex-1 overflow-auto">
            <Spin spinning={loading}>
              <List
                grid={{ gutter: 16, xs: 2, sm: 2, md: 4, lg: 4, xl: 6 }}
                dataSource={rows}
                renderItem={(row) => (
                  <List.Item key={toText(row.id)}>
                    <Card
                      hoverable
                      className="overflow-hidden"
                      cover={<img src={toText(row.url)} alt={toText(row.name)} loading="lazy" className="h-40 w-full object-cover" />}
                      onClick={() => setPreviewRow(row)}
                    >
                      <Card.Meta
                        title={toText(row.name)}
                        description={`${toText(row.typeName || row.typeCode)} · ${toNumber(row.score).toFixed(3)}`}
                      />
                    </Card>
                  </List.Item>
                )}
              />
            </Spin>
          </div>
        ) : (
          <>
            <DataTable
              resource={`candidate-${mode}`}
              primaryFields={['id']}
              columns={tableColumns}
              rows={rows}
              loading={loading}
              rowActions={rowActions}
              onRowClick={setPreviewRow}
            />
            <DataPager total={total} page={page} pageCount={pageCount} pageSize={pageSize} onPageChange={(next) => void loadRows(next)} />
          </>
        )}
      </div>
      <Modal open={previewRow !== undefined} title={t('common.stellarDetail')} width={960} footer={null} onCancel={() => setPreviewRow(undefined)}>
        {gallery && previewRow && (
          <Toolbar
            visible={{ create: false, edit: false, remove: false }}
            extra={[
              ...rowActions
                .filter((action) => action.key !== 'preview')
                .map((action) => ({
                  key: action.key,
                  label: action.title,
                  icon: action.icon,
                  disabled: action.disabled?.(previewRow),
                  onClick: () => action.onClick(previewRow)
                })),
              { key: 'previous', label: t('common.previous'), icon: <LeftOutlined />, onClick: () => movePreview(-1) },
              { key: 'next', label: t('common.next'), icon: <RightOutlined />, onClick: () => movePreview(1) }
            ]}
          />
        )}
        <Image src={toText(previewRow?.url)} alt={toText(previewRow?.name)} />
        <InfoPanel fields={previewFields} />
      </Modal>
      {mode === 'match' && (
        <Modal open={matchResult !== null} title={t('stellar.candidate.matchTitle')} width={960} footer={null} onCancel={() => setMatchResult(null)}>
          <DataTable resource="candidate-matches" primaryFields={['matchId']} columns={matchColumns} rows={matchResult ?? []} />
        </Modal>
      )}
    </div>
  );
};
export default CandidateQueuePage;
