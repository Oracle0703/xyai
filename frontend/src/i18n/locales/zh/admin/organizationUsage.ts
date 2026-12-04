export default {
  organizationUsage: {
    title: '组织用量报表',
    description: '按报表周期查看组织与人员维度的请求、Token 和实际成本。',
    filters: {
      title: '报表筛选',
      monthly: '月报',
      weekly: '周报',
      custom: '自定义',
      month: '月份',
      weekAnchor: '所在周',
      startDate: '开始日期',
      endDate: '结束日期',
      organization: '组织',
      email: '邮箱',
      emailPlaceholder: '搜索用户邮箱'
    },
    actions: {
      query: '查询',
      reset: '重置',
      retry: '重试',
      export: '导出 XLSX',
      exporting: '导出中...',
      applyFiltersBeforeExport: '请先查询筛选条件后再导出。'
    },
    overview: { title: '用量概览' },
    externalSites: {
      synced: '外站 {site} 已汇总至 {date}（T+1）',
      stale: '外站 {site} 汇总延迟或失败，仅至 {date}',
      never: '外站 {site} 尚未汇总成功',
      staleHint: '外站汇总延迟或失败，当前报表可能缺少外站最新日期数据。'
    },
    trend: {
      title: '用量趋势',
      granularity: '趋势粒度',
      day: '按日',
      week: '按周',
      month: '按月',
      loadFailed: '用量趋势加载失败。',
      retry: '重试',
      asOf: '数据截至 {value}',
      partialHint: '不完整周期'
    },
    organizationSummary: { title: '组织汇总' },
    people: {
      title: '人员汇总',
      total: '共 {count} 人',
      pageSize: '每页',
      screenshot: '截图',
      capturing: '截图中...',
      screenshotHint: '下载当前页全部行和列的表格图片',
      screenshotSuccess: '当前页人员汇总截图已下载。',
      screenshotFailed: '截图失败，请重试。'
    },
    organizations: {
      all: '全部组织',
      other: '其他'
    },
    metrics: {
      activeUsers: '成员人数',
      usedUsers: '活跃人数',
      activeRate: '活跃率',
      registeredUsersHelp: '当前范围内启用且未删除的成员数，包含零用量成员。',
      activeUsersHelp: '所选周期及平台范围内至少有一条用量记录的成员数。',
      requests: '请求数',
      inputTokens: '输入 Token',
      outputTokens: '输出 Token',
      cacheCreationTokens: '缓存创建 Token',
      cacheReadTokens: '缓存读取 Token',
      cacheTokens: '缓存 Token',
      totalTokens: '总 Token',
      totalTokensHelp: '所选报表周期内消耗的输入、输出和缓存 Token 总量。',
      actualCost: '实际成本',
      inputOutputRatio: '输入输出比',
      tokenShare: 'Token 占比'
    },
    columns: {
      rank: '排名',
      organization: '组织',
      email: '邮箱',
      peakDay: '个人日峰值',
      peakWeek: '个人周峰值',
      peakMonth: '个人月峰值'
    },
    champions: {
      title: '团队用量冠军',
      day: '单日冠军',
      week: '单周冠军',
      month: '单月冠军'
    },
    common: {
      noData: '无数据',
      partial: '不完整周期',
      tokens: 'Token'
    },
    validation: {
      required: '请选择开始和结束日期。',
      invalidDate: '请输入有效的日期范围。',
      startAfterEnd: '开始日期不能晚于结束日期。',
      rangeTooLong: '自定义日期范围不能超过 366 天。'
    },
    feedback: {
      loadFailed: '组织用量报表加载失败。',
      exportPreparing: '正在准备报表数据...',
      generatingWorkbook: '正在生成工作簿...',
      exportSuccess: '组织用量报表已导出。',
      exportCanceled: '已取消导出。',
      exportTooLarge: '报表超过客户端 100,000 行导出上限。',
      exportFailed: '组织用量报表导出失败。'
    }
  }
}
