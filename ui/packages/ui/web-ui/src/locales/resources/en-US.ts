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
  'services': {
    'system': {
      'emptyMetadata': 'System field metadata is empty',
      'loadMetadataFailed': 'Failed to load system table metadata',
      'loadDictionariesFailed': 'Failed to load system dictionaries',
      'loadResourceFailed': 'Failed to load system resource'
    }
  },
  'system': {
    'validation': {
      'required': '{{field}} is required',
      'positiveSort': '{{field}} must be a positive integer'
    },
    'role': {
      'expandCollapse': 'Expand/Collapse'
    },
    'confirm': {
      'delete': 'Are you sure to delete the selected data?',
      'deleteSuccess': 'Deleted successfully',
      'deleteFailed': 'Delete failed',
      'actionSuccess': 'Operation successful',
      'selectToDelete': 'Please select the {{resource}} to delete',
      'confirmAction': 'Confirm Action',
      'confirmDelete': 'Confirm Delete',
      'cancel': 'Cancel',
      'deleteError': 'Delete failed',
      'templateDeveloping': 'Template download is under development',
      'selectToDeleteMsg': 'Please select the {{resource}} to delete',
      'confirmDeleteMsg': 'Are you sure to delete {{resource}} with ID "{{ids}}"?',
      'confirmDisable': 'Are you sure to disable "{{name}}"?',
      'confirmEnable': 'Are you sure to enable "{{name}}"?'
    }
  },
  'components': {
    'searchField': {
      'selectPlaceholder': 'Select {{label}}',
      'inputPlaceholder': 'Enter {{label}}'
    },
    'dataPager': {
      'total': 'Total {{total}} items'
    },
    'dataTable': {
      'operation': 'Actions',
      'edit': 'Edit',
      'addChild': 'Add Child',
      'sync': 'Sync',
      'delete': 'Delete',
      'resetPassword': 'Reset Password',
      'authRole': 'Assign Role',
      'showHideColumns': 'Show/Hide Columns'
    },
    'deptTree': {
      'placeholder': 'Enter department name'
    },
    'formDrawer': {
      'createRecord': 'Create Record',
      'editRecord': 'Edit Record',
      'cancel': 'Cancel',
      'save': 'Save'
    },
    'richTextEditor': {
      'bold': 'Bold',
      'italic': 'Italic',
      'unorderedList': 'Bullet List',
      'orderedList': 'Numbered List',
      'placeholder': 'Enter content',
      'ariaLabel': 'Rich text content'
    }
  }
} as const;
export default locale;
