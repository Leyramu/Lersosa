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

export function stableDataTableRowKey(row: Record<string, unknown>, primaryFields: string[]): string {
  for (const field of [...primaryFields, 'id']) {
    const value = readFieldValue(row, field);
    if (hasKeyValue(value)) {
      return String(value);
    }
  }

  const candidate = Object.entries(row).find(([key, value]) => {
    return /(^id$|(?:Id|_id)$|(?:Code|_code)$)/i.test(key) && hasKeyValue(value);
  });
  if (candidate) {
    return String(candidate[1]);
  }

  return `row:${stableRowFingerprint(row)}`;
}

function readFieldValue(row: Record<string, unknown>, field: string): unknown {
  const direct = row[field];
  if (hasKeyValue(direct)) {
    return direct;
  }
  return row[toSnakeCase(field)];
}

function toSnakeCase(value: string): string {
  return value.replace(/([a-z0-9])([A-Z])/g, '$1_$2').toLowerCase();
}

function hasKeyValue(value: unknown): value is string | number | boolean | bigint {
  return (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint') && value !== '';
}

function stableRowFingerprint(row: Record<string, unknown>): string {
  return Object.entries(row)
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([key, value]) => `${key}:${stableValue(value)}`)
    .join('|');
}

function stableValue(value: unknown): string {
  if (value === null) {
    return 'null';
  }
  if (Array.isArray(value)) {
    return `[${value.map(stableValue).join(',')}]`;
  }
  if (typeof value === 'object') {
    return `{${stableRowFingerprint(value as Record<string, unknown>)}}`;
  }
  if (typeof value === 'function') return `function:${Function.prototype.toString.call(value)}`;
  if (typeof value === 'symbol') return `symbol:${value.toString()}`;
  if (value === undefined) return 'undefined:undefined';
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint') {
    return `${typeof value}:${String(value)}`;
  }
  return '';
}
