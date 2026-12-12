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

export function toCamel(value: string): string {
  return value.replace(/_([a-z])/g, (_, char: string) => char.toUpperCase());
}

export function toSnake(value: string): string {
  return value.replace(/[A-Z]/g, (char) => `_${char.toLowerCase()}`);
}

export function keyText(value: unknown): string {
  if (value === undefined || value === null) {
    return '';
  }
  return typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint' ? String(value) : '';
}

export function toText(value: unknown): string {
  return Array.isArray(value) ? value.map(toText).join(',') : keyText(value);
}

export function readSystemField(row: Record<string, unknown>, field: string | { json_name?: string; name: string }): unknown {
  if (typeof field === 'string') {
    return row[field] ?? row[toSnake(field)] ?? row[toCamel(field)];
  }
  const key = toCamel(field.json_name || field.name);
  return row[key] ?? (field.json_name ? row[field.json_name] : undefined) ?? row[field.name];
}

export const rowValue = readSystemField;

export function findSelectedSystemRow<T extends Record<string, unknown>>(
  rows: T[],
  idField: string,
  selectedId: string | number | undefined
): T | undefined {
  if (selectedId === undefined) return undefined;
  return rows.find((row) => {
    const id = rowValue(row, idField);
    return id !== undefined && id !== null && keyText(id) === String(selectedId);
  });
}

export function readValue(source: Record<string, unknown> | null | undefined, ...keys: string[]): unknown {
  if (!source) {
    return undefined;
  }
  for (const key of keys) {
    const value = source[key];
    if (value !== undefined && value !== null && value !== '') {
      return value;
    }
  }
  return undefined;
}

export function toStringValue(value: unknown, fallback = ''): string {
  if (value === undefined || value === null) {
    return fallback;
  }
  return typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint' ? String(value) : fallback;
}

export function resolveControlValue(current: unknown, options: { value: string; isDefault?: boolean }[]): string {
  const text = toText(current).trim();
  if (!text) {
    return options.find((option) => option.isDefault)?.value ?? options[0]?.value ?? '';
  }
  return options.find((option) => option.value.toLowerCase() === text.toLowerCase())?.value ?? text;
}
