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

import {Alert, Button, Modal, Space, Table, Tag, Typography, Upload} from 'antd';
import {UploadOutlined} from '@ant-design/icons';
import {useLocale} from '@lersosa/platform-web-runtime';
import type {ResourceImportRow} from '../resources/model/resourceBindings';
import type {SystemColumn} from '../resources/model';
import {toText} from '../resources/lib/fields';
import {apiField} from '../resources/lib/tables';
import {resolveColumnDictLabel} from '../resources/lib/dictionaries';
import {useCrudDictionaries} from '../resources/hooks/useCrudDictionaries';

type Props = {
    open: boolean;
    rows: ResourceImportRow[];
    columns: SystemColumn[];
    busy: boolean;
    completed: boolean;
    error: string;
    sensitiveFields?: readonly string[];
    onClose: () => void;
    onRead: (file: File) => Promise<void>;
    onSubmit: () => Promise<void>;
    onTemplate: () => void | Promise<void>;
};

export function ImportDialog({
                                 open,
                                 rows,
                                 columns,
                                 busy,
                                 completed,
                                 error,
                                 sensitiveFields = [],
                                 onClose,
                                 onRead,
                                 onSubmit,
                                 onTemplate
                             }: Props) {
    const {t} = useLocale();
    const dictionaries = useCrudDictionaries();
    const invalid = rows.filter((row) => row.errors.length).length;
    const success = rows.filter((row) => row.status === 'success').length;
    const failed = rows.filter((row) => row.status === 'failed').length;
    const skipped = rows.filter((row) => row.status === 'skipped').length;
    return (
        <Modal open={open} title={t('common.import')} width={860} centered onCancel={onClose} closable={!busy}
               keyboard={!busy}
               mask={{closable: !busy}} destroyOnHidden
               footer={<Space>
                   <Button disabled={busy} onClick={onClose}>{t('common.close')}</Button>
                   {!completed && <Button type="primary" loading={busy} disabled={busy || !rows.length || invalid > 0}
                                          onClick={() => void onSubmit()}>{t('common.confirm')}</Button>}
               </Space>}
        >
            <Space orientation="vertical" size="middle" style={{width: '100%'}}>
                <Alert type="info" showIcon title={t('components.importDialog.instructions')}/>
                <Space>
                    <Button disabled={busy} onClick={() => void onTemplate()}>{t('common.downloadTemplate')}</Button>
                    <Upload accept=".xlsx" showUploadList={false} disabled={busy || completed} beforeUpload={(file) => {
                        void onRead(file);
                        return false;
                    }}>
                        <Button icon={<UploadOutlined/>}
                                disabled={busy || completed}>{t('components.importDialog.selectFile')}</Button>
                    </Upload>
                </Space>
                {error && <Alert type="error" showIcon title={error}/>}
                {rows.length > 0 && <>
                    <Typography.Text>{completed
                        ? t('components.importDialog.summary', {success, failed, skipped})
                        : t('components.importDialog.preview', {count: rows.length, invalid})}</Typography.Text>
                    <Table<ResourceImportRow> size="small" rowKey="row" dataSource={rows} scroll={{x: 650}}
                                              pagination={{pageSize: 5, hideOnSinglePage: true, showSizeChanger: false}}
                                              columns={[
                                                  {
                                                      title: t('components.importDialog.row'),
                                                      dataIndex: 'row',
                                                      width: 85
                                                  },
                                                  ...columns.map((column) => ({
                                                      title: column.label,
                                                      width: 150,
                                                      render: (_: unknown, row: ResourceImportRow) => {
                                                          const value = toText(row.payload[apiField(column)]);
                                                          if (sensitiveFields.includes(apiField(column))) return value ? '••••••••' : '';
                                                          return resolveColumnDictLabel(column, value, dictionaries) || value;
                                                      }
                                                  })),
                                                  {
                                                      title: t('components.importDialog.result'), render: (_, row) => {
                                                          const status = row.errors.length ? 'invalid' : row.status;
                                                          const statusLabel = t(`components.importDialog.${status}`);
                                                          const details = row.errors.length ? row.errors.join('；') : row.message;
                                                          return <Space orientation="vertical" size={2}>
                                                              <Tag
                                                                  color={status === 'success' ? 'success' : status === 'invalid' || status === 'failed' ? 'error' : 'default'}>{statusLabel}</Tag>
                                                              {details !== statusLabel && details}
                                                          </Space>;
                                                      }
                                                  }
                                              ]}
                    />
                </>}
            </Space>
        </Modal>
    );
}
