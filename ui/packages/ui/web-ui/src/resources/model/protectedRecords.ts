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

export type BuiltinRecordPolicy = { isBuiltin: (row: Record<string, unknown>) => boolean; reason: () => string };
export type BuiltinAction = 'edit' | 'remove' | 'status';

export function markBuiltinRecord<T extends Record<string, unknown>>(policy: BuiltinRecordPolicy, row: T): T {
    if (!isBuiltinRecord(policy, row)) {
        return row;
    }
    return {
        ...row,
        __builtin: true,
        __builtinReason: builtinReason(policy)
    };
}

export function isBuiltinRecord(policy: BuiltinRecordPolicy, row: Record<string, unknown> | null | undefined): boolean {
    if (!row) {
        return false;
    }
    return policy.isBuiltin(row);
}

export function isBuiltinMutationForbidden(
    policy: BuiltinRecordPolicy,
    row: Record<string, unknown> | null | undefined,
    action: BuiltinAction
): boolean {
    if (!isBuiltinRecord(policy, row)) {
        return false;
    }
    return action === 'edit' || action === 'remove' || action === 'status';
}

export function builtinReason(policy: BuiltinRecordPolicy): string {
    return policy.reason();
}

export function containsBuiltinRecord(
    policy: BuiltinRecordPolicy,
    rows: Record<string, unknown>[],
    ids: (string | number)[],
    idFields: string[]
): boolean {
    const selected = new Set(ids.map(String));
    return rows.some((row) => selected.has(firstText(row, idFields)) && isBuiltinRecord(policy, row));
}

function firstText(row: Record<string, unknown>, fields: string[]): string {
    for (const field of fields) {
        const value = text(row[field]);
        if (value) {
            return value;
        }
    }
    return '';
}

function text(value: unknown): string {
    if (value === null || value === undefined) {
        return '';
    }
    return typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint'
        ? String(value).trim()
        : '';
}
