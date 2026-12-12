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

import type {ReactNode} from 'react';
import type {MenuProps} from 'antd';
import {Button, Dropdown, Space} from 'antd';
import {
  DeleteOutlined,
  DownloadOutlined,
  EditOutlined,
  MoreOutlined,
  PlusOutlined,
  ReloadOutlined,
  SearchOutlined,
  UploadOutlined
} from '@ant-design/icons';
import {useLocale} from '@lersosa/platform-web-runtime';
import './Toolbar.scss';

export type ToolbarButtonItem = {
  key: string;
  label: ReactNode;
  icon?: ReactNode;
  danger?: boolean;
  disabled?: boolean;
  loading?: boolean;
  onClick?: () => void;
};

export type ToolbarVisibility = {
  create?: boolean;
  edit?: boolean;
  remove?: boolean;
  more?: boolean;
};

type Props = {
  onCreate?: () => void;
  onEdit?: () => void;
  onRemove?: () => void;
  onImport?: () => void;
  onImportTemplate?: () => void;
  onExport?: () => void;
  onRefresh?: () => void;
  onToggleSearch?: () => void;
  loading?: boolean;
  canEdit?: boolean;
  canRemove?: boolean;
  visible?: ToolbarVisibility;
  extra?: ToolbarButtonItem[];
  moreExtra?: ToolbarButtonItem[];
};

const Toolbar = ({
  onCreate,
  onEdit,
  onRemove,
  onImport,
  onImportTemplate,
  onExport,
  onRefresh,
  onToggleSearch,
  loading = false,
  canEdit = false,
  canRemove = false,
  visible,
  extra,
  moreExtra
}: Props) => {
  const { t } = useLocale();
  const visibility = visible ?? {};

  const showCreate = visibility.create ?? true;
  const showEdit = visibility.edit ?? true;
  const showRemove = visibility.remove ?? true;
  const showImport = !!onImport;
  const showImportTemplate = !!onImportTemplate;
  const showExport = !!onExport;
  const customMenuItems = moreExtra ?? [];
  const showMore = visibility.more ?? (showImport || showImportTemplate || showExport || customMenuItems.length > 0);

  const moreItems: MenuProps['items'] = [
    ...(showImport ? [{ key: 'import', label: t('common.import'), icon: <UploadOutlined />, onClick: onImport }] : []),
    ...(showImportTemplate
      ? [{ key: 'importTemplate', label: t('common.importTemplate'), icon: <DownloadOutlined />, onClick: onImportTemplate }]
      : []),
    ...(showExport ? [{ key: 'export', label: t('common.export'), icon: <DownloadOutlined />, onClick: onExport }] : []),
    ...customMenuItems.map((item) => ({
      key: item.key,
      label: item.label,
      icon: item.icon,
      danger: item.danger,
      disabled: item.disabled,
      onClick: item.onClick
    }))
  ];

  return (
    <div className="system-toolbar flex shrink-0 items-center justify-between">
      <Space size={8}>
        {showCreate && (
          <Button className="system-toolbar-create" type="primary" icon={<PlusOutlined />} onClick={onCreate}>
            {t('common.add')}
          </Button>
        )}
        {showEdit && (
          <Button className="system-toolbar-edit" icon={<EditOutlined />} disabled={!canEdit} onClick={onEdit}>
            {t('common.edit')}
          </Button>
        )}
        {showRemove && (
          <Button className="system-toolbar-remove" danger icon={<DeleteOutlined />} disabled={!canRemove} onClick={onRemove}>
            {t('common.delete')}
          </Button>
        )}
        {(extra ?? []).map((item) => (
          <Button
            className={`system-toolbar-extra${item.danger ? ' system-toolbar-extra--danger' : ''}`}
            key={item.key}
            danger={item.danger}
            disabled={item.disabled}
            loading={item.loading}
            icon={item.icon}
            onClick={item.onClick}
          >
            {item.label}
          </Button>
        ))}
        {showMore && (
          <Dropdown menu={{ items: moreItems }}>
            <Button className="system-toolbar-more" icon={<MoreOutlined />}>
              {t('common.more')}
            </Button>
          </Dropdown>
        )}
      </Space>
      <Space size={8}>
        {onToggleSearch && <Button shape="circle" icon={<SearchOutlined />} onClick={onToggleSearch} />}
        {onRefresh && <Button shape="circle" icon={<ReloadOutlined spin={loading} />} loading={loading} onClick={onRefresh} />}
      </Space>
    </div>
  );
};

export default Toolbar;

export { Toolbar };
