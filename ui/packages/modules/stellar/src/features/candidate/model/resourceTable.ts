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
  resource: 'candidate',
  table_name: 'stellar_candidate',
  label: 'stellar.info',
  primary_key: ['id'],
  columns: [
    {
      name: 'id',
      json_name: 'id',
      label: 'stellar.infoId',
      type: 'int64',
      kind: 'number',
      required: false,
      primary: true
    },
    {
      name: 'url',
      json_name: 'url',
      label: 'stellar.candidate.image',
      type: 'varchar',
      kind: 'string',
      required: false,
      primary: false
    },
    {
      name: 'name',
      json_name: 'name',
      label: 'stellar.infoName',
      type: 'varchar',
      kind: 'string',
      required: false,
      primary: false
    },
    {
      name: 'typeId',
      json_name: 'typeId',
      label: 'stellar.typeId',
      type: 'int64',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'typeName',
      json_name: 'typeName',
      label: 'stellar.type',
      type: 'varchar',
      kind: 'string',
      required: false,
      primary: false
    },
    {
      name: 'score',
      json_name: 'score',
      label: 'stellar.score',
      type: 'float',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'reviewStatus',
      json_name: 'reviewStatus',
      label: 'stellar.reviewStatus',
      type: 'varchar',
      kind: 'string',
      required: false,
      dict_type: 'stellar_review_status',
      primary: false
    },
    {
      name: 'currentStage',
      json_name: 'currentStage',
      label: 'stellar.currentStage',
      type: 'varchar',
      kind: 'string',
      required: false,
      dict_type: 'stellar_current_stage',
      primary: false
    },
    {
      name: 'period',
      json_name: 'period',
      label: 'common.period',
      type: 'float',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'dispersionMeasure',
      json_name: 'dispersionMeasure',
      label: 'stellar.dispersionMeasure',
      type: 'float',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'raDeg',
      json_name: 'raDeg',
      label: 'stellar.raDeg',
      type: 'float',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'decDeg',
      json_name: 'decDeg',
      label: 'stellar.decDeg',
      type: 'float',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'galacticLongitude',
      json_name: 'galacticLongitude',
      label: 'stellar.galacticLongitude',
      type: 'float',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'galacticLatitude',
      json_name: 'galacticLatitude',
      label: 'stellar.galacticLatitude',
      type: 'float',
      kind: 'number',
      required: false,
      primary: false
    },
    {
      name: 'surveyName',
      json_name: 'surveyName',
      label: 'stellar.surveyName',
      type: 'varchar',
      kind: 'string',
      required: false,
      primary: false
    },
    {
      name: 'createTime',
      json_name: 'createTime',
      label: 'stellar.createTime',
      type: 'timestamp',
      kind: 'time',
      required: false,
      primary: false
    }
  ]
};

export const matchTable: SystemTable = {
  resource: 'candidate-matches',
  table_name: 'stellar_candidate_match',
  label: 'stellar.candidate.matchTitle',
  primary_key: ['matchId'],
  columns: (
    [
      { name: 'knownName', label: 'stellar.known', kind: 'string' },
      { name: 'sourceCatalog', label: 'stellar.sourceCatalog', kind: 'string' },
      { name: 'sourceObjectId', label: 'stellar.candidate.sourceObject', kind: 'string' },
      { name: 'matchScore', label: 'stellar.candidate.matchScore', kind: 'number' },
      { name: 'angularDistance', label: 'stellar.candidate.angularDistance', kind: 'number' },
      { name: 'periodDiff', label: 'stellar.candidate.periodDiff', kind: 'number' },
      { name: 'dmDiff', label: 'stellar.candidate.dmDiff', kind: 'number' }
    ] as const
  ).map((column) => ({ ...column, json_name: column.name, type: column.kind === 'number' ? 'float' : 'varchar', required: false, primary: false }))
};
