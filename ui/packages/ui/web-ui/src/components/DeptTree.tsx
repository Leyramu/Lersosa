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

import { useState } from 'react';
import { Button, Input, Tree } from 'antd';
import { MenuFoldOutlined, MenuUnfoldOutlined, SearchOutlined } from '@ant-design/icons';
import type { DataNode } from 'antd/es/tree';
import type {SystemTreeNode} from '../resources/model';
import { useLocale } from '@lersosa/platform-web-runtime';
import {filterDepartmentTree, getDepartmentTreeKeys, normalizeDepartmentTreeData} from '../resources/lib';
import './DeptTree.scss';

type Props = {
  data?: DataNode[] | SystemTreeNode[];
  onSelect?: (id: string | undefined) => void;
  expandedKeys?: (string | number)[];
  onExpand?: (keys: (string | number)[]) => void;
};

const DeptTree = ({ data = [], onSelect, expandedKeys = [], onExpand }: Props) => {
  const { t } = useLocale();
  const [searchValue, setSearchValue] = useState('');

  const normalizedData = normalizeDepartmentTreeData(data as Array<DataNode & SystemTreeNode>);
  const allKeys = getDepartmentTreeKeys(normalizedData).map((key) => (typeof key === 'bigint' ? String(key) : key));
  const allExpanded = allKeys.length > 0 && allKeys.every((key) => expandedKeys.map(String).includes(String(key)));
  const filteredData = filterDepartmentTree(normalizedData, searchValue);
  const effectiveExpandedKeys = searchValue.trim()
    ? getDepartmentTreeKeys(filteredData).map((key) => (typeof key === 'bigint' ? String(key) : key))
    : expandedKeys;

  return (
    <div className="admin-card dept-tree">
      <div className="dept-tree__search">
        <Input
          placeholder={t('components.deptTree.placeholder')}
          prefix={<SearchOutlined className="text-slate-400" />}
          allowClear
          value={searchValue}
          onChange={(e) => setSearchValue(e.target.value)}
        />
        <Button icon={allExpanded ? <MenuFoldOutlined /> : <MenuUnfoldOutlined />} onClick={() => onExpand?.(allExpanded ? [] : allKeys)} />
      </div>
      <Tree
        treeData={filteredData}
        expandedKeys={effectiveExpandedKeys}
        onExpand={(keys) => onExpand?.(keys.map((key) => (typeof key === 'bigint' ? String(key) : key)))}
        onSelect={(keys) => onSelect?.(keys[0] ? String(keys[0]) : undefined)}
      />
    </div>
  );
};

export default DeptTree;

export { DeptTree };
