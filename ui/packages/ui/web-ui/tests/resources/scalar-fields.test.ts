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

import { expect, test } from 'vite-plus/test';
import {
    findSelectedSystemRow,
    keyText,
    resolveControlValue,
    toStringValue,
    toText
} from '../../src/resources/lib/fields';
import {parseJsonObject} from '../../src/resources/lib/normalization';
import {stableDataTableRowKey} from '../../src/resources/model/dataTableRowKey';
import {DATE_DISPLAY_FORMAT, formatDateTime, TIME_DISPLAY_FORMAT} from '../../src/resources/lib/dateTime';

test('scalar fields retain exact identifiers and primitive display values', () => {
  expect(keyText('9223372036854775807')).toBe('9223372036854775807');
  expect(keyText(9223372036854775807n)).toBe('9223372036854775807');
  expect(keyText(0)).toBe('0');
  expect(keyText(false)).toBe('false');
});

test('display fields preserve primitive lists while keys remain scalar', () => {
  expect(toText(['operator', 0, null, false])).toBe('operator,0,,false');
  expect(keyText(['operator'])).toBe('');
});

test('objects and collections cannot become scalar labels or identifiers', () => {
  for (const value of [{ id: '42' }, ['42'], null, undefined]) {
    expect(keyText(value)).toBe('');
    expect(toStringValue(value, 'fallback')).toBe('fallback');
  }
  const row = { id: { value: '42' }, name: 'Alice' };
  expect(findSelectedSystemRow([row], 'id', '[object Object]')).toBeUndefined();
  expect(stableDataTableRowKey(row, ['id'])).not.toBe('[object Object]');
});

test('dictionary controls match canonical option values without replacing unknown values', () => {
  const options = [{ value: 'show' }, { value: 'hide' }];
  expect(resolveControlValue('HIDE', options)).toBe('hide');
  expect(resolveControlValue('unknown', options)).toBe('unknown');
  expect(resolveControlValue('', options)).toBe('show');
  expect(resolveControlValue(undefined, [])).toBe('');
});

test('JSON object input preserves nested values and rejects non-object metadata', () => {
  expect(parseJsonObject(undefined, 'Invalid metadata')).toEqual({});
  expect(parseJsonObject(' ', 'Invalid metadata')).toEqual({});
  expect(parseJsonObject('{"id":"9223372036854775807","nested":{"enabled":false}}', 'Invalid metadata')).toEqual({
    id: '9223372036854775807',
    nested: { enabled: false }
  });
  for (const value of ['null', '[]', 'true', '1', '"text"']) expect(() => parseJsonObject(value, 'Invalid metadata')).toThrow('Invalid metadata');
  expect(() => parseJsonObject('{', 'Invalid metadata')).toThrow(SyntaxError);
});

test('control defaults prefer the database flag to dictionary ordering', () => {
  expect(resolveControlValue('', [{ value: 'disabled' }, { value: 'normal', isDefault: true }])).toBe('normal');
});

test('date display converts offsets to local time while transport retains the original instant', () => {
  const value = '2026-10-29T01:02:03.123456789Z';
  const local = new Date(value);
  const pad = (part: number) => String(part).padStart(2, '0');
  const date = `${local.getFullYear()}-${pad(local.getMonth() + 1)}-${pad(local.getDate())}`;
  const time = `${pad(local.getHours())}:${pad(local.getMinutes())}`;
  expect(formatDateTime(value)).toBe(`${date} ${time}:${pad(local.getSeconds())}`);
  expect(formatDateTime('2026-10-29T09:02:03.123456789+08:00')).toBe(formatDateTime(value));
  expect(formatDateTime(value, DATE_DISPLAY_FORMAT)).toBe(date);
  expect(formatDateTime(value, TIME_DISPLAY_FORMAT)).toBe(time);
});

test('empty or invalid date displays never fall back to the current time', () => {
  for (const value of [undefined, null, '', '  ', 'not-a-date', 0, {}, false]) expect(formatDateTime(value)).toBe('-');
  expect(formatDateTime('2026-10-29', DATE_DISPLAY_FORMAT)).toBe('2026-10-29');
});
