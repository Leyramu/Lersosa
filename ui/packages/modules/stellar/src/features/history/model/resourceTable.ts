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

import type {SystemTable} from '@lersosa/web-ui/model';

export const table: SystemTable = {
  'resource': 'history',
  'table_name': 'stellar_history',
  'label': 'stellar.history',
  'primary_key': ['historyId'],
  'columns': [
    {
      'name': 'history_id',
      'json_name': 'historyId',
      'label': 'stellar.historyId',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': true,
      'defaultHidden': true
    },
    {
      'name': 'status_id',
      'json_name': 'statusId',
      'label': 'common.candidate',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'user_id',
      'json_name': 'userId',
      'label': 'stellar.userId',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'user_name',
      'json_name': 'userName',
      'label': 'stellar.userName',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'action',
      'json_name': 'action',
      'label': 'stellar.action',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'before_data',
      'json_name': 'beforeData',
      'label': 'stellar.beforeData',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'defaultHidden': true
    },
    {
      'name': 'after_data',
      'json_name': 'afterData',
      'label': 'stellar.afterData',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'defaultHidden': true
    },
    {
      'name': 'remark',
      'json_name': 'remark',
      'label': 'stellar.remark',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'create_time',
      'json_name': 'createTime',
      'label': 'stellar.createTime',
      'type': 'timestamp',
      'kind': 'time',
      'required': false,
      'primary': false,
      'defaultHidden': false
    }
  ]
};
