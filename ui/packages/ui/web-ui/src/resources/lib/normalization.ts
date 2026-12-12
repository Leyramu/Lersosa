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

export type JsonObject = Record<string, unknown>;
type UnknownRecord = Record<string, unknown>;
export function findCollectionPayload(payload: unknown): UnknownRecord {
  let current = toRecord(payload);
  for (let depth = 0; depth < 4; depth += 1) {
    if (Array.isArray(current.rows)) {
      return current;
    }
    const next = toRecord(current.data);
    if (Object.keys(next).length === 0) {
      return current;
    }
    current = next;
  }
  return current;
}

export function unwrapRecord(payload: unknown, keys: string[]): UnknownRecord {
  let current = toRecord(payload);
  for (let depth = 0; depth < 4; depth += 1) {
    const nestedKey = keys.find((key) => isRecord(current[key]));
    if (nestedKey) {
      return toRecord(current[nestedKey]);
    }
    if (!isRecord(current.data)) {
      return current;
    }
    current = toRecord(current.data);
  }
  return current;
}

export function sanitizeMetadata(value: unknown, excludedKeys: readonly string[]): JsonObject {
  const metadata = { ...toRecord(value) };
  for (const key of excludedKeys) delete metadata[key];
  return metadata;
}

export function read(source: UnknownRecord, ...keys: string[]): unknown {
  for (const key of keys) {
    if (source[key] !== undefined && source[key] !== null) {
      return source[key];
    }
  }
  return undefined;
}

export function toRecord(value: unknown): UnknownRecord {
  return isRecord(value) ? value : {};
}

export function isRecord(value: unknown): value is UnknownRecord {
  return Boolean(value) && typeof value === 'object' && !Array.isArray(value);
}

export function toArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

export function toText(value: unknown): string {
  return typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint' ? String(value) : '';
}

export function toOptionalText(value: unknown): string | undefined {
  const text = toText(value).trim();
  return text || undefined;
}

export function toNumber(value: unknown, fallback = 0): number {
  const numberValue = typeof value === 'number' ? value : Number(value);
  return Number.isFinite(numberValue) ? numberValue : fallback;
}

export function toIdentity(value: unknown): string | number {
  if (typeof value === 'string') return value.trim() || 0;
  return toNumber(value);
}
export function toOptionalIdentity(value: unknown): string | number | undefined {
  const id = toIdentity(value);
  return id === 0 || id === '0' ? undefined : id;
}

export function parseJsonObject(value: string | undefined, invalidMessage: string): JsonObject {
  const text = value?.trim();
  if (!text) return {};
  const parsed: unknown = JSON.parse(text);
  if (!isRecord(parsed)) throw new Error(invalidMessage);
  return parsed;
}
