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
import {FormDrawer} from '@lersosa/web-ui/form-drawer';
import {DataTable} from '@lersosa/web-ui/data-table';
import {DataPager} from '@lersosa/web-ui/data-pager';
import {SearchPanel} from '@lersosa/web-ui/search-panel';
import {Toolbar} from '@lersosa/web-ui/toolbar';
import { Button, Form, Image, Input, InputNumber, Upload } from 'antd';
import { UploadOutlined } from '@ant-design/icons';
import { useCandidateManagement } from '../hooks/useCandidateManagement';
import { useWebRuntimeLocale } from '@lersosa/platform-web-runtime';

const CandidatePage = () => {
  const { t } = useWebRuntimeLocale();
  const {
    form,
    filters,
    setFilters,
    searchVisible,
    setSearchVisible,
    resetFilters,
    queryColumns,
    tableColumns,
    rows,
    total,
    page,
    pageCount,
    pageSize,
    loading,
    saving,
    modalOpen,
    editing,
    selectedRowKeys,
    selectedRow,
    fileList,
    setModalOpen,
    setSelectedRowKeys,
    setFileList,
    loadRows,
    openCreate,
    openEdit,
    submit,
    removeRows
  } = useCandidateManagement();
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
          onCreate={openCreate}
          onEdit={() => selectedRow && openEdit(selectedRow)}
          onRemove={() => void removeRows(selectedRowKeys.map(String))}
          onRefresh={() => void loadRows()}
          onToggleSearch={() => setSearchVisible(!searchVisible)}
          loading={loading}
          canEdit={Boolean(selectedRow)}
          canRemove={selectedRowKeys.length > 0}
        />
        <DataTable
          resource="candidate"
          primaryFields={['id']}
          columns={tableColumns}
          rows={rows}
          cellRenderers={{
            url: (value, row) => <Image width={72} height={54} src={toText(value)} alt={toText(row.name)} className="rounded object-cover" />
          }}
          loading={loading}
          onEdit={openEdit}
          onRemove={(row) => void removeRows([toText(row.id)])}
          rowSelection={{ selectedRowKeys, onChange: setSelectedRowKeys }}
        />
        <DataPager total={total} page={page} pageCount={pageCount} pageSize={pageSize} onPageChange={(next) => void loadRows(next)} />
      </div>
      <FormDrawer
        title={editing ? t('stellar.candidate.editTitle') : t('stellar.candidate.createTitle')}
        open={modalOpen}
        width={760}
        onClose={() => setModalOpen(false)}
        onSubmit={() => void submit()}
        saving={saving}
        mode={editing ? 'edit' : 'create'}
      >
        <Form form={form} layout="vertical" className="grid grid-cols-2 gap-x-4">
          <Form.Item label={t('stellar.infoName')} name="name" rules={[{ required: true, message: t('stellar.candidate.namePlaceholder') }]}>
            <Input />
          </Form.Item>
          <Form.Item label={t('stellar.surveyName')} name="surveyName">
            <Input />
          </Form.Item>
          <Form.Item label={t('common.period')} name="period">
            <InputNumber className="w-full" />
          </Form.Item>
          <Form.Item label={t('stellar.dispersionMeasure')} name="dispersionMeasure">
            <InputNumber className="w-full" />
          </Form.Item>
          <Form.Item label={t('stellar.raDeg')} name="raDeg">
            <InputNumber className="w-full" />
          </Form.Item>
          <Form.Item label={t('stellar.decDeg')} name="decDeg">
            <InputNumber className="w-full" />
          </Form.Item>
          <Form.Item label={t('stellar.galacticLongitude')} name="galacticLongitude">
            <InputNumber className="w-full" />
          </Form.Item>
          <Form.Item label={t('stellar.galacticLatitude')} name="galacticLatitude">
            <InputNumber className="w-full" />
          </Form.Item>
          {!editing && (
            <>
              <Form.Item label={t('stellar.score')} name="score">
                <InputNumber className="w-full" min={0} max={1} step={0.0001} />
              </Form.Item>
              <Form.Item label={t('stellar.candidate.image')} required>
                <Upload beforeUpload={() => false} maxCount={1} fileList={fileList} onChange={({ fileList }) => setFileList(fileList)}>
                  <Button icon={<UploadOutlined />}>{t('stellar.candidate.selectImage')}</Button>
                </Upload>
              </Form.Item>
            </>
          )}
        </Form>
      </FormDrawer>
    </div>
  );
};
export default CandidatePage;
