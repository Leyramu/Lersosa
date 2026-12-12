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

import {useResourceCatalog} from '@lersosa/web-ui/catalog-management';
import type {ResourceCatalogBindings} from '@lersosa/web-ui/model';
import {apiField, recordId, sortByFields} from '@lersosa/web-ui/lib';
import { table } from '../model/resourceTable';
import { discoveryDefinition } from '../model/resourceDefinition';
import { modifyDiscovery, readDiscovery } from '../api/discoveryApi';

const bindings: ResourceCatalogBindings = {
  resource: 'discovery',
  table: {
    ...table,
    columns: sortByFields(
      table.columns.filter((column) => !discoveryDefinition.hiddenColumns.has(apiField(column))),
      discoveryDefinition.tableFields
    )
  },
  queryFields: discoveryDefinition.queryFields,
  readonlyFields: discoveryDefinition.readonlyFields,
  read: readDiscovery,
  modify: modifyDiscovery
};
export function useDiscoveryManagement() {
  const state = useResourceCatalog({
    ...bindings,
    modify: (id, payload) => {
      const row = state.rows.find((entry) => entry.discoveryId === String(id));
      if (typeof row?.statusId !== 'string' || !row.statusId) throw new Error('Discovery parent status is missing');
      return modifyDiscovery(row.statusId, payload);
    }
  });
  const table = state.currentTable;
  const selectedRow =
    state.selectedRowKeys.length === 1 && table ? state.rows.find((row) => recordId(table, row) === String(state.selectedRowKeys[0])) : undefined;
  return { ...state, selectedRow };
}
