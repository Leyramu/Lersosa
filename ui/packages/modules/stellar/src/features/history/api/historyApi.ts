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

import { HistoryApi1QueryDocument } from './__generated__/historyApi.stellar_candidate.graphql';
import { normalizeRowsPage } from '@lersosa/platform-http';
import { toApiRecord } from '@lersosa/platform-http/resource-records';
import { getWebRequest } from '@lersosa/platform-web-runtime';
import { createResourceReader } from '@lersosa/platform-http/resource-graphql';

const post = <T>(url: string, body: unknown): Promise<T> => getWebRequest().post(url, body);
const spec = {
  'idField': 'historyId',
  'endpoint': '/stellar/candidate/graphql',
  'detail': null,
  'page': 'stellarHistories',
  'selection': 'id statusId userId userName action beforeData afterData remark createTime',
  'args': {
    'page': 'Int!',
    'pageSize': 'Int!',
    'statusId': 'ID',
    'action': 'String'
  },
  'inputType': '',
  'inputFields': {},
  'save': null,
  'modify': null,
  'remove': null,
  'maxPageSize': 100
};
const reader = createResourceReader({ ...spec, detail: spec.detail ?? '' }, post, { page: HistoryApi1QueryDocument });
export const historyApi = { page: reader.page };

export async function readHistory(params: Record<string, string | number | undefined>) {
  return normalizeRowsPage(await historyApi.page(toApiRecord(params, { ids: ['historyId', 'statusId', 'userId', 'tenantId', 'createDept'] })));
}

/* GraphQL /stellar/candidate/graphql
query HistoryApi1Query($page: Int!, $pageSize: Int!, $statusId: ID, $action: String) {
  stellarHistories(
    page: $page
    pageSize: $pageSize
    statusId: $statusId
    action: $action
  ) {
    rows {
      id
      statusId
      userId
      userName
      action
      beforeData
      afterData
      remark
      createTime
    }
    total
  }
}
*/
