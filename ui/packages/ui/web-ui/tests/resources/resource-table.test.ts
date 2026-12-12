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

import {expect, test} from 'vite-plus/test';
import {normalizeResourceTable} from '../../src/resources/model/resourceTable';
import type {SystemColumn, SystemTable} from '../../src/resources/model';

test('an existing backend department-name column retains its label and is not duplicated', () => {
  const column: SystemColumn = {
    name: 'dept_name',
    json_name: 'deptName',
    label: 'Backend Department Label',
    type: 'string',
    kind: 'string',
    required: false,
    primary: false
  };
  const table: SystemTable = {
    resource: 'user',
    table_name: 'sys_user',
    label: 'Backend Users',
    primary_key: ['user_id'],
    columns: [{ ...column, name: 'user_id', json_name: 'userId', label: 'ID', primary: true }, column]
  };
  const result = normalizeResourceTable(table, {
    idField: 'userId',
    label: 'Users',
    virtualColumns: [{ ...column, label: 'Translated Department' }]
  });
  expect(result.columns.filter((item) => item.json_name === 'deptName')).toEqual([column]);
  expect(result.primary_key).toEqual(['userId']);
  expect(result.columns[0].primary).toBe(true);
});

test('resource metadata resolves label keys at read time through the supplied locale', () => {
  const table: SystemTable = {
    resource: 'fixture',
    table_name: 'fixture',
    label: 'fixture.title',
    primary_key: ['id'],
    columns: [{ name: 'id', json_name: 'id', label: 'fixture.fields.id', type: 'int64', kind: 'number', required: true, primary: true }]
  };
  const words: Record<string, string> = { 'fixture.title': 'Records', 'fixture.fields.id': 'Record ID' };
  const result = normalizeResourceTable(table, { idField: 'id', label: table.label, virtualColumns: [], translate: (key) => words[key] ?? key });
  expect(result.label).toBe('Records');
  expect(result.columns[0]?.label).toBe('Record ID');
  expect(table.columns[0]?.label).toBe('fixture.fields.id');
});
