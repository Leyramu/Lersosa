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
import {resolveStatusTransition} from '../../src/resources/lib/status';
import {buildDictionaryDefaults} from '../../src/resources/lib/dictionaries';

test('new resource forms use database defaults rather than option order', () => {
  const columns = [
    {
      name: 'status',
      json_name: 'status',
      label: 'Status',
      type: 'varchar',
      kind: 'string' as const,
      required: true,
      primary: false,
      dict_type: 'status'
    }
  ];
  expect(
    buildDictionaryDefaults(columns, {
      status: [
        { value: 'closed', label: '关闭', sort: 1, isEnable: true },
        { value: 'normal', label: '运行中', sort: 2, isEnable: true, isDefault: true }
      ]
    })
  ).toEqual({ status: 'normal' });
});

describe('System status semantics', () => {
  test('uses semantic values instead of dictionary order', () => {
    expect(
      resolveStatusTransition('normal', [
        { value: 'disable', label: '停用', sort: 1, isEnable: true },
        { value: 'normal', label: '正常', sort: 2, isEnable: true }
      ])
    ).toEqual({
      checked: true,
      checkedValue: 'normal',
      uncheckedValue: 'disable',
      checkedLabel: '正常',
      uncheckedLabel: '停用',
      nextValue: 'disable',
      interactive: true
    });
  });

  test('supports numeric normal and disabled values', () => {
    expect(
      resolveStatusTransition('1', [
        { value: '0', label: '正常', sort: 1, isEnable: true },
        { value: '1', label: '停用', sort: 2, isEnable: true }
      ])
    ).toMatchObject({
      checked: false,
      nextValue: '0',
      interactive: true
    });
  });

  test('uses backend labels when values are domain-specific', () => {
    expect(
      resolveStatusTransition('OPEN', [
        { value: 'CLOSED', label: '禁用', sort: 1, isEnable: true },
        { value: 'OPEN', label: '启用', sort: 2, isEnable: true }
      ])
    ).toMatchObject({
      checked: true,
      checkedValue: 'OPEN',
      uncheckedValue: 'CLOSED',
      nextValue: 'CLOSED',
      interactive: true
    });
  });

  test('disables ambiguous status controls', () => {
    expect(
      resolveStatusTransition('pending', [
        {
          value: 'pending',
          label: '待处理',
          sort: 1,
          isEnable: true
        }
      ])
    ).toMatchObject({
      checked: false,
      nextValue: 'pending',
      interactive: false
    });
  });
});
