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
import {useMemo, useState} from 'react';
import {Button, Checkbox, Popover, Space, Tooltip} from 'antd';
import type {ColumnsType} from 'antd/es/table';
import {SettingOutlined} from '@ant-design/icons';
import {
    columnPreferenceKey,
    getWebRuntimeCurrentUserId,
    readWebRuntimeStorageItem,
    sanitizeVisibleColumns,
    useWebRuntimeLocale,
    writeWebRuntimeStorageItem
} from '@lersosa/platform-web-runtime';

export function useColumnVisibility<T>(
  resource: string,
  columns: ColumnsType<T>,
  defaultKeys: string[]
): { columns: ColumnsType<T>; selector: ReactNode } {
  const { t } = useWebRuntimeLocale();
  const configurableColumns = useMemo(() => columns.filter((column) => String(column.key ?? '') !== 'operation'), [columns]);
  const allKeys = configurableColumns.map((column) => String(column.key ?? '')).filter(Boolean);
  const storageKey = useMemo(() => {
    return columnPreferenceKey(getWebRuntimeCurrentUserId(), resource);
  }, [resource]);
  const [visibleKeys, setVisibleKeys] = useState<string[]>(() =>
    sanitizeVisibleColumns(readStoredKeys(storageKey), allKeys, defaultKeys, defaultKeys.slice(0, 1))
  );

  const visibleSet = useMemo(() => new Set(visibleKeys), [visibleKeys]);
  const visibleColumns = useMemo(
    () => columns.filter((column) => String(column.key ?? '') === 'operation' || visibleSet.has(String(column.key ?? ''))),
    [columns, visibleSet]
  );

  const selector = (
    <Popover
      trigger="click"
      content={
        <Checkbox.Group
          value={visibleKeys}
          onChange={(values) => {
            const next = sanitizeVisibleColumns(values.map(String), allKeys, defaultKeys, defaultKeys.slice(0, 1));
            setVisibleKeys(next);
            writeWebRuntimeStorageItem(storageKey, JSON.stringify(next));
          }}
        >
          <Space direction="vertical">
            {configurableColumns.map((column) => (
              <Checkbox key={String(column.key)} value={String(column.key)}>
                {column.title as ReactNode}
              </Checkbox>
            ))}
          </Space>
        </Checkbox.Group>
      }
    >
      <Tooltip title={t('components.dataTable.showHideColumns')}>
        <Button shape="circle" icon={<SettingOutlined />} />
      </Tooltip>
    </Popover>
  );

  return { columns: visibleColumns, selector };
}

function readStoredKeys(storageKey: string): string[] {
  try {
    const parsed = JSON.parse(readWebRuntimeStorageItem(storageKey) || '[]');
    return Array.isArray(parsed) ? parsed.map(String) : [];
  } catch {
    return [];
  }
}
