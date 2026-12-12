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

import { describe, expect, test } from 'vite-plus/test';
import {markBranchNodesUnselectable, rowsToTreeNodes, toAntdTreeSelectData} from '../../src/resources/lib/trees';

describe('system tree construction', () => {
  test('adds a repeated backend row to its parent only once', () => {
    const tree = rowsToTreeNodes(
      [
        { deptId: '1', parentId: '0', deptName: '总部' },
        { deptId: '2', parentId: '1', deptName: '研发部门' },
        { deptId: '2', parentId: '1', deptName: '研发部门' }
      ],
      { idField: 'deptId', parentField: 'parentId', labelField: 'deptName' }
    );

    expect(tree).toHaveLength(1);
    expect(tree[0]?.children).toHaveLength(1);
  });

  test('keeps organization branches visible but only leaf departments selectable', () => {
    const tree = rowsToTreeNodes(
      [
        { deptId: '1', parentId: '0', deptName: 'XXX科技' },
        { deptId: '2', parentId: '1', deptName: '深圳总公司' },
        { deptId: '3', parentId: '2', deptName: '研发部门' }
      ],
      { idField: 'deptId', parentField: 'parentId', labelField: 'deptName' }
    );

    expect(toAntdTreeSelectData(markBranchNodesUnselectable(tree))).toEqual([
      {
        key: '1',
        value: '1',
        title: 'XXX科技',
        disabled: true,
        selectable: false,
        children: [
          {
            key: '2',
            value: '2',
            title: '深圳总公司',
            disabled: true,
            selectable: false,
            children: [
              {
                key: '3',
                value: '3',
                title: '研发部门',
                disabled: false,
                selectable: true,
                children: undefined
              }
            ]
          }
        ]
      }
    ]);
  });
});
