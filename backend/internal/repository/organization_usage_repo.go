package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type organizationUsageRepository struct {
	db       *sql.DB
	query    organizationUsageExecutor
	scope    *service.DepartmentScope
	scopeIDs []int64
	filters  service.OrganizationUsageDepartmentFilters
	// rollupDisabled forces every range to be aggregated from raw usage_logs.
	rollupDisabled bool
	plan           *organizationUsageRollupPlan
}

func NewOrganizationUsageRepository(db *sql.DB) service.OrganizationUsageRepository {
	return &organizationUsageRepository{db: db}
}

// ProvideOrganizationUsageRepository applies organization_usage.rollup_enabled.
func ProvideOrganizationUsageRepository(db *sql.DB, cfg *config.Config) service.OrganizationUsageRepository {
	return &organizationUsageRepository{db: db, rollupDisabled: cfg != nil && !cfg.OrganizationUsage.RollupEnabled}
}

func (r *organizationUsageRepository) Summary(ctx context.Context, params service.OrganizationUsageSummaryRepositoryParams) (*service.OrganizationUsageSummaryRepositoryResult, error) {
	if service.DepartmentActorID(ctx) > 0 && r.scope == nil {
		return r.scopedSummary(ctx, params)
	}
	orderBy, err := organizationUsageOrderBy(params.SortBy, params.SortOrder)
	if err != nil {
		return nil, err
	}
	r, err = r.withRollupPlan(ctx, params.StartDate, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}

	organizations, err := r.queryOrganizations(ctx, params)
	if err != nil {
		return nil, err
	}
	items, total, champions, err := r.querySummaryItems(ctx, params, orderBy)
	if err != nil {
		return nil, err
	}
	if champions == nil {
		result, err := r.queryChampions(ctx, params)
		if err != nil {
			return nil, err
		}
		champions = &result
	}
	externalSites, err := r.queryExternalSiteStatuses(ctx)
	if err != nil {
		return nil, err
	}

	return &service.OrganizationUsageSummaryRepositoryResult{
		Overview:      organizationUsageOverview(organizations, params.Organization),
		Organizations: organizations,
		Champions:     *champions,
		Items:         items,
		Total:         total,
		ExternalSites: externalSites,
	}, nil
}

func (r *organizationUsageRepository) Periods(ctx context.Context, params service.OrganizationUsagePeriodsRepositoryParams) (*service.OrganizationUsagePeriodsRepositoryResult, error) {
	if service.DepartmentActorID(ctx) > 0 && r.scope == nil {
		return r.scopedPeriods(ctx, params)
	}
	countQuery, err := organizationUsagePeriodsCountQuery(params.Granularity)
	if err != nil {
		return nil, err
	}
	r, err = r.withRollupPlan(ctx, params.StartDate, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	var total int64
	if err := r.queryRow(ctx, countQuery,
		params.StartTime, params.EndTime, organizationUsageSearchPattern(params.Q), params.Organization,
	).Scan(&total); err != nil {
		return nil, fmt.Errorf("count organization usage periods: %w", err)
	}

	query, err := organizationUsagePeriodsQuery(params.Granularity)
	if err != nil {
		return nil, err
	}
	rows, err := r.queryRows(ctx, query,
		params.StartTime, params.EndTime, organizationUsageSearchPattern(params.Q), params.Organization,
		params.StartDate.Format("2006-01-02"), params.EndDate.Format("2006-01-02"), params.PageSize, (params.Page-1)*params.PageSize,
	)
	if err != nil {
		return nil, fmt.Errorf("query organization usage periods: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.OrganizationUsagePeriod, 0)
	for rows.Next() {
		var item service.OrganizationUsagePeriod
		var periodStart, periodEnd sql.NullTime
		var rowTotal int64
		if err := rows.Scan(
			&rowTotal, &periodStart, &periodEnd, &item.Partial, &item.UserID, &item.Email, &item.Organization,
			&item.Requests, &item.InputTokens, &item.OutputTokens, &item.CacheCreationTokens, &item.CacheReadTokens, &item.TotalTokens, &item.ActualCost,
		); err != nil {
			return nil, fmt.Errorf("scan organization usage period: %w", err)
		}
		item.PeriodStart = formatSQLDate(periodStart)
		item.PeriodEnd = formatSQLDate(periodEnd)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization usage periods: %w", err)
	}
	return &service.OrganizationUsagePeriodsRepositoryResult{Items: items, Total: total}, nil
}

func (r *organizationUsageRepository) Trend(ctx context.Context, params service.OrganizationUsageTrendRepositoryParams) (*service.OrganizationUsageTrendRepositoryResult, error) {
	if service.DepartmentActorID(ctx) > 0 && r.scope == nil {
		return r.scopedTrend(ctx, params)
	}
	query, err := organizationUsageTrendQuery(params.Granularity)
	if err != nil {
		return nil, err
	}
	r, err = r.withRollupPlan(ctx, params.StartDate, params.StartTime, params.EndTime)
	if err != nil {
		return nil, err
	}
	rows, err := r.queryRows(ctx, query,
		params.StartTime, params.EndTime, organizationUsageSearchPattern(params.Q), params.Organization,
		params.StartDate.Format("2006-01-02"), params.EndDate.Format("2006-01-02"), params.DataThrough.Format("2006-01-02"),
	)
	if err != nil {
		return nil, fmt.Errorf("query organization usage trend: %w", err)
	}
	defer func() { _ = rows.Close() }()

	// One row per bucket × organization with usage; buckets without usage come back once with a NULL organization.
	organizations := r.trendOrganizations(params.Organization)
	points := make([]service.OrganizationUsageTrendPoint, 0)
	for rows.Next() {
		var row service.OrganizationUsageTrendPoint
		var periodStart, periodEnd sql.NullTime
		var organization sql.NullString
		var metrics service.OrganizationUsageMetrics
		if err := rows.Scan(
			&periodStart, &periodEnd, &row.Partial, &organization,
			&metrics.Requests, &metrics.InputTokens, &metrics.OutputTokens, &metrics.CacheCreationTokens, &metrics.CacheReadTokens, &metrics.TotalTokens, &metrics.ActualCost,
		); err != nil {
			return nil, fmt.Errorf("scan organization usage trend: %w", err)
		}
		row.PeriodStart = formatSQLDate(periodStart)
		row.PeriodEnd = formatSQLDate(periodEnd)
		if len(points) == 0 || points[len(points)-1].PeriodStart != row.PeriodStart {
			row.Organizations = make([]service.OrganizationUsageTrendOrganization, len(organizations))
			for i, org := range organizations {
				row.Organizations[i].Organization = org
			}
			points = append(points, row)
		}
		if !organization.Valid {
			continue
		}
		point := &points[len(points)-1]
		point.Add(metrics)
		found := false
		for i := range point.Organizations {
			if point.Organizations[i].Organization == organization.String {
				point.Organizations[i].Add(metrics)
				found = true
				break
			}
		}
		if !found {
			point.Organizations = append(point.Organizations, service.OrganizationUsageTrendOrganization{Organization: organization.String, OrganizationUsageMetrics: metrics})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization usage trend: %w", err)
	}
	return &service.OrganizationUsageTrendRepositoryResult{Points: points}, nil
}

// trendOrganizations lists the organizations each trend bucket is zero-filled with:
// the caller's visible organizations (canonical order), narrowed by the organization filter.
func (r *organizationUsageRepository) trendOrganizations(selected string) []string {
	candidates := []string{service.OrganizationXunyou, service.OrganizationWsdashi, service.OrganizationOther}
	if r.scope != nil && !r.scope.Unrestricted {
		candidates = r.scope.Organizations
	}
	result := make([]string, 0, len(candidates))
	for _, org := range candidates {
		if selected == "" || selected == service.OrganizationAll || selected == org {
			result = append(result, org)
		}
	}
	return result
}

func (r *organizationUsageRepository) queryOrganizations(ctx context.Context, params service.OrganizationUsageSummaryRepositoryParams) ([]service.OrganizationUsageOrganization, error) {
	rows, err := r.queryRows(ctx, organizationUsageOrganizationsQuery(), params.StartTime, params.EndTime, organizationUsageSearchPattern(params.Q))
	if err != nil {
		return nil, fmt.Errorf("query organization usage organizations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	result := make([]service.OrganizationUsageOrganization, 0, 3)
	for rows.Next() {
		var item service.OrganizationUsageOrganization
		if err := rows.Scan(
			&item.Organization, &item.ActiveUsers, &item.UsedUsers,
			&item.Requests, &item.InputTokens, &item.OutputTokens, &item.CacheCreationTokens, &item.CacheReadTokens, &item.TotalTokens, &item.ActualCost,
		); err != nil {
			return nil, fmt.Errorf("scan organization usage organization: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization usage organizations: %w", err)
	}
	return result, nil
}

func (r *organizationUsageRepository) querySummaryItems(ctx context.Context, params service.OrganizationUsageSummaryRepositoryParams, orderBy string) ([]service.OrganizationUsageSummaryItem, int64, *service.OrganizationUsageChampions, error) {
	var total int64
	if err := r.queryRow(ctx, organizationUsageSummaryItemsCountQuery(), organizationUsageSearchPattern(params.Q), params.Organization).Scan(&total); err != nil {
		return nil, 0, nil, fmt.Errorf("count organization usage summary items: %w", err)
	}
	includeChampions := r.scope != nil
	var champions *service.OrganizationUsageChampions
	if includeChampions && total == 0 {
		return []service.OrganizationUsageSummaryItem{}, 0, &service.OrganizationUsageChampions{}, nil
	}
	rows, err := r.queryRows(ctx, organizationUsageSummaryItemsSQL(orderBy, includeChampions),
		params.StartTime, params.EndTime, organizationUsageSearchPattern(params.Q), params.Organization,
		params.StartDate.Format("2006-01-02"), params.EndDate.Format("2006-01-02"), params.PageSize, (params.Page-1)*params.PageSize,
	)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("query organization usage summary items: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.OrganizationUsageSummaryItem, 0)
	for rows.Next() {
		var item service.OrganizationUsageSummaryItem
		var day, week, month nullableOrganizationUsagePeriod
		var rowTotal int64
		destinations := []any{
			&rowTotal, &item.UserID, &item.Email, &item.Organization,
			&item.Requests, &item.InputTokens, &item.OutputTokens, &item.CacheCreationTokens, &item.CacheReadTokens, &item.TotalTokens, &item.ActualCost,
			&day.start, &day.end, &day.partial, &day.requests, &day.inputTokens, &day.outputTokens, &day.cacheCreationTokens, &day.cacheReadTokens, &day.totalTokens, &day.actualCost,
			&week.start, &week.end, &week.partial, &week.requests, &week.inputTokens, &week.outputTokens, &week.cacheCreationTokens, &week.cacheReadTokens, &week.totalTokens, &week.actualCost,
			&month.start, &month.end, &month.partial, &month.requests, &month.inputTokens, &month.outputTokens, &month.cacheCreationTokens, &month.cacheReadTokens, &month.totalTokens, &month.actualCost,
		}
		var metadata []byte
		if includeChampions {
			destinations = append([]any{&metadata}, destinations...)
		}
		if err := rows.Scan(destinations...); err != nil {
			return nil, 0, nil, fmt.Errorf("scan organization usage summary item: %w", err)
		}
		if includeChampions && champions == nil {
			champions = &service.OrganizationUsageChampions{}
			if err := json.Unmarshal(metadata, champions); err != nil {
				return nil, 0, nil, err
			}
		}
		item.PeakDay = day.period(item.UserID, item.Email, item.Organization)
		item.PeakWeek = week.period(item.UserID, item.Email, item.Organization)
		item.PeakMonth = month.period(item.UserID, item.Email, item.Organization)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, nil, fmt.Errorf("iterate organization usage summary items: %w", err)
	}
	return items, total, champions, nil
}

func (r *organizationUsageRepository) queryChampions(ctx context.Context, params service.OrganizationUsageSummaryRepositoryParams) (service.OrganizationUsageChampions, error) {
	rows, err := r.queryRows(ctx, organizationUsageChampionsQuery(),
		params.StartTime, params.EndTime, organizationUsageSearchPattern(params.Q), params.Organization,
		params.StartDate.Format("2006-01-02"), params.EndDate.Format("2006-01-02"),
	)
	if err != nil {
		return service.OrganizationUsageChampions{}, fmt.Errorf("query organization usage champions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var result service.OrganizationUsageChampions
	for rows.Next() {
		var granularity string
		var period service.OrganizationUsagePeriod
		var start, end sql.NullTime
		if err := rows.Scan(
			&granularity, &start, &end, &period.Partial, &period.UserID, &period.Email, &period.Organization,
			&period.Requests, &period.InputTokens, &period.OutputTokens, &period.CacheCreationTokens, &period.CacheReadTokens, &period.TotalTokens, &period.ActualCost,
		); err != nil {
			return service.OrganizationUsageChampions{}, fmt.Errorf("scan organization usage champion: %w", err)
		}
		period.PeriodStart = formatSQLDate(start)
		period.PeriodEnd = formatSQLDate(end)
		switch granularity {
		case service.OrganizationUsageGranularityDay:
			result.Day = &period
		case service.OrganizationUsageGranularityWeek:
			result.Week = &period
		case service.OrganizationUsageGranularityMonth:
			result.Month = &period
		}
	}
	if err := rows.Err(); err != nil {
		return service.OrganizationUsageChampions{}, fmt.Errorf("iterate organization usage champions: %w", err)
	}
	return result, nil
}

type nullableOrganizationUsagePeriod struct {
	start, end                                        sql.NullTime
	partial                                           sql.NullBool
	requests, inputTokens, outputTokens               sql.NullInt64
	cacheCreationTokens, cacheReadTokens, totalTokens sql.NullInt64
	actualCost                                        sql.NullFloat64
}

func (p nullableOrganizationUsagePeriod) period(userID int64, email, organization string) *service.OrganizationUsagePeriod {
	if !p.start.Valid {
		return nil
	}
	return &service.OrganizationUsagePeriod{
		PeriodStart: formatSQLDate(p.start), PeriodEnd: formatSQLDate(p.end), Partial: p.partial.Bool,
		UserID: userID, Email: email, Organization: organization,
		OrganizationUsageMetrics: service.OrganizationUsageMetrics{
			Requests: p.requests.Int64, InputTokens: p.inputTokens.Int64, OutputTokens: p.outputTokens.Int64,
			CacheCreationTokens: p.cacheCreationTokens.Int64, CacheReadTokens: p.cacheReadTokens.Int64,
			TotalTokens: p.totalTokens.Int64, ActualCost: p.actualCost.Float64,
		},
	}
}

func formatSQLDate(value sql.NullTime) string {
	if !value.Valid {
		return ""
	}
	return value.Time.Format("2006-01-02")
}

func organizationUsageOverview(organizations []service.OrganizationUsageOrganization, selected string) service.OrganizationUsageOverview {
	var result service.OrganizationUsageOverview
	for _, item := range organizations {
		if selected != service.OrganizationAll && item.Organization != selected {
			continue
		}
		result.ActiveUsers += item.ActiveUsers
		result.UsedUsers += item.UsedUsers
		result.Requests += item.Requests
		result.InputTokens += item.InputTokens
		result.OutputTokens += item.OutputTokens
		result.CacheCreationTokens += item.CacheCreationTokens
		result.CacheReadTokens += item.CacheReadTokens
		result.TotalTokens += item.TotalTokens
		result.ActualCost += item.ActualCost
	}
	return result
}

func organizationUsageOrganizationExpression(alias string) string {
	return fmt.Sprintf(`CASE
            WHEN LOWER(SPLIT_PART(%[1]s.email, '@', 2)) = 'xunyou.com' THEN 'xunyou'
            WHEN LOWER(SPLIT_PART(%[1]s.email, '@', 2)) = 'wsdashi.com' THEN 'wsdashi'
            ELSE 'other'
        END`, alias)
}

func organizationUsageActiveUsersCTE() string {
	return fmt.Sprintf(`active_users AS (
    SELECT u.id AS user_id, u.email, %s AS organization
    FROM users u
    WHERE u.deleted_at IS NULL
      AND u.status = 'active'
      /* department_members */
      AND ($3 = '' OR u.email ILIKE $3 ESCAPE E'\\')
)`, organizationUsageOrganizationExpression("u"))
}

// organizationUsagePlatformExpr is the report platform of a usage_days row d joined to groups g
// and accounts a. An external site row carries the platform its site computed; a local row
// derives it from the group and account. Every platform filter and breakdown must use it.
const organizationUsagePlatformExpr = "COALESCE(d.ext_platform, NULLIF(" + usageLogEffectivePlatformExpr + ",''), 'unknown')"

// organizationUsageDaysCTE yields usage at Beijing day × user × group × account grain: days
// published in usage_user_daily_rollups and not dirty come from the rollup; the remaining ranges
// of the read plan are aggregated from usage_logs into the same shape. Costs stay numeric until
// the final output so both sources sum exactly. {{...}} slots are bound by organizationUsageRollupPlan.
//
// The third branch adds whole days synced from external sites. Their rows are keyed by email, so
// external_email_owner maps each normalized email to exactly one active user before the caller's
// user filter applies: users.email is unique case-sensitively only, and joining on LOWER() alone
// would count an external row once per case variant. This is the only place external usage
// enters the report, so usage_rows and the department/platform breakdowns always agree.
func organizationUsageDaysCTE(userFilter, rawBounds string) string {
	return fmt.Sprintf(`external_email_owner AS (
    SELECT DISTINCT ON (LOWER(BTRIM(u.email))) u.id AS user_id, LOWER(BTRIM(u.email)) AS normalized_email
    FROM users u
    WHERE u.deleted_at IS NULL
      AND u.status = 'active'
    ORDER BY LOWER(BTRIM(u.email)), u.id ASC
),
usage_days AS (
    SELECT r.bucket_date AS local_date, r.user_id, NULLIF(r.group_id, 0) AS group_id, r.account_id,
        r.requests, r.input_tokens, r.output_tokens, r.cache_creation_tokens, r.cache_read_tokens, r.actual_cost,
        NULL::text AS ext_platform
    FROM usage_user_daily_rollups r
    WHERE r.bucket_date >= {{rollup_start}}::date AND r.bucket_date < {{rollup_end}}::date
      AND r.bucket_date <> ALL({{dirty_dates}}::date[])
      AND r.user_id %[1]s
    UNION ALL
    SELECT (ul.created_at AT TIME ZONE 'Asia/Shanghai')::date, ul.user_id, ul.group_id, ul.account_id,
        COUNT(*)::bigint, SUM(ul.input_tokens)::bigint, SUM(ul.output_tokens)::bigint,
        SUM(ul.cache_creation_tokens)::bigint, SUM(ul.cache_read_tokens)::bigint, SUM(ul.actual_cost),
        NULL::text
    FROM unnest({{raw_starts}}::timestamptz[], {{raw_ends}}::timestamptz[]) AS raw_range(range_start, range_end)
    JOIN usage_logs ul ON ul.created_at >= raw_range.range_start AND ul.created_at < raw_range.range_end
    WHERE %[2]s
      AND ul.user_id %[1]s
    GROUP BY 1, 2, 3, 4
    UNION ALL
    SELECT e.bucket_date, o.user_id, NULL::bigint, NULL::bigint,
        e.requests, e.input_tokens, e.output_tokens, e.cache_creation_tokens, e.cache_read_tokens, e.actual_cost,
        COALESCE(NULLIF(e.platform, ''), 'unknown')
    FROM external_usage_user_daily_rollups e
    JOIN external_email_owner o ON o.normalized_email = e.user_email
    WHERE e.bucket_date >= {{ext_start}}::date AND e.bucket_date < {{ext_end}}::date
      AND o.user_id %[1]s
)`, userFilter, rawBounds)
}

// queryExternalSiteStatuses reports, per external site, how far its usage has been merged and
// whether the latest run failed. It reads through the report executor so a scoped report sees
// the sync runs in the same snapshot as the rows it merged. The failure text stays in
// external_usage_sync_runs: scoped leaders read this report, and the text quotes ssh and remote
// errors that can name internal hosts and paths.
func (r *organizationUsageRepository) queryExternalSiteStatuses(ctx context.Context) ([]service.OrganizationUsageExternalSiteStatus, error) {
	rows, err := r.executor().QueryContext(ctx, `SELECT s.site_id,
    COALESCE((SELECT MAX(ok.window_end)::text FROM external_usage_sync_runs ok
              WHERE ok.site_id = s.site_id AND ok.status = 'success'), ''),
    (SELECT MAX(COALESCE(ok.finished_at, ok.started_at)) FROM external_usage_sync_runs ok
     WHERE ok.site_id = s.site_id AND ok.status = 'success'),
    latest.status
FROM (SELECT DISTINCT site_id FROM external_usage_sync_runs) s
JOIN LATERAL (
    SELECT run.status
    FROM external_usage_sync_runs run
    WHERE run.site_id = s.site_id
    ORDER BY run.started_at DESC, run.id DESC
    LIMIT 1
) latest ON TRUE
ORDER BY s.site_id`)
	if err != nil {
		return nil, fmt.Errorf("query external usage site statuses: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var result []service.OrganizationUsageExternalSiteStatus
	for rows.Next() {
		var item service.OrganizationUsageExternalSiteStatus
		var lastSyncAt sql.NullTime
		if err := rows.Scan(&item.SiteID, &item.SyncedThrough, &lastSyncAt, &item.LastStatus); err != nil {
			return nil, fmt.Errorf("scan external usage site status: %w", err)
		}
		if lastSyncAt.Valid {
			item.LastSyncAt = lastSyncAt.Time.UTC().Format(time.RFC3339)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate external usage site statuses: %w", err)
	}
	return result, nil
}

var organizationUsageRowsCTE = organizationUsageDaysCTE("IN (SELECT user_id FROM active_users)", "ul.created_at >= $1 AND ul.created_at < $2") + `,
usage_rows AS (
    SELECT
        d.user_id,
        d.local_date,
        d.requests::bigint AS requests,
        d.input_tokens::bigint AS input_tokens,
        d.output_tokens::bigint AS output_tokens,
        d.cache_creation_tokens::bigint AS cache_creation_tokens,
        d.cache_read_tokens::bigint AS cache_read_tokens,
        (d.input_tokens + d.output_tokens + d.cache_creation_tokens + d.cache_read_tokens)::bigint AS total_tokens,
        d.actual_cost
    FROM usage_days d
    LEFT JOIN groups g ON g.id=d.group_id
    LEFT JOIN accounts a ON a.id=d.account_id
    WHERE TRUE
      /* department_platform */
)`

const organizationUsageTotalsCTE = `usage_totals AS (
    SELECT
        user_id,
        COALESCE(SUM(requests), 0)::bigint AS requests,
        COALESCE(SUM(input_tokens), 0)::bigint AS input_tokens,
        COALESCE(SUM(output_tokens), 0)::bigint AS output_tokens,
        COALESCE(SUM(cache_creation_tokens), 0)::bigint AS cache_creation_tokens,
        COALESCE(SUM(cache_read_tokens), 0)::bigint AS cache_read_tokens,
        COALESCE(SUM(total_tokens), 0)::bigint AS total_tokens,
        COALESCE(SUM(actual_cost), 0) AS actual_cost
    FROM usage_rows
    GROUP BY user_id
)`

func organizationUsageOrganizationsQuery() string {
	return fmt.Sprintf(`WITH %s,
%s,
%s,
organizations(organization, sort_order) AS (
    VALUES ('xunyou', 1), ('wsdashi', 2), ('other', 3)
)
SELECT
    o.organization,
    COUNT(au.user_id)::bigint AS active_users,
    COUNT(ut.user_id)::bigint AS used_users,
    COALESCE(SUM(ut.requests), 0)::bigint AS requests,
    COALESCE(SUM(ut.input_tokens), 0)::bigint AS input_tokens,
    COALESCE(SUM(ut.output_tokens), 0)::bigint AS output_tokens,
    COALESCE(SUM(ut.cache_creation_tokens), 0)::bigint AS cache_creation_tokens,
    COALESCE(SUM(ut.cache_read_tokens), 0)::bigint AS cache_read_tokens,
    COALESCE(SUM(ut.total_tokens), 0)::bigint AS total_tokens,
    COALESCE(SUM(ut.actual_cost), 0)::double precision AS actual_cost
FROM organizations o
LEFT JOIN active_users au ON au.organization = o.organization
LEFT JOIN usage_totals ut ON ut.user_id = au.user_id
GROUP BY o.organization, o.sort_order
ORDER BY o.sort_order`, organizationUsageActiveUsersCTE(), organizationUsageRowsCTE, organizationUsageTotalsCTE)
}

func organizationUsageSummaryItemsCountQuery() string {
	return fmt.Sprintf(`WITH active_users AS (
    SELECT u.id AS user_id, %s AS organization
    FROM users u
    WHERE u.deleted_at IS NULL
      AND u.status = 'active'
      /* department_members */
      AND ($1 = '' OR u.email ILIKE $1 ESCAPE E'\\')
)
SELECT COUNT(*)::bigint
FROM active_users
WHERE $2 = 'all' OR organization = $2`, organizationUsageOrganizationExpression("u"))
}

func organizationUsagePeriodBucketSQL(granularity string) (string, string, error) {
	switch granularity {
	case service.OrganizationUsageGranularityDay:
		return "local_date", "local_date", nil
	case service.OrganizationUsageGranularityWeek:
		return "date_trunc('week', local_date::timestamp)::date", "(date_trunc('week', local_date::timestamp) + interval '6 days')::date", nil
	case service.OrganizationUsageGranularityMonth:
		return "date_trunc('month', local_date::timestamp)::date", "(date_trunc('month', local_date::timestamp) + interval '1 month - 1 day')::date", nil
	default:
		return "", "", fmt.Errorf("invalid organization usage granularity %q", granularity)
	}
}

func organizationUsagePeriodAggregationSQL(granularity string) (string, error) {
	start, end, err := organizationUsagePeriodBucketSQL(granularity)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`SELECT
        user_id,
        '%s'::text AS granularity,
        %s AS bucket_start,
        %s AS bucket_end,
        COALESCE(SUM(requests), 0)::bigint AS requests,
        COALESCE(SUM(input_tokens), 0)::bigint AS input_tokens,
        COALESCE(SUM(output_tokens), 0)::bigint AS output_tokens,
        COALESCE(SUM(cache_creation_tokens), 0)::bigint AS cache_creation_tokens,
        COALESCE(SUM(cache_read_tokens), 0)::bigint AS cache_read_tokens,
        COALESCE(SUM(total_tokens), 0)::bigint AS total_tokens,
        COALESCE(SUM(actual_cost), 0) AS actual_cost
    FROM usage_rows
    GROUP BY user_id, bucket_start, bucket_end`, granularity, start, end), nil
}

func organizationUsageAllPeriodAggregationsSQL() string {
	day, _ := organizationUsagePeriodAggregationSQL(service.OrganizationUsageGranularityDay)
	week, _ := organizationUsagePeriodAggregationSQL(service.OrganizationUsageGranularityWeek)
	month, _ := organizationUsagePeriodAggregationSQL(service.OrganizationUsageGranularityMonth)
	return day + "\n    UNION ALL\n    " + week + "\n    UNION ALL\n    " + month
}

func organizationUsageSummaryItemsQuery(orderBy string) string {
	return organizationUsageSummaryItemsSQL(orderBy, false)
}

func organizationUsageSummaryItemsSQL(orderBy string, includeChampions bool) string {
	metadataCTE, metadataColumn := "", ""
	if includeChampions {
		metadataCTE = organizationUsageChampionMetadataCTE
		metadataColumn = "(SELECT payload FROM report_champions),"
	}
	return fmt.Sprintf(`WITH %s,
selected_users AS MATERIALIZED (
    SELECT * FROM active_users
    WHERE $4 = 'all' OR organization = $4
),
%s,
%s,
period_aggregates AS MATERIALIZED (
    %s
),
ranked_periods AS (
    SELECT period_aggregates.*,
        ROW_NUMBER() OVER (
            PARTITION BY user_id, granularity
            ORDER BY total_tokens DESC, actual_cost DESC, requests DESC, user_id ASC, bucket_start ASC
        ) AS rn
    FROM period_aggregates
),
day_peak AS MATERIALIZED (SELECT * FROM ranked_periods WHERE granularity = 'day' AND rn = 1),
week_peak AS MATERIALIZED (SELECT * FROM ranked_periods WHERE granularity = 'week' AND rn = 1),
month_peak AS MATERIALIZED (SELECT * FROM ranked_periods WHERE granularity = 'month' AND rn = 1)%s
SELECT
    %s COUNT(*) OVER()::bigint AS total_count,
    su.user_id, su.email, su.organization,
    COALESCE(ut.requests, 0)::bigint AS requests,
    COALESCE(ut.input_tokens, 0)::bigint AS input_tokens,
    COALESCE(ut.output_tokens, 0)::bigint AS output_tokens,
    COALESCE(ut.cache_creation_tokens, 0)::bigint AS cache_creation_tokens,
    COALESCE(ut.cache_read_tokens, 0)::bigint AS cache_read_tokens,
    COALESCE(ut.total_tokens, 0)::bigint AS total_tokens,
    COALESCE(ut.actual_cost, 0)::double precision AS actual_cost,
    CASE WHEN dp.user_id IS NULL THEN NULL ELSE GREATEST(dp.bucket_start, $5::date) END AS peak_day_start,
    CASE WHEN dp.user_id IS NULL THEN NULL ELSE LEAST(dp.bucket_end, $6::date) END AS peak_day_end,
    (dp.bucket_start < $5::date OR dp.bucket_end > $6::date) AS peak_day_partial,
    dp.requests AS peak_day_requests, dp.input_tokens AS peak_day_input_tokens, dp.output_tokens AS peak_day_output_tokens,
    dp.cache_creation_tokens AS peak_day_cache_creation_tokens, dp.cache_read_tokens AS peak_day_cache_read_tokens,
    dp.total_tokens AS peak_day_total_tokens, dp.actual_cost::double precision AS peak_day_actual_cost,
    CASE WHEN wp.user_id IS NULL THEN NULL ELSE GREATEST(wp.bucket_start, $5::date) END AS peak_week_start,
    CASE WHEN wp.user_id IS NULL THEN NULL ELSE LEAST(wp.bucket_end, $6::date) END AS peak_week_end,
    (wp.bucket_start < $5::date OR wp.bucket_end > $6::date) AS peak_week_partial,
    wp.requests AS peak_week_requests, wp.input_tokens AS peak_week_input_tokens, wp.output_tokens AS peak_week_output_tokens,
    wp.cache_creation_tokens AS peak_week_cache_creation_tokens, wp.cache_read_tokens AS peak_week_cache_read_tokens,
    wp.total_tokens AS peak_week_total_tokens, wp.actual_cost::double precision AS peak_week_actual_cost,
    CASE WHEN mp.user_id IS NULL THEN NULL ELSE GREATEST(mp.bucket_start, $5::date) END AS peak_month_start,
    CASE WHEN mp.user_id IS NULL THEN NULL ELSE LEAST(mp.bucket_end, $6::date) END AS peak_month_end,
    (mp.bucket_start < $5::date OR mp.bucket_end > $6::date) AS peak_month_partial,
    mp.requests AS peak_month_requests, mp.input_tokens AS peak_month_input_tokens, mp.output_tokens AS peak_month_output_tokens,
    mp.cache_creation_tokens AS peak_month_cache_creation_tokens, mp.cache_read_tokens AS peak_month_cache_read_tokens,
    mp.total_tokens AS peak_month_total_tokens, mp.actual_cost::double precision AS peak_month_actual_cost
FROM selected_users su
    LEFT JOIN usage_totals ut ON ut.user_id = su.user_id
    LEFT JOIN day_peak dp ON dp.user_id = su.user_id
    LEFT JOIN week_peak wp ON wp.user_id = su.user_id
    LEFT JOIN month_peak mp ON mp.user_id = su.user_id
ORDER BY %s
LIMIT $7 OFFSET $8`, organizationUsageActiveUsersCTE(), organizationUsageRowsCTE, organizationUsageTotalsCTE, organizationUsageAllPeriodAggregationsSQL(), metadataCTE, metadataColumn, orderBy)
}

func organizationUsageChampionsQuery() string {
	return fmt.Sprintf(`WITH %s,
selected_users AS MATERIALIZED (
    SELECT * FROM active_users
    WHERE $4 = 'all' OR organization = $4
),
%s,
period_aggregates AS MATERIALIZED (
    %s
),
ranked AS (
    SELECT pa.*,
        ROW_NUMBER() OVER (
            PARTITION BY granularity
            ORDER BY pa.total_tokens DESC, pa.actual_cost DESC, pa.requests DESC, pa.user_id ASC, pa.bucket_start ASC
        ) AS rn
    FROM period_aggregates pa
    JOIN selected_users su ON su.user_id = pa.user_id
)
SELECT
    r.granularity,
    GREATEST(r.bucket_start, $5::date) AS period_start,
    LEAST(r.bucket_end, $6::date) AS period_end,
    (r.bucket_start < $5::date OR r.bucket_end > $6::date) AS partial,
    su.user_id, su.email, su.organization,
    r.requests, r.input_tokens, r.output_tokens, r.cache_creation_tokens, r.cache_read_tokens, r.total_tokens, r.actual_cost::double precision AS actual_cost
FROM ranked r
JOIN selected_users su ON su.user_id = r.user_id
WHERE r.rn = 1
ORDER BY CASE r.granularity WHEN 'day' THEN 1 WHEN 'week' THEN 2 ELSE 3 END`, organizationUsageActiveUsersCTE(), organizationUsageRowsCTE, organizationUsageAllPeriodAggregationsSQL())
}

func organizationUsagePeriodsQuery(granularity string) (string, error) {
	aggregation, err := organizationUsagePeriodAggregationSQL(granularity)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`WITH %s,
selected_users AS MATERIALIZED (
    SELECT * FROM active_users
    WHERE $4 = 'all' OR organization = $4
),
%s,
period_aggregates AS MATERIALIZED (
    %s
)
SELECT
    COUNT(*) OVER()::bigint AS total_count,
    GREATEST(bucket_start, $5::date) AS period_start,
    LEAST(bucket_end, $6::date) AS period_end,
    (bucket_start < $5::date OR bucket_end > $6::date) AS partial,
    su.user_id, su.email, su.organization,
    pa.requests, pa.input_tokens, pa.output_tokens, pa.cache_creation_tokens, pa.cache_read_tokens, pa.total_tokens, pa.actual_cost::double precision AS actual_cost
FROM period_aggregates pa
JOIN selected_users su ON su.user_id = pa.user_id
ORDER BY period_start DESC, user_id ASC
LIMIT $7 OFFSET $8`, organizationUsageActiveUsersCTE(), organizationUsageRowsCTE, aggregation), nil
}

func organizationUsagePeriodsCountQuery(granularity string) (string, error) {
	aggregation, err := organizationUsagePeriodAggregationSQL(granularity)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`WITH %s,
selected_users AS MATERIALIZED (
    SELECT * FROM active_users
    WHERE $4 = 'all' OR organization = $4
),
%s,
period_aggregates AS MATERIALIZED (
    %s
)
SELECT COUNT(*)::bigint
FROM period_aggregates pa
JOIN selected_users su ON su.user_id = pa.user_id`, organizationUsageActiveUsersCTE(), organizationUsageRowsCTE, aggregation), nil
}

// organizationUsageTrendBucketSeriesSQL builds generate_series buckets from start_date ($5) through data_through ($7).
func organizationUsageTrendBucketSeriesSQL(granularity string) (string, error) {
	switch granularity {
	case service.OrganizationUsageGranularityDay:
		return `SELECT gs::date AS bucket_start, gs::date AS bucket_end
    FROM generate_series($5::date, $7::date, interval '1 day') AS gs`, nil
	case service.OrganizationUsageGranularityWeek:
		return `SELECT
        gs::date AS bucket_start,
        (gs + interval '6 days')::date AS bucket_end
    FROM generate_series(
        date_trunc('week', $5::timestamp)::date,
        date_trunc('week', $7::timestamp)::date,
        interval '7 days'
    ) AS gs`, nil
	case service.OrganizationUsageGranularityMonth:
		return `SELECT
        gs::date AS bucket_start,
        (gs + interval '1 month - 1 day')::date AS bucket_end
    FROM generate_series(
        date_trunc('month', $5::timestamp)::date,
        date_trunc('month', $7::timestamp)::date,
        interval '1 month'
    ) AS gs`, nil
	default:
		return "", fmt.Errorf("invalid organization usage granularity %q", granularity)
	}
}

// organizationUsageTrendAggregationSQL aggregates usage by period bucket and organization without user_id dimension.
func organizationUsageTrendAggregationSQL(granularity string) (string, error) {
	start, end, err := organizationUsagePeriodBucketSQL(granularity)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`SELECT
        %s AS bucket_start,
        %s AS bucket_end,
        organization,
        COALESCE(SUM(requests), 0)::bigint AS requests,
        COALESCE(SUM(input_tokens), 0)::bigint AS input_tokens,
        COALESCE(SUM(output_tokens), 0)::bigint AS output_tokens,
        COALESCE(SUM(cache_creation_tokens), 0)::bigint AS cache_creation_tokens,
        COALESCE(SUM(cache_read_tokens), 0)::bigint AS cache_read_tokens,
        COALESCE(SUM(total_tokens), 0)::bigint AS total_tokens,
        COALESCE(SUM(actual_cost), 0) AS actual_cost
    FROM filtered_usage
    GROUP BY bucket_start, bucket_end, organization`, start, end), nil
}

func organizationUsageTrendQuery(granularity string) (string, error) {
	aggregation, err := organizationUsageTrendAggregationSQL(granularity)
	if err != nil {
		return "", err
	}
	buckets, err := organizationUsageTrendBucketSeriesSQL(granularity)
	if err != nil {
		return "", err
	}
	// $1 start_time, $2 end_time, $3 q, $4 org, $5 start_date, $6 end_date, $7 data_through
	return fmt.Sprintf(`WITH %s,
selected_users AS MATERIALIZED (
    SELECT * FROM active_users
    WHERE $4 = 'all' OR organization = $4
),
%s,
filtered_usage AS (
    SELECT ur.*, su.organization
    FROM usage_rows ur
    JOIN selected_users su ON su.user_id = ur.user_id
),
period_aggregates AS MATERIALIZED (
    %s
),
buckets AS (
    %s
)
SELECT
    GREATEST(b.bucket_start, $5::date) AS period_start,
    LEAST(b.bucket_end, $6::date, $7::date) AS period_end,
    (b.bucket_start < $5::date OR b.bucket_end > $6::date OR b.bucket_end > $7::date) AS partial,
    pa.organization,
    COALESCE(pa.requests, 0)::bigint AS requests,
    COALESCE(pa.input_tokens, 0)::bigint AS input_tokens,
    COALESCE(pa.output_tokens, 0)::bigint AS output_tokens,
    COALESCE(pa.cache_creation_tokens, 0)::bigint AS cache_creation_tokens,
    COALESCE(pa.cache_read_tokens, 0)::bigint AS cache_read_tokens,
    COALESCE(pa.total_tokens, 0)::bigint AS total_tokens,
    COALESCE(pa.actual_cost, 0)::double precision AS actual_cost
FROM buckets b
LEFT JOIN period_aggregates pa ON pa.bucket_start = b.bucket_start
ORDER BY period_start ASC, pa.organization ASC`, organizationUsageActiveUsersCTE(), organizationUsageRowsCTE, aggregation, buckets), nil
}

func organizationUsageOrderBy(sortBy, sortOrder string) (string, error) {
	columns := map[string]string{
		"email": "LOWER(email)", "requests": "requests", "input_tokens": "input_tokens", "output_tokens": "output_tokens",
		"cache_creation_tokens": "cache_creation_tokens", "cache_read_tokens": "cache_read_tokens", "total_tokens": "total_tokens",
		"actual_cost": "actual_cost", "peak_day_tokens": "COALESCE(dp.total_tokens, 0)",
		"peak_week_tokens": "COALESCE(wp.total_tokens, 0)", "peak_month_tokens": "COALESCE(mp.total_tokens, 0)",
		// Qualified with ut: the peak joins also expose input/output token columns.
		"output_input_ratio": "ut.output_tokens::double precision / NULLIF(ut.input_tokens, 0)",
	}
	column, ok := columns[sortBy]
	if !ok {
		return "", fmt.Errorf("invalid organization usage sort_by %q", sortBy)
	}
	order := strings.ToLower(sortOrder)
	if order != "asc" && order != "desc" {
		return "", fmt.Errorf("invalid organization usage sort_order %q", sortOrder)
	}
	nulls := ""
	if sortBy == "output_input_ratio" {
		// No input (incl. zero usage) has no ratio; keep those rows last in both directions.
		nulls = " NULLS LAST"
	}
	return fmt.Sprintf("%s %s%s, user_id ASC", column, strings.ToUpper(order), nulls), nil
}

func organizationUsageSearchPattern(q string) string {
	if q == "" {
		return ""
	}
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	).Replace(q)
	return "%" + escaped + "%"
}
