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

import {ImportDialog} from '@lersosa/web-ui/import-dialog';
import {Input, Radio} from 'antd';
import {DataTable} from '@lersosa/web-ui/data-table';
import {DataPager} from '@lersosa/web-ui/data-pager';
import {SearchPanel} from '@lersosa/web-ui/search-panel';
import {SchemaForm} from '@lersosa/web-ui/schema-form';
import {FormDrawer} from '@lersosa/web-ui/form-drawer';
import {Toolbar} from '@lersosa/web-ui/toolbar';
import {findSelectedSystemRow} from '@lersosa/web-ui/lib';
import {useOssConfigManagement} from '../hooks/useOssConfigManagement';
import {useLocale} from '@lersosa/platform-web-runtime';
import {ossProtocol} from '../model/resourceDefinition';

/**
 * 存储配置管理页面
 * 提供 OSS 存储配置列表、新增、编辑、删除、状态切换等功能
 */

const OssConfigPage = () => {
  const { t } = useLocale();
  const {
      importOpen,
      importRows,
      importColumns,
      importError,
      importBusy,
      importCompleted,
      importSensitiveFields,
      openImport,
      closeImport,
      exportTemplate,
      readImportFile,
      submitImport,
    accessPolicyOptions,
    yesNoOptions,
    queryColumns,
    tableColumns,
    formColumns,
    serviceOptions,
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
    setFilters,
    setPage,
    setForm,
    setDrawerOpen,
    loadRows,
    resetFilters,
    submit,
    exportRows,
    handleCreate,
    handleEdit,
    handleDelete,
    handleStatusChange,
    handleSelectionChange,
    searchVisible,
    setSearchVisible
  } = useOssConfigManagement();

  const hasSelected = selectedRowKeys.length > 0;
  const singleSelected = selectedRowKeys.length === 1;
  const selectedRow = singleSelected ? findSelectedSystemRow(rows, 'ossConfigId', selectedRowKeys[0]) : undefined;

  const protocol = ossProtocol(form.isHttps);

  return (
    <div className="admin-page flex flex-col">
      <div className={`search-panel-wrapper ${searchVisible ? 'search-panel-visible' : 'search-panel-hidden'}`}>
        <SearchPanel
          columns={queryColumns}
          filters={filters}
          loading={loading}
          onChange={setFilters}
          onSearch={() => void loadRows()}
          onReset={resetFilters}
        />
      </div>
      <div className="admin-card flex min-h-0 flex-1 flex-col overflow-hidden">
        <Toolbar
            onImport={openImport}
          onCreate={handleCreate}
          onEdit={() => selectedRow && handleEdit(selectedRow)}
          onRemove={() => handleDelete()}
          onExport={exportRows}
          onRefresh={() => void loadRows()}
          onToggleSearch={() => setSearchVisible(!searchVisible)}
          loading={loading}
          canEdit={singleSelected}
          canRemove={hasSelected}
        />
        <DataTable
          resource="ossconfig"
          primaryFields={['ossConfigId']}
          columns={tableColumns}
          rows={rows}
          onEdit={handleEdit}
          onRemove={(row) => handleDelete(row)}
          onStatusChange={handleStatusChange}
          rowSelection={{
            selectedRowKeys,
            onChange: handleSelectionChange
          }}
        />
        <DataPager total={total} page={page} pageCount={pageCount} onPageChange={setPage} />
      </div>

        <ImportDialog
            open={importOpen}
            rows={importRows}
            columns={importColumns}
            error={importError}
            busy={importBusy}
            completed={importCompleted}
            sensitiveFields={importSensitiveFields}
            onClose={closeImport}
            onTemplate={() => void exportTemplate()}
            onRead={readImportFile}
            onSubmit={submitImport}
        />
      <FormDrawer
        open={drawerOpen}
        mode={mode}
        title={t('ossconfig.title')}
        width={800}
        saving={saving}
        onClose={() => setDrawerOpen(false)}
        onSubmit={() => void submit()}
      >
        <SchemaForm
          className="system-modal-form"
          columns={formColumns}
          defaultSpan={12}
          fieldOverrides={{
            configKey: { placeholder: t('ossconfig.configKeyPlaceholder') },
            service: { placeholder: t('ossconfig.service') },
            endpoint: {
              control: (
                <Input
                  value={form.endpoint || ''}
                  prefix={<span style={{ color: '#999' }}>{protocol}</span>}
                  placeholder={t('ossconfig.endpointPlaceholder')}
                  onChange={(e) => setForm({ ...form, endpoint: e.target.value })}
                />
              )
            },
            domain: {
              control: (
                <Input
                  value={form.domain || ''}
                  prefix={<span style={{ color: '#999' }}>{protocol}</span>}
                  placeholder={t('ossconfig.domainPlaceholder')}
                  onChange={(e) => setForm({ ...form, domain: e.target.value })}
                />
              )
            },
            accessKey: { placeholder: t('ossconfig.accessKeyPlaceholder') },
            secretKey: { widget: 'password', placeholder: t('ossconfig.secretKeyPlaceholder') },
            bucketName: { placeholder: t('ossconfig.bucketNamePlaceholder') },
            prefix: { placeholder: t('ossconfig.prefixPlaceholder') },
            isHttps: {
              control: (
                <Radio.Group
                  value={form.isHttps}
                  disabled={yesNoOptions.length === 0}
                  onChange={(e) => setForm({ ...form, isHttps: e.target.value })}
                  options={yesNoOptions}
                />
              )
            },
            accessPolicy: {
              control: (
                <Radio.Group
                  value={form.accessPolicy}
                  disabled={accessPolicyOptions.length === 0}
                  onChange={(e) => setForm({ ...form, accessPolicy: e.target.value })}
                  options={accessPolicyOptions.map((opt) => ({ label: opt.label, value: opt.value }))}
                />
              )
            },
            region: { placeholder: t('ossconfig.regionPlaceholder') },
            isDefault: {
              options: yesNoOptions,
              placeholder: t('ossconfig.isDefaultPlaceholder')
            },
            remark: { widget: 'textarea', span: 24, placeholder: t('ossconfig.remarkPlaceholder') }
          }}
          form={form}
          mode={mode}
          onChange={setForm}
        />
      </FormDrawer>
    </div>
  );
};

export default OssConfigPage;
