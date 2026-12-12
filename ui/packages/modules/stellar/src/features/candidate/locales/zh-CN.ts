const locale = {
  'stellar': {
    'candidate': {
      'image': '星体图片',
      'noImage': '无图片',
      'namePlaceholder': '请输入星体名称',
      'confirmDeleteContent': '是否删除选中的 {{count}} 条星体数据？',
      'total': '共 {{count}} 条',
      'editTitle': '修改星体数据',
      'createTitle': '新增星体数据',
      'selectImage': '选择图片',
      'reviewStatus': {
        'pending': '待筛选',
        'reviewing': '筛选中',
        'needFollowUp': '待匹配',
        'confirmedKnown': '已知星体',
        'confirmedNew': '新发现',
        'rejected': '已拒绝'
      },
      'stage': {
        'screening': '初筛',
        'manualReview': '人工筛查',
        'catalogMatch': '星表匹配',
        'finalReview': '最终核验',
        'archived': '归档'
      },
      'filterTitle': '星体筛选',
      'selectReviewType': '请选择要筛查为的星体类型',
      'candidateReview': '候选筛查',
      'reviewTitle': '星体筛查',
      'noiseReview': '噪声复查',
      'noiseTitle': '噪声筛查',
      'matchGenerated': '已生成匹配候选',
      'matchNotFound': '未找到高相似候选，已按新发现推进',
      'matchAction': '匹配',
      'matchTitle': '星体匹配',
      'matchHint': '仅展示待匹配的数据，匹配时按星体类型查询已知星表。',
      'sourceObject': '来源对象',
      'verifyComplete': '核验完成',
      'confirmKnown': '确认为已知星体？',
      'known': '已知',
      'confirmNew': '确认为新发现？',
      'newDiscovery': '新发现',
      'confirmReject': '驳回该样本？',
      'reject': '驳回',
      'verifyTitle': '星体核验',
      'verifyHint': '仅展示已完成星表匹配的数据，核验完成后自动归档。',
      'resourceNotConfigured': '未配置 Stellar 资源接口: {{resource}}',
      'uploadImageRequired': '请上传星体图片',
      'matchScore': '匹配分数',
      'angularDistance': '角距离',
      'periodDiff': '周期差',
      'dmDiff': '色散差',
      'marked': '已标记'
    }
  }
} as const;
export default locale;
