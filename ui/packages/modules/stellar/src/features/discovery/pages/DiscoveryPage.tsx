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

import {FormDrawer} from '@lersosa/web-ui/form-drawer';
import {DataTable} from '@lersosa/web-ui/data-table';
import {DataPager} from '@lersosa/web-ui/data-pager';
import {SearchPanel} from '@lersosa/web-ui/search-panel';
import {Toolbar} from '@lersosa/web-ui/toolbar';
import {SchemaForm} from '@lersosa/web-ui/schema-form';
import {apiField} from '@lersosa/web-ui/lib';
import { useLocale } from '@lersosa/platform-web-runtime';
import { useDiscoveryManagement } from '../hooks/useDiscoveryManagement';
const DiscoveryPage = () => {
  const { t } = useLocale();
  const {
    tableColumns,
    queryColumns,
    formColumns,
    rows,
    total,
    page,
    pageCount,
    filters,
    loading,
    saving,
    drawerOpen,
    mode,
    form,
    selectedRowKeys,
    selectedRow,
    searchVisible,
    setSearchVisible,
    setFilters,
    setPage,
    setDrawerOpen,
    setForm,
    loadRows,
    resetFilters,
    handleSelectionChange,
    openCreate,
    openEdit,
    submit,
    remove
  } = useDiscoveryManagement();
  return (
    <div className="admin-page flex flex-col">
      <div className={`search-panel-wrapper ${searchVisible ? 'search-panel-visible' : 'search-panel-hidden'}`}>
        <SearchPanel
          columns={queryColumns}
          filters={filters}
          loading={loading}
          onChange={setFilters}
          onSearch={() => void loadRows()}
          onReset={resetFilters}
          showCreateTime={false}
        />
      </div>
      <div className="admin-card flex min-h-0 flex-1 flex-col overflow-hidden">
        <Toolbar
          visible={{ create: false, edit: true, remove: false }}
          onCreate={openCreate}
          onEdit={() => selectedRow && openEdit(selectedRow)}
          onRemove={() => void remove()}
          onRefresh={() => void loadRows()}
          onToggleSearch={() => setSearchVisible(!searchVisible)}
          loading={loading}
          canEdit={Boolean(selectedRow)}
          canRemove={selectedRowKeys.length > 0}
        />
        <DataTable
          resource="discovery"
          columns={tableColumns}
          rows={rows}
          loading={loading}
          onEdit={openEdit}
          rowSelection={{ selectedRowKeys, onChange: handleSelectionChange }}
        />
        <DataPager total={total} page={page} pageCount={pageCount} onPageChange={setPage} />
      </div>
      <FormDrawer
        title={t(mode === 'create' ? 'stellarResource.addTitle' : 'stellarResource.editTitle', { title: t('stellar.discovery') })}
        open={drawerOpen}
        width={720}
        onClose={() => setDrawerOpen(false)}
        onSubmit={() => void submit()}
        saving={saving}
        mode={mode}
      >
        <SchemaForm
          columns={formColumns}
          form={form}
          mode={mode}
          onChange={setForm}
          defaultSpan={12}
          fieldOverrides={Object.fromEntries(
            formColumns.filter((column) => column.type === 'int64').map((column) => [apiField(column), { widget: 'input' as const }])
          )}
        />
      </FormDrawer>
    </div>
  );
};
export default DiscoveryPage;
