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

import { translateWebRuntime } from '@lersosa/platform-web-runtime';
import type {SystemTable} from '@lersosa/web-ui/model';
import {normalizeResourceTable} from '@lersosa/web-ui/resource-table';

const table: SystemTable = {
  'resource': 'oss',
  'table_name': 'sys_oss',
  'label': 'oss.title',
  'primary_key': ['oss_id'],
  'columns': [
    {
      'name': 'oss_id',
      'json_name': 'oss_id',
      'label': 'oss.ossId',
      'type': 'int64',
      'kind': 'number',
      'required': true,
      'primary': true
    },
    {
      'name': 'object_key',
      'json_name': 'object_key',
      'label': 'oss.objectKey',
      'type': 'string',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'file_name',
      'json_name': 'file_name',
      'label': 'oss.fileName',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'original_name',
      'json_name': 'original_name',
      'label': 'oss.originalName',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'file_suffix',
      'json_name': 'file_suffix',
      'label': 'oss.fileSuffix',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'url',
      'json_name': 'url',
      'label': 'oss.url',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'file_size',
      'json_name': 'file_size',
      'label': 'oss.fileSize',
      'type': 'int64',
      'kind': 'number',
      'required': true,
      'primary': false
    },
    {
      'name': 'content_type',
      'json_name': 'content_type',
      'label': 'oss.contentType',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false
    },
    {
      'name': 'is_enable',
      'json_name': 'is_enable',
      'label': 'oss.isEnable',
      'type': 'bool',
      'kind': 'bool',
      'required': false,
      'primary': false
    },
    {
      'name': 'service',
      'json_name': 'service',
      'label': 'oss.service',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false,
      'dict_type': 'sys_oss_service'
    },
    {
      'name': 'ext1',
      'json_name': 'ext1',
      'label': 'oss.ext1',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'create_dept',
      'json_name': 'create_dept',
      'label': 'oss.createDept',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false
    },
    {
      'name': 'create_by',
      'json_name': 'create_by',
      'label': 'oss.createBy',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false
    },
    {
      'name': 'create_time',
      'json_name': 'create_time',
      'label': 'oss.createTime',
      'type': 'time.Time',
      'kind': 'time',
      'required': true,
      'primary': false
    },
    {
      'name': 'update_by',
      'json_name': 'update_by',
      'label': 'oss.updateBy',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false
    },
    {
      'name': 'update_time',
      'json_name': 'update_time',
      'label': 'oss.updateTime',
      'type': 'time.Time',
      'kind': 'time',
      'required': true,
      'primary': false
    }
  ]
};
export function getOssTable(translate = translateWebRuntime) {
  return normalizeResourceTable(table, { idField: 'ossId', label: table.label, translate, virtualColumns: [] });
}
