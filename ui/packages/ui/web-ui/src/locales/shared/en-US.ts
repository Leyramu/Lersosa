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

export default {
  'systemIcons': {
    'home': 'Home',
    'dashboard': 'Dashboard',
    'setting': 'Setting',
    'user': 'User',
    'team': 'Team',
    'menu': 'Menu',
    'file': 'File',
    'fileText': 'File Text',
    'app': 'App',
    'safety': 'Safety',
    'bank': 'Bank',
    'database': 'Database',
    'message': 'Message',
    'cloudServer': 'Cloud Server',
    'inbox': 'Inbox',
    'branches': 'Branches',
    'node': 'Node',
    'play': 'Play',
    'schedule': 'Schedule',
    'form': 'Form',
    'code': 'Code',
    'fileSearch': 'File Search',
    'hdd': 'HDD',
    'login': 'Login',
    'robot': 'Robot',
    'tool': 'Tool',
    'desktop': 'Desktop',
    'chart': 'Chart',
    'monitor': 'Monitor',
    'link': 'Link',
    'control': 'Control',
    'profile': 'Profile',
    'star': 'Star',
    'read': 'Read',
    'upload': 'Upload',
    'api': 'API',
    'check': 'Check',
    'deployment': 'Deployment',
    'cluster': 'Cluster',
    'key': 'Key',
    'bug': 'Bug',
    'sync': 'Sync'
  },
  'system': {
    'confirm': {
      'ok': 'OK',
      'modifySuccess': 'Modified successfully',
      'modifyError': 'Modify failed',
      'userIdMissing': 'User ID is missing',
      'resetPassword': 'Reset Password',
      'inputPassword': 'Please enter password'
    }
  },
    'common': {
        'loading': 'Loading...',
        'noData': 'No Data',
        'enabled': 'Enabled',
        'disabled': 'Disabled',
        'success': 'Success',
        'failed': 'Failed',
        'add': 'Add',
        'edit': 'Edit',
        'delete': 'Delete',
        'preview': 'Preview',
        'generate': 'Generate',
        'sync': 'Sync',
        'refresh': 'Refresh',
        'retry': 'Retry',
        'refreshCache': 'Refresh Cache',
        'fold': 'Fold',
        'unfold': 'Unfold',
        'previous': 'Previous',
        'next': 'Next',
        'detail': 'Detail',
        'status': 'Status',
        'type': 'Type',
        'createTime': 'Create Time',
        'operation': 'Operation',
        'userName': 'Username',
        'message': 'Message',
        'content': 'Content',
        'remark': 'Remark',
        'isDefault': 'Is Default',
        'region': 'Region',
        'mainCategory': 'Main Category',
        'themeSettings': 'Theme Settings',
        'darkSidebar': 'Dark Sidebar',
        'lightSidebar': 'Light Sidebar',
        'themeColor': 'Theme Color',
        'darkMode': 'Dark Mode',
        'text': 'Text',
        'file': 'File',
        'url': 'URL',
        'apiData': 'API Data',
        'clear': 'Clear',
        'confirm': 'Confirm',
        'cancel': 'Cancel',
        'save': 'Save',
        'search': 'Search',
        'filter': 'Filters',
        'loadMore': 'Load more',
        'downloadTemplate': 'Download template',
        'reset': 'Reset',
        'export': 'Export',
        'import': 'Import',
        'importTemplate': 'Download Template',
        'more': 'More',
        'back': 'Back',
        'submit': 'Submit',
        'close': 'Close',
        'yes': 'Yes',
        'no': 'No',
        'selectAll': 'Select All',
        'select': 'Please select',
        'deselect': 'Deselect',
        'root': 'Top level',
        'warning': 'Warning',
        'error': 'Error',
        'info': 'Info',
        'operationFailed': 'Operation failed, please try again later'
    },
    'components': {
        'importDialog': {
            'instructions': 'Use the downloaded Excel template. Keep the headers and enter records from row 2. Maximum 500 rows and 5 MB per file. Only new records are created; existing records are never overwritten.',
            'selectFile': 'Select Excel file',
            'row': 'Excel row',
            'result': 'Validation and import result',
            'preview': '{{count}} rows, {{invalid}} with validation errors',
            'summary': '{{success}} succeeded, {{failed}} failed, {{skipped}} not processed',
            'pending': 'Pending',
            'success': 'Imported',
            'failed': 'Import failed. Check this record.',
            'invalid': 'Invalid',
            'skipped': 'Not processed',
            'conflict': 'Existing or related data conflicts. Nothing was overwritten.',
            'interrupted': 'This import did not complete. Check the recorded results before retrying.',
            'fixErrors': 'Correct all invalid rows before importing.',
            'invalidValue': 'Invalid {{field}} value or format. Check dictionary choices and store long IDs as text.',
            'invalidRow': 'Invalid record format.',
            'duplicate': 'Duplicate {{field}} in this file.',
            'templateMismatch': 'Headers do not match. Use the template downloaded from this page.',
            'empty': 'No records to import. Start entering data on row 2.',
            'tooManyRows': 'Import no more than {{max}} rows at a time.',
            'fileFormat': 'Select an .xlsx file no larger than 5 MB.',
            'readFailed': 'Cannot read this Excel file. Use the downloaded template and save it as .xlsx.',
            'downloadFailed': 'Template download failed. Try again.',
            'refreshFailed': 'Import results are preserved, but the list could not be refreshed. Refresh it manually.'
        },
        'loadingOverlay': {
            'loading': 'Loading',
            'loadingResources': 'Loading resources...',
            'ready': 'Ready'
        }
    }
};
