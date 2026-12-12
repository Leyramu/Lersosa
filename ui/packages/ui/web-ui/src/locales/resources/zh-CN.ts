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
      'emptyMetadata': '系统字段元数据为空',
      'loadMetadataFailed': '加载系统表元数据失败',
      'loadDictionariesFailed': '加载系统字典失败',
      'loadResourceFailed': '加载系统资源失败'
    }
  },
  'system': {
    'validation': {
      'required': '{{field}}为必填字段',
      'positiveSort': '{{field}}必须是大于0的整数'
    },
    'role': {
      'expandCollapse': '展开/折叠'
    },
    'confirm': {
      'delete': '确认要删除选中的数据吗？',
      'deleteSuccess': '删除成功',
      'deleteFailed': '删除失败',
      'actionSuccess': '操作成功',
      'selectToDelete': '请选择要删除的{{resource}}',
      'confirmAction': '确认操作',
      'confirmDelete': '确认删除',
      'cancel': '取消',
      'deleteError': '删除失败',
      'templateDeveloping': '模板下载开发中',
      'selectToDeleteMsg': '请选择要删除的{{resource}}',
      'confirmDeleteMsg': '是否确认删除{{resource}}编号为"{{ids}}"的数据项？',
      'confirmDisable': '确认要停用"{{name}}"吗？',
      'confirmEnable': '确认要启用"{{name}}"吗？'
    }
  },
  'components': {
    'searchField': {
      'selectPlaceholder': '请选择{{label}}',
      'inputPlaceholder': '请输入{{label}}'
    },
    'dataPager': {
      'total': '共 {{total}} 条'
    },
    'dataTable': {
      'operation': '操作',
      'edit': '修改',
      'addChild': '新增下级',
      'sync': '同步',
      'delete': '删除',
      'resetPassword': '重置密码',
      'authRole': '分配角色',
      'showHideColumns': '显示/隐藏列'
    },
    'deptTree': {
      'placeholder': '请输入部门名称'
    },
    'formDrawer': {
      'createRecord': '新增记录',
      'editRecord': '修改记录',
      'cancel': '取消',
      'save': '保存'
    },
    'richTextEditor': {
      'bold': '加粗',
      'italic': '斜体',
      'unorderedList': '无序列表',
      'orderedList': '有序列表',
      'placeholder': '请输入内容',
      'ariaLabel': '富文本内容'
    }
  }
} as const;
export default locale;
