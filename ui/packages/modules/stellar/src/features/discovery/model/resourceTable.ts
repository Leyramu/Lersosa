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
  'resource': 'discovery',
  'table_name': 'stellar_discovery',
  'label': 'stellar.discovery',
  'primary_key': ['discoveryId'],
  'columns': [
    {
      'name': 'discovery_id',
      'json_name': 'discoveryId',
      'label': 'stellar.discoveryId',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': true,
      'defaultHidden': true
    },
    {
      'name': 'status_id',
      'json_name': 'statusId',
      'label': 'stellar.statusId',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'type_id',
      'json_name': 'typeId',
      'label': 'stellar.type',
      'type': 'int64',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'name',
      'json_name': 'name',
      'label': 'stellar.formalName',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'provisional_name',
      'json_name': 'provisionalName',
      'label': 'stellar.provisionalName',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'period',
      'json_name': 'period',
      'label': 'common.period',
      'type': 'double',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'dispersion_measure',
      'json_name': 'dispersionMeasure',
      'label': 'stellar.dispersionMeasure',
      'type': 'double',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'ra_deg',
      'json_name': 'raDeg',
      'label': 'stellar.raDeg',
      'type': 'double',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'dec_deg',
      'json_name': 'decDeg',
      'label': 'stellar.decDeg',
      'type': 'double',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'galactic_longitude',
      'json_name': 'galacticLongitude',
      'label': 'stellar.galacticLongitude',
      'type': 'double',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'galactic_latitude',
      'json_name': 'galacticLatitude',
      'label': 'stellar.galacticLatitude',
      'type': 'double',
      'kind': 'number',
      'required': false,
      'primary': false,
      'defaultHidden': false
    },
    {
      'name': 'discovery_status',
      'json_name': 'discoveryStatus',
      'label': 'stellar.discoveryStatus',
      'type': 'varchar',
      'kind': 'string',
      'required': false,
      'primary': false,
      'dict_type': 'stellar_discovery_status',
      'defaultHidden': false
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
    },
    {
      'name': 'update_time',
      'json_name': 'updateTime',
      'label': 'stellar.updateTime',
      'type': 'timestamp',
      'kind': 'time',
      'required': false,
      'primary': false,
      'defaultHidden': false
    }
  ]
};
