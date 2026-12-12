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

import {describe, expect, test} from 'vite-plus/test';
import {findSelectedSystemRow} from '../../src/resources/lib/fields';
import {containsBuiltinRecord, isBuiltinMutationForbidden, markBuiltinRecord} from '../../src/resources/model';

describe('selected system row', () => {
  test('matches snake_case protobuf IDs without losing Snowflake precision', () => {
    const row = { package_id: '315428890103255282', package_name: 'Basic' };
    expect(findSelectedSystemRow([row], 'packageId', '315428890103255282')).toBe(row);
  });

  test('does not return an empty form row when the selected ID is stale', () => {
    expect(findSelectedSystemRow([{ config_id: '1' }], 'configId', '2')).toBeUndefined();
  });
});

test('record protection consumes independent caller policies', () => {
  const first = { isBuiltin: (row: Record<string, unknown>) => row.id === 'a', reason: () => 'first' };
  const second = { isBuiltin: (row: Record<string, unknown>) => row.id === 'b', reason: () => 'second' };
  expect(markBuiltinRecord(first, { id: 'a' })).toEqual({ id: 'a', __builtin: true, __builtinReason: 'first' });
  expect(markBuiltinRecord(second, { id: 'a' })).toEqual({ id: 'a' });
  expect(isBuiltinMutationForbidden(first, null, 'remove')).toBe(false);
  expect(containsBuiltinRecord(first, [{ id: 'a' }], ['a'], ['id'])).toBe(true);
});
