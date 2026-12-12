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
    'home': '首页',
    'dashboard': '仪表盘',
    'setting': '设置',
    'user': '用户',
    'team': '团队',
    'menu': '菜单',
    'file': '文件',
    'fileText': '文件文本',
    'app': '应用',
    'safety': '安全',
    'bank': '银行',
    'database': '数据库',
    'message': '消息',
    'cloudServer': '云服务器',
    'inbox': '收件箱',
    'branches': '分支',
    'node': '节点',
    'play': '播放',
    'schedule': '日程',
    'form': '表单',
    'code': '代码',
    'fileSearch': '文件搜索',
    'hdd': '硬盘',
    'login': '登录',
    'robot': '机器人',
    'tool': '工具',
    'desktop': '桌面',
    'chart': '图表',
    'monitor': '监控',
    'link': '链接',
    'control': '控制',
    'profile': '资料',
    'star': '星标',
    'read': '阅读',
    'upload': '上传',
    'api': '接口',
    'check': '完成',
    'deployment': '部署',
    'cluster': '集群',
    'key': '密钥',
    'bug': '调试',
    'sync': '同步'
  },
  'system': {
    'confirm': {
      'ok': '确定',
      'modifySuccess': '修改成功',
      'modifyError': '修改失败',
      'userIdMissing': '用户 ID 缺失',
      'resetPassword': '重置密码',
      'inputPassword': '请输入密码'
    }
  },
    'common': {
        'loading': '加载中...',
        'noData': '暂无数据',
        'enabled': '正常',
        'disabled': '停用',
        'success': '成功',
        'failed': '失败',
        'add': '新增',
        'edit': '编辑',
        'delete': '删除',
        'preview': '预览',
        'generate': '生成',
        'sync': '同步',
        'refresh': '刷新',
        'retry': '重试',
        'refreshCache': '刷新缓存',
        'fold': '折叠',
        'unfold': '展开',
        'previous': '上一个',
        'next': '下一个',
        'detail': '详情',
        'status': '状态',
        'type': '类型',
        'createTime': '创建时间',
        'operation': '操作',
        'userName': '用户名称',
        'message': '提示消息',
        'content': '内容',
        'remark': '备注',
        'isDefault': '是否默认',
        'region': '域',
        'mainCategory': '主类目',
        'themeSettings': '主题风格设置',
        'darkSidebar': '深色侧栏',
        'lightSidebar': '浅色侧栏',
        'themeColor': '主题颜色',
        'darkMode': '深色模式',
        'text': '文本',
        'file': '文件',
        'url': '网页地址',
        'apiData': 'API 数据',
        'clear': '清空',
        'confirm': '确认',
        'cancel': '取消',
        'save': '保存',
        'search': '搜索',
        'filter': '筛选',
        'loadMore': '加载更多',
        'downloadTemplate': '下载模板',
        'reset': '重置',
        'export': '导出',
        'import': '导入',
        'importTemplate': '下载模板',
        'more': '更多',
        'back': '返回',
        'submit': '提交',
        'close': '关闭',
        'yes': '是',
        'no': '否',
        'selectAll': '全选',
        'select': '请选择',
        'deselect': '取消选择',
        'root': '顶级',
        'warning': '警告',
        'error': '错误',
        'info': '提示',
        'operationFailed': '操作失败，请稍后重试'
    },
    'components': {
        'importDialog': {
            'instructions': '请使用下载的 Excel 模板，保留表头并从第 2 行填写。每次最多 500 行、文件不超过 5 MB。仅新增，不覆盖已有记录。',
            'selectFile': '选择 Excel 文件',
            'row': 'Excel 行号',
            'result': '校验与导入结果',
            'preview': '共 {{count}} 行，{{invalid}} 行校验未通过',
            'summary': '成功 {{success}} 行，失败 {{failed}} 行，未执行 {{skipped}} 行',
            'pending': '待导入',
            'success': '导入成功',
            'failed': '导入失败，请核对该行数据',
            'invalid': '校验未通过',
            'skipped': '未执行',
            'conflict': '数据已存在或关联冲突，未覆盖已有记录',
            'interrupted': '本次导入未完成，请核对结果后重试',
            'fixErrors': '请修正所有错误行后再导入',
            'invalidValue': '{{field}}的值或格式不正确，请检查字典选项，长 ID 须以文本保存',
            'invalidRow': '数据格式不正确',
            'duplicate': '{{field}}在文件中重复',
            'templateMismatch': '表头与当前模板不符，请使用当前页面下载的模板',
            'empty': '没有可导入的数据，请从第 2 行填写',
            'tooManyRows': '每次最多导入 {{max}} 行',
            'fileFormat': '请选择不超过 5 MB 的 .xlsx 文件',
            'readFailed': '无法读取 Excel 文件，请使用下载的模板并保存为 .xlsx',
            'downloadFailed': '模板下载失败，请重试',
            'refreshFailed': '导入结果已保留，列表刷新失败，请手动刷新'
        },
        'loadingOverlay': {
            'loading': '加载中',
            'loadingResources': '正在加载资源…',
            'ready': '准备就绪'
        }
    }
};
