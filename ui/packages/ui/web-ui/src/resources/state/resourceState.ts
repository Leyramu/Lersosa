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

import { createAsyncThunk, createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { SystemResourcePageState } from '../model/resourceBindings';
type PageParams = { page?: number; pageSize: number; filters?: Record<string, string> };
type StateOptions<TContext extends object> = {
  scope: string;
  readRows(
    params: Record<string, string | number>,
    currentState?: SystemResourcePageState & Partial<NoInfer<TContext>>
  ): Promise<{ rows: Record<string, unknown>[]; total: number } & Partial<NoInfer<TContext>>>;
  translate(key: string): string;
};

// The feature owns the scope and reader; this mechanism has no resource registry.
export function createResourceState<TContext extends object = {}>(options: StateOptions<TContext>) {
  const initialState: SystemResourcePageState = { rows: [], total: 0, page: 1, pageSize: 10, filters: {}, loading: false, error: null };
  const loadRows = createAsyncThunk<
    { rows: Record<string, unknown>[]; total: number; page: number; pageSize: number; filters: Record<string, string> } & Partial<TContext>,
    PageParams,
    { state: Record<string, SystemResourcePageState & Partial<TContext>>; rejectValue: string }
  >(options.scope + '/loadRows', async (params, { getState, rejectWithValue }) => {
    const current = getState()[options.scope];
    const page = params.page ?? current?.page ?? 1,
      filters = params.filters ?? current?.filters ?? {};
    try {
      const result = await options.readRows({ page, pageSize: params.pageSize, ...filters }, current);
      return { ...result, page, pageSize: params.pageSize, filters };
    } catch (error) {
      return rejectWithValue(error instanceof Error && error.message ? error.message : options.translate('services.system.loadResourceFailed'));
    }
  });
  const slice = createSlice({
    name: options.scope,
    initialState,
    reducers: {
      replacePage(
        state,
        action: PayloadAction<
          { rows: Record<string, unknown>[]; total: number; page: number; pageSize: number; filters: Record<string, string> } & Partial<TContext>
        >
      ) {
        Object.assign(state, action.payload, { loading: false, error: null, activeRequestId: undefined });
      },
      setPage(state, action: PayloadAction<{ page: number; pageSize: number }>) {
        state.page = action.payload.page;
        state.pageSize = action.payload.pageSize;
      },
      setFilters(state, action: PayloadAction<{ filters: Record<string, string>; pageSize: number }>) {
        state.filters = action.payload.filters;
        state.pageSize = action.payload.pageSize;
        state.page = 1;
      },
      resetFilters(state, action: PayloadAction<{ pageSize: number }>) {
        state.filters = {};
        state.pageSize = action.payload.pageSize;
        state.page = 1;
      },
      setTargetId(state, action: PayloadAction<string>) {
        state.targetId = action.payload;
      }
    },
    extraReducers: (builder) => {
      builder
        .addCase(loadRows.pending, (state, action) => {
          state.activeRequestId = action.meta.requestId;
          state.loading = true;
          state.error = null;
        })
        .addCase(loadRows.fulfilled, (state, action) => {
          if (state.activeRequestId !== action.meta.requestId) return;
          Object.assign(state, action.payload, { loading: false, activeRequestId: undefined });
        })
        .addCase(loadRows.rejected, (state, action) => {
          if (state.activeRequestId !== action.meta.requestId) return;
          state.activeRequestId = undefined;
          state.loading = false;
          state.error = action.payload ?? options.translate('services.system.loadResourceFailed');
        });
    }
  });
  return { ...slice.actions, loadRows, reducer: slice.reducer };
}
