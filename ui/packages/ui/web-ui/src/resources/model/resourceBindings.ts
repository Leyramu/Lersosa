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

import type {SystemDictionaryMap} from '@lersosa/platform-web-runtime/dictionaries';
import type {SystemTable} from './table';

export interface SystemResourcePageState {
  rows: Record<string, unknown>[];
  total: number;
  page: number;
  pageSize: number;
  filters: Record<string, string>;
  loading: boolean;
  error: string | null;
  activeRequestId?: string;
  // Row id of the resource an auxiliary page (e.g. authorization) operates on.
  targetId?: string;
}

export type ResourceManagementBindings = {
  tables: SystemTable[];
  table: SystemTable | undefined;
  state: SystemResourcePageState;
  dictionaries: SystemDictionaryMap;
  loadRows(this: void, params: { page: number; pageSize: number; filters: Record<string, string> }): Promise<void>;
  setPage(this: void, page: number): void;
  setFilters(this: void, filters: Record<string, string>): void;
  resetFilters(this: void): void;
  save(this: void, payload: Record<string, unknown>): Promise<unknown>;
    importBatch?(this: void, rows: Pick<ResourceImportRow, 'row' | 'payload'>[], file?: File): Promise<ResourceImportResult[]>;
  modify(this: void, id: string, payload: Record<string, unknown>): Promise<unknown>;
  remove(this: void, ids: string[]): Promise<unknown>;
};

export type ResourceDisplayDefinition = {
  tableFields: string[];
  queryFields: string[];
  nameFields: string[];
  labelKey: string;
  extraSubmitFields: string[];
  hiddenColumns: Set<string>;
  readonlyFields: Set<string>;
  importRules?: ResourceImportRules;
};

export type ResourceImportRules = {
    fields?: string[];
    sensitiveFields?: string[];
    arrayFields?: string[];
  uniqueFields?: string[];
    uniqueKeys?: string[][];
  defaults?: Record<string, string>;
  validate?: (payload: Record<string, unknown>) => string[];
};

export type ResourceImportResult = {
    row: number;
    status: 'success' | 'failed' | 'skipped';
    code?: string;
};

export type ResourceImportRow = {
  row: number;
  payload: Record<string, unknown>;
  errors: string[];
  status: 'pending' | 'success' | 'failed' | 'skipped';
  message?: string;
};

export type ResourceCatalogPage = { rows: Record<string, unknown>[]; total: number };
export type ResourceCatalogBindings = {
  resource: string;
  table: SystemTable;
  queryFields: readonly string[];
  readonlyFields: ReadonlySet<string>;
  read(params: Record<string, unknown>): Promise<ResourceCatalogPage>;
  save?(this: void, payload: Record<string, unknown>): Promise<Record<string, unknown>>;
    importFile?(this: void, file: File): Promise<void>;
    importRules?: ResourceImportRules;
  modify?(this: void, id: string | number, payload: Record<string, unknown>): Promise<Record<string, unknown>>;
  remove?(this: void, id: string | number): Promise<void>;
};
