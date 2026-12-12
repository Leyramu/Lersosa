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

import { Button, Form, Modal, Upload, message } from 'antd';
import { DeleteOutlined, DownloadOutlined, EyeOutlined, EyeInvisibleOutlined, SettingOutlined, UploadOutlined } from '@ant-design/icons';
import {DataTable} from '@lersosa/web-ui/data-table';
import {DataPager} from '@lersosa/web-ui/data-pager';
import {SearchPanel} from '@lersosa/web-ui/search-panel';
import {Toolbar} from '@lersosa/web-ui/toolbar';
import { useOssManagement } from '../hooks/useOssManagement';
import { requestWebNavigation, useLocale } from '@lersosa/platform-web-runtime';

/**
 * 文件管理页面
 * 提供 OSS 文件列表、上传、下载、删除、预览开关及跳转配置等功能
 */

const OssPage = () => {
  const { t } = useLocale();
  const {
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
    handleSelectionChange,
    searchVisible,
    setSearchVisible
  } = useOssManagement();

  const hasSelected = selectedRowKeys.length > 0;

  const rowActions = [
    {
      key: 'download',
      title: t('oss.download'),
      icon: <DownloadOutlined />,
      onClick: (row: Record<string, unknown>) => handleDownload(row)
    },
    {
      key: 'remove',
      title: t('common.delete'),
      icon: <DeleteOutlined />,
      danger: true,
      onClick: (row: Record<string, unknown>) => handleDelete(row)
    }
  ];

  const handleUploadOk = () => {
    setUploadOpen(false);
    void loadRows();
    message.success(t('oss.uploadSuccess'));
  };

  const handleNavigateConfig = () => {
    requestWebNavigation('@lersosa/module-oss', '/app/system/oss-config/index');
  };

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
          showCreateTime
        />
      </div>
      <div className="admin-card flex min-h-0 flex-1 flex-col overflow-hidden">
        <Toolbar
          visible={{ create: false, edit: false }}
          onRemove={() => handleDelete()}
          onRefresh={() => void loadRows()}
          onToggleSearch={() => setSearchVisible(!searchVisible)}
          loading={loading}
          canRemove={hasSelected}
          extra={[
            {
              key: 'uploadFile',
              label: t('oss.uploadFile'),
              icon: <UploadOutlined />,
              onClick: handleUploadFile
            },
            {
              key: 'uploadImage',
              label: t('oss.uploadImage'),
              icon: <UploadOutlined />,
              onClick: handleUploadImage
            },
            {
              key: 'previewSwitch',
              label: t('oss.previewSwitch', { status: previewEnabled ? t('oss.enabled') : t('oss.disabled') }),
              icon: previewEnabled ? <EyeOutlined /> : <EyeInvisibleOutlined />,
              danger: previewEnabled,
              onClick: () => setPreviewEnabled(!previewEnabled)
            },
            {
              key: 'configManage',
              label: t('oss.configManage'),
              icon: <SettingOutlined />,
              onClick: handleNavigateConfig
            }
          ]}
        />
        <DataTable
          resource="oss"
          primaryFields={['ossId']}
          columns={tableColumns}
          rows={rows}
          onRemove={(row) => handleDelete(row)}
          rowActions={rowActions}
          rowSelection={{
            selectedRowKeys,
            onChange: handleSelectionChange
          }}
        />
        <DataPager total={total} page={page} pageCount={pageCount} onPageChange={setPage} />
      </div>

      <Modal
        title={uploadType === 'file' ? t('oss.uploadFile') : t('oss.uploadImage')}
        open={uploadOpen}
        width={500}
        onCancel={() => setUploadOpen(false)}
        onOk={handleUploadOk}
      >
        <Form layout="vertical" className="mt-4">
          <Form.Item label={uploadType === 'file' ? t('oss.selectFile') : t('oss.selectImage')}>
            <Upload.Dragger accept={uploadType === 'image' ? '.png,.jpg,.jpeg' : undefined} beforeUpload={() => false} maxCount={1}>
              <p className="ant-upload-drag-icon">
                <UploadOutlined style={{ fontSize: 32, color: '#1677ff' }} />
              </p>
              <p className="ant-upload-text">{t('oss.dragUpload')}</p>
              <p className="ant-upload-hint">{uploadType === 'image' ? t('oss.imageFormats') : t('oss.fileFormats')}</p>
            </Upload.Dragger>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default OssPage;
