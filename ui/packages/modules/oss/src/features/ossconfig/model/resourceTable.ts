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
  'resource': 'ossconfig',
  'table_name': 'sys_oss_config',
  'label': 'ossconfig.title',
  'primary_key': ['oss_config_id'],
  'columns': [
    {
      'name': 'oss_config_id',
      'json_name': 'oss_config_id',
      'label': 'ossconfig.ossConfigId',
      'type': 'int64',
      'kind': 'number',
      'required': true,
      'primary': true
    },
    {
      'name': 'config_key',
      'json_name': 'config_key',
      'label': 'ossconfig.configKey',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'access_key',
      'json_name': 'access_key',
      'label': 'ossconfig.accessKey',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'secret_key',
      'json_name': 'secret_key',
      'label': 'ossconfig.secretKey',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'bucket_name',
      'json_name': 'bucket_name',
      'label': 'ossconfig.bucketName',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'prefix',
      'json_name': 'prefix',
      'label': 'ossconfig.prefix',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false
    },
    {
      'name': 'endpoint',
      'json_name': 'endpoint',
      'label': 'ossconfig.endpoint',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'domain',
      'json_name': 'domain',
      'label': 'ossconfig.domain',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false
    },
    {
      'name': 'region',
      'json_name': 'region',
      'label': 'ossconfig.region',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false
    },
    {
      'name': 'access_policy',
      'json_name': 'access_policy',
      'label': 'ossconfig.accessPolicy',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false,
      'dict_type': 'sys_oss_access_policy'
    },
    {
      'name': 'is_https',
      'json_name': 'is_https',
      'label': 'ossconfig.isHttps',
      'type': 'bool',
      'kind': 'bool',
      'required': true,
      'primary': false
    },
    {
      'name': 'is_default',
      'json_name': 'is_default',
      'label': 'ossconfig.isDefault',
      'type': 'bool',
      'kind': 'bool',
      'required': true,
      'primary': false
    },
    {
      'name': 'is_enable',
      'json_name': 'is_enable',
      'label': 'ossconfig.isEnable',
      'type': 'bool',
      'kind': 'bool',
      'required': false,
      'primary': false
    },
    {
      'name': 'service',
      'json_name': 'service',
      'label': 'ossconfig.service',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false,
      'dict_type': 'sys_oss_service'
    },
    {
      'name': 'ext1',
      'json_name': 'ext1',
      'label': 'ossconfig.ext1',
      'type': 'varchar',
      'kind': 'string',
      'required': true,
      'primary': false
    },
    {
      'name': 'create_dept',
      'json_name': 'create_dept',
      'label': 'ossconfig.createDept',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false
    },
    {
      'name': 'create_by',
      'json_name': 'create_by',
      'label': 'ossconfig.createBy',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false
    },
    {
      'name': 'create_time',
      'json_name': 'create_time',
      'label': 'ossconfig.createTime',
      'type': 'time.Time',
      'kind': 'time',
      'required': true,
      'primary': false
    },
    {
      'name': 'update_by',
      'json_name': 'update_by',
      'label': 'ossconfig.updateBy',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false
    },
    {
      'name': 'update_time',
      'json_name': 'update_time',
      'label': 'ossconfig.updateTime',
      'type': 'time.Time',
      'kind': 'time',
      'required': true,
      'primary': false
    },
    {
      'name': 'remark',
      'json_name': 'remark',
      'label': 'ossconfig.remark',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false
    }
  ]
};
export function getOssConfigTable(translate = translateWebRuntime) {
  return normalizeResourceTable(table, { idField: 'ossConfigId', label: table.label, translate, virtualColumns: [] });
}
