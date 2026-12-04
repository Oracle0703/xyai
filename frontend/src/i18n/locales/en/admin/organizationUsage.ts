export default {
  organizationUsage: {
    title: 'Organization Usage Report',
    description: 'Review organization and user usage over a selected reporting period.',
    filters: {
      title: 'Report filters',
      monthly: 'Monthly',
      weekly: 'Weekly',
      custom: 'Custom',
      month: 'Month',
      weekAnchor: 'Week containing',
      startDate: 'Start date',
      endDate: 'End date',
      organization: 'Organization',
      email: 'Email',
      emailPlaceholder: 'Search user email'
    },
    actions: {
      query: 'Query',
      reset: 'Reset',
      retry: 'Retry',
      export: 'Export XLSX',
      exporting: 'Exporting...',
      applyFiltersBeforeExport: 'Apply the filters before exporting.'
    },
    overview: { title: 'Overview' },
    externalSites: {
      synced: 'Site {site} merged through {date} (T+1)',
      stale: 'Site {site} sync delayed or failed, merged through {date} only',
      never: 'Site {site} has not been merged yet',
      staleHint: 'The sync of this site is delayed or failed. The report may lack its most recent days.'
    },
    trend: {
      title: 'Usage trend',
      granularity: 'Trend granularity',
      day: 'Day',
      week: 'Week',
      month: 'Month',
      loadFailed: 'Failed to load the usage trend.',
      retry: 'Retry',
      asOf: 'Data as of {value}',
      partialHint: 'Partial period'
    },
    organizationSummary: { title: 'Organization summary' },
    people: {
      title: 'People summary',
      total: '{count} users',
      pageSize: 'Rows',
      screenshot: 'Screenshot',
      capturing: 'Capturing...',
      screenshotHint: 'Download a table image with all rows and columns on the current page',
      screenshotSuccess: 'Current page people summary image downloaded.',
      screenshotFailed: 'Screenshot failed. Please try again.'
    },
    organizations: {
      all: 'All organizations',
      other: 'Other'
    },
    metrics: {
      activeUsers: 'Members',
      usedUsers: 'Active users',
      activeRate: 'Active rate',
      registeredUsersHelp: 'Currently enabled, non-deleted members in the selected scope, including members with no usage.',
      activeUsersHelp: 'Members with at least one usage record in the selected period and platform.',
      requests: 'Requests',
      inputTokens: 'Input tokens',
      outputTokens: 'Output tokens',
      cacheCreationTokens: 'Cache creation tokens',
      cacheReadTokens: 'Cache read tokens',
      cacheTokens: 'Cache tokens',
      totalTokens: 'Total tokens',
      totalTokensHelp: 'All input, output and cache tokens consumed in the selected report period.',
      actualCost: 'Actual cost',
      inputOutputRatio: 'Input/output ratio',
      tokenShare: 'Token share'
    },
    columns: {
      rank: 'Rank',
      organization: 'Organization',
      email: 'Email',
      peakDay: 'Peak day',
      peakWeek: 'Peak week',
      peakMonth: 'Peak month'
    },
    champions: {
      title: 'Team usage champions',
      day: 'Top day',
      week: 'Top week',
      month: 'Top month'
    },
    common: {
      noData: 'No data',
      partial: 'Partial',
      tokens: 'tokens'
    },
    validation: {
      required: 'Select both a start and end date.',
      invalidDate: 'Enter a valid date range.',
      startAfterEnd: 'Start date cannot be after end date.',
      rangeTooLong: 'Custom date range cannot exceed 366 days.'
    },
    feedback: {
      loadFailed: 'Failed to load the organization usage report.',
      exportPreparing: 'Preparing report data...',
      generatingWorkbook: 'Generating workbook...',
      exportSuccess: 'Organization usage report exported.',
      exportCanceled: 'Export canceled.',
      exportTooLarge: 'The report exceeds the 100,000-row client export limit.',
      exportFailed: 'Failed to export the organization usage report.'
    }
  }
}
