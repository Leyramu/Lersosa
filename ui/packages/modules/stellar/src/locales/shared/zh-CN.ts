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
    'noise': '噪声',
    'markType': '标记类型',
    'typeUnchanged': '类型不变',
    'stage': '阶段',
    'stellarDetail': '星体详细信息',
    'candidate': '候选',
    'score': '得分',
    'period': '周期',
    'dispersion': '色散量'
  },
  'stellar': {
    'surveyName': '巡天名称',
    'ossId': '文件编号',
    'score': '评分',
    'info': '星体信息',
    'status': '星体状态',
    'type': '星体类型',
    'review': '人工审核',
    'known': '已知星体',
    'match': '匹配候选',
    'infoId': '星体编号',
    'infoName': '星体名称',
    'period': '周期',
    'dispersionMeasure': '色散量',
    'raDeg': '赤经',
    'decDeg': '赤纬',
    'galacticLongitude': '银经',
    'galacticLatitude': '银纬',
    'createTime': '创建时间',
    'statusId': '状态编号',
    'typeId': '星体类型',
    'reviewStatus': '审核状态',
    'currentStage': '当前阶段',
    'isEnable': '是否启用',
    'remark': '备注',
    'description': '描述',
    'reviewId': '审核编号',
    'reviewerId': '审核人编号',
    'reviewerName': '审核人',
    'beforeTypeId': '原类型',
    'afterTypeId': '新类型',
    'beforeReviewStatus': '原状态',
    'afterReviewStatus': '新状态',
    'reviewResult': '审核结果',
    'reviewComment': '审核意见',
    'reviewTime': '审核时间',
    'sourceCatalog': '来源星表',
    'matchId': '匹配编号',
    'isSelected': '已选择',
    'selectedBy': '选择人',
    'selectedTime': '选择时间',
    'discoveryId': '发现编号',
    'confirmedBy': '确认人',
    'confirmedTime': '确认时间',
    'operationSuccess': '操作成功',
    'selectToDelete': '请选择要删除的数据',
    'confirmDelete': '确认删除',
    'confirmDeleteContent': '是否确认删除选中的 {{count}} 条数据？',
    'ok': '确定',
    'cancel': '取消',
    'deleteSuccess': '删除成功'
  },
  'stellarResource': {
    'add': '新增',
    'edit': '修改',
    'delete': '删除',
    'addTitle': '新增{{title}}',
    'editTitle': '修改{{title}}',
    'inputNumber': '请输入数字',
    'inputPlaceholder': '请输入{{label}}'
  }
} as const;
export default locale;
