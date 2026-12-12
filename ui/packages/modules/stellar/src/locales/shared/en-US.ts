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

const locale = {
  'common': {
    'noise': 'Noise',
    'markType': 'Mark Type',
    'typeUnchanged': 'Type Unchanged',
    'stage': 'Stage',
    'stellarDetail': 'Stellar Detail',
    'candidate': 'Candidate',
    'score': 'Score',
    'period': 'Period',
    'dispersion': 'Dispersion'
  },
  'stellar': {
    'surveyName': 'Survey Name',
    'ossId': 'OSS ID',
    'score': 'Score',
    'info': 'Stellar Info',
    'status': 'Stellar Status',
    'type': 'Stellar Type',
    'review': 'Manual Review',
    'known': 'Known Object',
    'match': 'Match Candidate',
    'infoId': 'Info ID',
    'infoName': 'Stellar Name',
    'period': 'Period',
    'dispersionMeasure': 'Dispersion Measure',
    'raDeg': 'RA (deg)',
    'decDeg': 'Dec (deg)',
    'galacticLongitude': 'Galactic Longitude',
    'galacticLatitude': 'Galactic Latitude',
    'createTime': 'Create Time',
    'statusId': 'Status ID',
    'typeId': 'Type ID',
    'reviewStatus': 'Review Status',
    'currentStage': 'Current Stage',
    'isEnable': 'Enabled',
    'remark': 'Remark',
    'description': 'Description',
    'reviewId': 'Review ID',
    'reviewerId': 'Reviewer ID',
    'reviewerName': 'Reviewer',
    'beforeTypeId': 'Before Type',
    'afterTypeId': 'After Type',
    'beforeReviewStatus': 'Before Status',
    'afterReviewStatus': 'After Status',
    'reviewResult': 'Review Result',
    'reviewComment': 'Review Comment',
    'reviewTime': 'Review Time',
    'sourceCatalog': 'Source Catalog',
    'matchId': 'Match ID',
    'isSelected': 'Is Selected',
    'selectedBy': 'Selected By',
    'selectedTime': 'Selected Time',
    'discoveryId': 'Discovery ID',
    'confirmedBy': 'Confirmed By',
    'confirmedTime': 'Confirmed Time',
    'operationSuccess': 'Operation successful',
    'selectToDelete': 'Please select data to delete',
    'confirmDelete': 'Confirm Delete',
    'confirmDeleteContent': 'Are you sure to delete {{count}} selected items?',
    'ok': 'OK',
    'cancel': 'Cancel',
    'deleteSuccess': 'Deleted successfully'
  },
  'stellarResource': {
    'add': 'Add',
    'edit': 'Edit',
    'delete': 'Delete',
    'addTitle': 'Add {{title}}',
    'editTitle': 'Edit {{title}}',
    'inputNumber': 'Please enter number',
    'inputPlaceholder': 'Please enter {{label}}'
  }
} as const;
export default locale;
