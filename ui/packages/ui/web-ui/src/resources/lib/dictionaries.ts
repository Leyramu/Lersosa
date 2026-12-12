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

import type { SystemColumn, SystemDictionaryMap, SystemDictOption } from '../model';
import { toStringValue } from './fields';
import { apiField, isSortColumn } from './tables';

export function findDictionaryOption(options: SystemDictOption[] | undefined, value: unknown): SystemDictOption | undefined {
  const normalized = toStringValue(value).trim().toLowerCase();
  if (!normalized) {
    return undefined;
  }
  return (options ?? []).find((option) => option.value.trim().toLowerCase() === normalized);
}

export function getDictTypeForColumn(column: SystemColumn): string {
  return column.dict_type || (column.kind === 'bool' ? 'sys_yes_no' : '');
}

export function buildDictionaryDefaults(columns: SystemColumn[], dictionaries: SystemDictionaryMap): Record<string, string> {
  return Object.fromEntries(
    columns.flatMap((column) => {
      if (apiField(column) === 'isEnable' && column.kind === 'bool') return [['isEnable', 'true']];
      if (isSortColumn(column)) return [[apiField(column), '1']];
      const option = dictionaries[getDictTypeForColumn(column)]?.find((item) => item.isDefault);
      return option ? [[apiField(column), option.value]] : [];
    })
  );
}

export function dictionaryTagColor(option: Pick<SystemDictOption, 'listClass'>): string | undefined {
  const value = option.listClass;
  return value ? (({ primary: 'blue', danger: 'error', info: 'default' } as Record<string, string>)[value] ?? value) : undefined;
}

export function resolveColumnDictLabel(column: SystemColumn, value: string, dicts: SystemDictionaryMap): string {
  const dictType = getDictTypeForColumn(column);
  if (!dictType) {
    return '';
  }
  return resolveDictLabelFromTypes([dictType], value, dicts);
}

function resolveDictLabelFromTypes(dictTypes: string[], value: string, dicts: SystemDictionaryMap): string {
  const values = value
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean);
  if (values.length === 0 || dictTypes.length === 0) {
    return '';
  }

  let resolvedCount = 0;
  const labels = values.map((item) => {
    for (const dictType of dictTypes) {
      const found = findDictionaryOption(dicts[dictType], item);
      if (found) {
        resolvedCount++;
        return found.label;
      }
    }
    return item;
  });

  return resolvedCount > 0 ? labels.join('、') : '';
}
