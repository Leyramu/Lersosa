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

import {Button, DatePicker, Form, Space} from 'antd';
import dayjs from 'dayjs';
import {LoadingOutlined, ReloadOutlined, SearchOutlined} from '@ant-design/icons';
import SearchField from './SearchField';
import {apiField} from '../resources/lib';
import {DATE_TIME_DISPLAY_FORMAT} from '../resources/lib/dateTime';
import type {SystemColumn} from '../resources/model';
import {useLocale} from '@lersosa/platform-web-runtime';
import './SearchPanel.scss';

type Props = {
  columns: SystemColumn[];
  filters: Record<string, string>;
  loading?: boolean;
  onChange: (filters: Record<string, string>) => void;
  onSearch: () => void;
  onReset: () => void;
  showCreateTime?: boolean;
};

const { RangePicker } = DatePicker;

const SearchPanel = ({ columns, filters, loading, onChange, onSearch, onReset, showCreateTime = true }: Props) => {
  const { t } = useLocale();

  return (
    <div className="admin-card system-search-panel mb-3">
      <Form layout="inline" className="system-search-form" colon={false}>
        {columns.map((column) => {
          const key = apiField(column);
          return (
            <SearchField key={column.name} column={column} value={filters[key] ?? ''} onChange={(value) => onChange({ ...filters, [key]: value })} />
          );
        })}
        {showCreateTime && (
          <Form.Item label={<span className="font-semibold text-slate-700">{t('common.createTime')}</span>}>
            <RangePicker
              className="w-[286px]"
              showTime
              format={DATE_TIME_DISPLAY_FORMAT}
              value={filters.beginTime && filters.endTime ? [dayjs(filters.beginTime), dayjs(filters.endTime)] : null}
              onChange={(range) =>
                onChange({
                  ...filters,
                  beginTime: range?.[0]?.toISOString() ?? '',
                  endTime: range?.[1]?.toISOString() ?? ''
                })
              }
            />
          </Form.Item>
        )}
        <Form.Item className="system-search-action">
          <Space size={8}>
            <Button type="primary" icon={loading ? <LoadingOutlined /> : <SearchOutlined />} onClick={onSearch}>
              {t('common.search')}
            </Button>
            <Button icon={<ReloadOutlined />} onClick={onReset}>
              {t('common.reset')}
            </Button>
          </Space>
        </Form.Item>
      </Form>
    </div>
  );
};

export default SearchPanel;

export { SearchPanel };
