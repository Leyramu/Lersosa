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
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import {stableDataTableRowKey} from '../../src/resources/model/dataTableRowKey';

const dataTableSource = readFileSync(resolve(import.meta.dirname, '../../src/components/DataTable.tsx'), 'utf8');

describe('data table row keys', () => {
  test('prefers metadata primary columns over unrelated foreign keys', () => {
    expect(dataTableSource).toContain('const primaryRowKeyFields = useMemo');
    expect(dataTableSource).toContain('primaryFields');
    expect(dataTableSource).not.toContain('resourceRowKeyFields');
    expect(dataTableSource).toContain('stableDataTableRowKey(row, primaryRowKeyFields)');
    expect(dataTableSource).toContain('rowKey={resolveRowKey}');
  });

  test('resolves snake case identifiers used by protobuf JSON responses', () => {
    expect(stableDataTableRowKey({ tenant_id: 'tenant-1', user_id: '42' }, ['userId'])).toBe('42');
    expect(stableDataTableRowKey({ role_code: 'operator' }, [])).toBe('operator');
  });

  test('accepts an owner identifier that the table mechanism has never registered', () => {
    expect(stableDataTableRowKey({ userId: 'foreign-user', sample_key: 'owner-key' }, ['sampleKey'])).toBe('owner-key');
  });

  test('returns the same fallback key for the same row content', () => {
    const row = { display_name: 'Alice', status: 'normal' };
    expect(stableDataTableRowKey(row, [])).toBe(stableDataTableRowKey(row, []));
    expect(stableDataTableRowKey({ ...row }, [])).toBe(stableDataTableRowKey(row, []));
  });
});
