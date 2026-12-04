//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func externalUsageIntegrationSite(t *testing.T) string {
	t.Helper()
	site := fmt.Sprintf("site-test-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		ctx := context.Background()
		_, err := integrationDB.ExecContext(ctx, `DELETE FROM external_usage_user_daily_rollups WHERE site_id=$1`, site)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(ctx, `DELETE FROM external_usage_sync_runs WHERE site_id=$1`, site)
		require.NoError(t, err)
	})
	return site
}

func insertExternalUsageIntegrationRow(t *testing.T, site, day, email, platform string, requests, inputTokens int64, actualCost string) {
	t.Helper()
	_, err := integrationDB.ExecContext(context.Background(), `
INSERT INTO external_usage_user_daily_rollups (
    site_id, bucket_date, user_email, platform, requests,
    input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, actual_cost
) VALUES ($1, $2::date, $3, $4, $5, $6, 0, 0, 0, $7::numeric)`, site, day, email, platform, requests, inputTokens, actualCost)
	require.NoError(t, err)
}

// External rows are keyed by email and arrive as whole days. They must show up on every report
// surface with the same totals, be attributed to exactly one active user, respect the caller's
// scope and platform filter, and never include a day the query's upper bound cuts into.
func TestOrganizationUsageExternalIntegration_MergesExternalDaysIntoEverySurface(t *testing.T) {
	ctx := context.Background()
	resetOrganizationUsageRollupsForTest(t)
	prefix := organizationUsageIntegrationPrefix("external")
	site := externalUsageIntegrationSite(t)
	account := organizationUsageIntegrationAccount(t, prefix)
	cleanupOrganizationUsageIntegrationData(t, prefix)

	admin, _ := organizationUsageIntegrationUser(t, prefix+"admin@example.com", service.StatusActive)
	leader, _ := organizationUsageIntegrationUser(t, prefix+"leader@xunyou.com", service.StatusActive)
	member, key := organizationUsageIntegrationUser(t, prefix+"member@xunyou.com", service.StatusActive)
	outsider, _ := organizationUsageIntegrationUser(t, prefix+"outsider@wsdashi.com", service.StatusActive)
	dup, _ := organizationUsageIntegrationUser(t, prefix+"dup@xunyou.com", service.StatusActive)
	disabled, _ := organizationUsageIntegrationUser(t, prefix+"disabled@xunyou.com", service.StatusDisabled)
	// users.email is unique case-sensitively only, so a second active account can differ by case.
	var dupUpperID int64
	require.NoError(t, integrationDB.QueryRowContext(ctx,
		`INSERT INTO users (email, password_hash, status) VALUES ($1, 'x', 'active') RETURNING id`,
		prefix+"DUP@xunyou.com").Scan(&dupUpperID))
	require.Greater(t, dupUpperID, dup.ID)

	_, err := integrationDB.ExecContext(ctx, `UPDATE users SET role='admin' WHERE id=$1`, admin.ID)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `UPDATE users SET role='sub_admin' WHERE id=$1`, leader.ID)
	require.NoError(t, err)
	adminCtx := service.WithDepartmentActor(ctx, admin.ID)
	leaderCtx := service.WithDepartmentActor(ctx, leader.ID)
	departments := service.NewDepartmentService(NewDepartmentRepository(integrationEntClient, integrationDB), nil)
	dept, err := departments.Save(adminCtx, 0, service.DepartmentSaveInput{Organization: service.OrganizationXunyou, Name: prefix})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, e := integrationDB.ExecContext(ctx, `DELETE FROM department_access_grants WHERE user_id=$1`, leader.ID)
		require.NoError(t, e)
		_, e = integrationDB.ExecContext(ctx, `UPDATE users SET department_id=NULL WHERE department_id=$1`, dept.ID)
		require.NoError(t, e)
		_, e = integrationDB.ExecContext(ctx, `DELETE FROM departments WHERE id=$1`, dept.ID)
		require.NoError(t, e)
		_, e = integrationDB.ExecContext(ctx, `DELETE FROM audit_logs WHERE actor_user_id=$1`, admin.ID)
		require.NoError(t, e)
	})
	_, err = departments.Assign(adminCtx, service.DepartmentAssignInput{DepartmentID: &dept.ID, Members: []service.DepartmentMemberChange{{UserID: member.ID}}})
	require.NoError(t, err)
	access, err := departments.GetAccess(adminCtx, leader.ID)
	require.NoError(t, err)
	_, err = departments.SetAccess(adminCtx, leader.ID, service.DepartmentAccessInput{DepartmentIDs: []int64{dept.ID}, Report: true, ExpectedVersion: access.Version})
	require.NoError(t, err)

	localPlatform := account.Platform
	require.NotEmpty(t, localPlatform)
	require.NotEqual(t, service.PlatformOpenAI, localPlatform, "the test needs the external platform to differ from the local one")
	insertOrganizationUsageIntegrationLog(t, member.ID, key.ID, account.ID, 10, 0, 0, 0, 1, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))

	insertExternalUsageIntegrationRow(t, site, "2026-01-02", member.Email, service.PlatformOpenAI, 3, 100, "2.5")
	insertExternalUsageIntegrationRow(t, site, "2026-01-03", member.Email, localPlatform, 1, 50, "0.5")
	insertExternalUsageIntegrationRow(t, site, "2026-01-02", outsider.Email, service.PlatformOpenAI, 2, 1000, "100")
	insertExternalUsageIntegrationRow(t, site, "2026-01-02", dup.Email, service.PlatformOpenAI, 1, 7, "0.07")
	// None of these may be counted: disabled account, unknown email, day outside the range.
	insertExternalUsageIntegrationRow(t, site, "2026-01-02", disabled.Email, service.PlatformOpenAI, 1, 9999, "9")
	insertExternalUsageIntegrationRow(t, site, "2026-01-02", prefix+"ghost@xunyou.com", service.PlatformOpenAI, 1, 8888, "8")
	insertExternalUsageIntegrationRow(t, site, "2026-01-04", member.Email, service.PlatformOpenAI, 1, 5555, "5")

	repo := NewOrganizationUsageRepository(integrationDB)
	all := organizationUsageSummaryIntegrationParams(prefix, "2026-01-01", "2026-01-03")

	summary, err := repo.Summary(adminCtx, all)
	require.NoError(t, err)
	require.Equal(t, int64(8), summary.Overview.Requests)
	require.Equal(t, int64(1167), summary.Overview.TotalTokens)
	require.InDelta(t, 104.07, summary.Overview.ActualCost, 1e-8)
	require.Equal(t, int64(3), summary.Overview.UsedUsers)

	var organizationTokens int64
	for _, organization := range summary.Organizations {
		organizationTokens += organization.TotalTokens
	}
	require.Equal(t, summary.Overview.TotalTokens, organizationTokens)
	platformTokens := map[string]int64{}
	for _, platform := range summary.Platforms {
		platformTokens[platform.Platform] = platform.TotalTokens
	}
	require.Equal(t, map[string]int64{service.PlatformOpenAI: 1107, localPlatform: 60}, platformTokens,
		"an external row joins the local rows of the same platform, and the cards add up to the overview")

	itemTokens := map[int64]int64{}
	for _, item := range summary.Items {
		itemTokens[item.UserID] = item.TotalTokens
	}
	require.Equal(t, int64(160), itemTokens[member.ID])
	require.Equal(t, int64(1000), itemTokens[outsider.ID])
	require.Equal(t, int64(7), itemTokens[dup.ID], "the lowest id owns a case-duplicated email")
	require.Zero(t, itemTokens[dupUpperID], "the other case variant must not receive the same row again")
	require.NotContains(t, itemTokens, disabled.ID)
	require.Equal(t, outsider.ID, summary.Champions.Day.UserID)
	require.Equal(t, int64(1000), summary.Champions.Day.TotalTokens)

	periods, err := repo.Periods(adminCtx, organizationUsagePeriodsIntegrationParams(prefix, "2026-01-01", "2026-01-03", "day"))
	require.NoError(t, err)
	memberDays := map[string]int64{}
	for _, period := range periods.Items {
		if period.UserID == member.ID {
			memberDays[period.PeriodStart] = period.TotalTokens
		}
	}
	require.Equal(t, map[string]int64{"2026-01-02": 110, "2026-01-03": 50}, memberDays)

	trend, err := repo.Trend(adminCtx, service.OrganizationUsageTrendRepositoryParams{
		StartTime: all.StartTime, EndTime: all.EndTime, StartDate: all.StartDate, EndDate: all.EndDate, DataThrough: all.EndDate,
		Organization: all.Organization, Q: all.Q, Granularity: "day",
	})
	require.NoError(t, err)
	trendDays := map[string]int64{}
	for _, point := range trend.Points {
		trendDays[point.PeriodStart] = point.TotalTokens
	}
	require.Equal(t, map[string]int64{"2026-01-01": 0, "2026-01-02": 1117, "2026-01-03": 50}, trendDays)

	// The as_of day is partial: a whole external day must not be read for it.
	cut := all
	cut.EndTime = time.Date(2026, 1, 3, 2, 0, 0, 0, time.UTC) // 10:00 Asia/Shanghai on 01-03
	cutSummary, err := repo.Summary(adminCtx, cut)
	require.NoError(t, err)
	require.Equal(t, int64(1117), cutSummary.Overview.TotalTokens)

	// External usage has no local copy to fall back on when the local rollup is switched off.
	rawOnly := &organizationUsageRepository{db: integrationDB, rollupDisabled: true}
	rawSummary, err := rawOnly.Summary(adminCtx, all)
	require.NoError(t, err)
	require.Equal(t, summary.Overview, rawSummary.Overview)

	openAIOnly := all
	openAIOnly.Filters.Platform = service.PlatformOpenAI
	filtered, err := repo.Summary(adminCtx, openAIOnly)
	require.NoError(t, err)
	require.Equal(t, int64(1107), filtered.Overview.TotalTokens)
	require.Len(t, filtered.Platforms, 1)
	localOnly := all
	localOnly.Filters.Platform = localPlatform
	filtered, err = repo.Summary(adminCtx, localOnly)
	require.NoError(t, err)
	require.Equal(t, int64(60), filtered.Overview.TotalTokens)

	// A department manager sees external usage of granted members only.
	scoped := all
	scoped.Organization = service.OrganizationXunyou
	scoped.Filters = service.OrganizationUsageDepartmentFilters{DepartmentID: strconv.FormatInt(dept.ID, 10)}
	leaderSummary, err := repo.Summary(leaderCtx, scoped)
	require.NoError(t, err)
	require.Equal(t, int64(160), leaderSummary.Overview.TotalTokens)
	require.Len(t, leaderSummary.Departments, 1)
	require.Equal(t, int64(160), leaderSummary.Departments[0].TotalTokens)
	require.Equal(t, int64(1), leaderSummary.Departments[0].UsedUsers)
	for _, item := range leaderSummary.Items {
		require.Equal(t, member.ID, item.UserID)
	}
}

func TestOrganizationUsageExternalIntegration_ReportsSiteSyncStatus(t *testing.T) {
	ctx := context.Background()
	resetOrganizationUsageRollupsForTest(t)
	prefix := organizationUsageIntegrationPrefix("external-status")
	site := externalUsageIntegrationSite(t)
	cleanupOrganizationUsageIntegrationData(t, prefix)
	admin, _ := organizationUsageIntegrationUser(t, prefix+"admin@example.com", service.StatusActive)
	_, err := integrationDB.ExecContext(ctx, `UPDATE users SET role='admin' WHERE id=$1`, admin.ID)
	require.NoError(t, err)
	adminCtx := service.WithDepartmentActor(ctx, admin.ID)
	repo := NewOrganizationUsageRepository(integrationDB)
	params := organizationUsageSummaryIntegrationParams(prefix, "2026-01-01", "2026-01-03")

	find := func() *service.OrganizationUsageExternalSiteStatus {
		summary, err := repo.Summary(adminCtx, params)
		require.NoError(t, err)
		for i := range summary.ExternalSites {
			if summary.ExternalSites[i].SiteID == site {
				return &summary.ExternalSites[i]
			}
		}
		return nil
	}
	require.Nil(t, find(), "a site without any run is not reported")

	_, err = integrationDB.ExecContext(ctx, `
INSERT INTO external_usage_sync_runs (site_id, window_start, window_end, status, started_at, finished_at) VALUES
    ($1, '2026-01-01', '2026-01-03', 'success', '2026-01-04 01:00:00+08', '2026-01-04 01:00:05+08'),
    ($1, '2025-12-20', '2025-12-25', 'success', '2026-01-04 09:00:00+08', '2026-01-04 09:00:02+08')`, site)
	require.NoError(t, err)
	status := find()
	require.NotNil(t, status)
	require.Equal(t, "2026-01-03", status.SyncedThrough, "a later backfill of older days does not move the watermark back")
	require.Equal(t, "2026-01-04T01:00:02Z", status.LastSyncAt)
	require.Equal(t, "success", status.LastStatus)

	_, err = integrationDB.ExecContext(ctx, `
INSERT INTO external_usage_sync_runs (site_id, window_start, window_end, status, error_message, started_at)
VALUES ($1, '2026-01-02', '2026-01-04', 'failed', $2, '2026-01-05 01:00:00+08')`, site,
		"ssh: connect to host 192.168.164.237 port 32333: Connection refused")
	require.NoError(t, err)
	status = find()
	require.NotNil(t, status)
	require.Equal(t, "2026-01-03", status.SyncedThrough, "a failed run covers nothing")
	require.Equal(t, "failed", status.LastStatus)
	// Leaders with a department scope read this report; the failure text names internal hosts.
	body, err := json.Marshal(status)
	require.NoError(t, err)
	require.NotContains(t, string(body), "192.168.164.237")
	require.NotContains(t, string(body), "error")
}

// externalSiteFunctionsTx creates the two restricted roles and runs both hand-installed SQL
// files inside one transaction that is rolled back, so nothing leaks into the shared test database.
func externalSiteFunctionsTx(t *testing.T, ctx context.Context) *externalSiteTx {
	t.Helper()
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	for _, role := range []string{"usage_exporter", "user_syncer"} {
		_, err = tx.ExecContext(ctx, fmt.Sprintf(`DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '%[1]s') THEN
        CREATE ROLE %[1]s NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
    END IF;
END $$`, role))
		require.NoError(t, err)
	}
	for _, name := range []string{"external_usage_export_func.sql", "external_user_sync_func.sql"} {
		_, err = tx.ExecContext(ctx, readExternalSiteSQL(t, name))
		require.NoError(t, err, name)
	}
	return &externalSiteTx{t: t, ctx: ctx, exec: tx}
}

type externalSiteTx struct {
	t    *testing.T
	ctx  context.Context
	exec organizationUsageExecutor
}

func (x *externalSiteTx) mustExec(query string, args ...any) {
	x.t.Helper()
	_, err := x.exec.ExecContext(x.ctx, query, args...)
	require.NoError(x.t, err)
}

// expectRefused runs a call the function must turn down on purpose. The SQLSTATE is part of the
// contract: remote/apply_user_sync.sh relays the message of a P0001 error and nothing else.
func (x *externalSiteTx) expectRefused(contains, query string, args ...any) {
	x.t.Helper()
	var pqErr *pq.Error
	require.ErrorAs(x.t, x.failure(query, args...), &pqErr, query)
	require.Equal(x.t, "P0001", string(pqErr.Code), query)
	require.Contains(x.t, pqErr.Message, "apply_user_sync refused: ", query)
	require.Contains(x.t, pqErr.Message, contains, query)
}

// expectDenied matches on SQLSTATE: the server message is localized.
func (x *externalSiteTx) expectDenied(query string, args ...any) {
	x.t.Helper()
	var pqErr *pq.Error
	require.ErrorAs(x.t, x.failure(query, args...), &pqErr, query)
	require.Equal(x.t, "42501", string(pqErr.Code), query)
}

func (x *externalSiteTx) failure(query string, args ...any) error {
	x.t.Helper()
	x.mustExec(`SAVEPOINT expect_error`)
	_, err := x.exec.ExecContext(x.ctx, query, args...)
	require.Error(x.t, err, query)
	x.mustExec(`ROLLBACK TO SAVEPOINT expect_error`)
	return err
}

type userSyncResult struct {
	inserted, disabled, reactivated, updated int
	disabledEmails, reactivatedEmails        []string
}

func (x *externalSiteTx) applyUserSync(snapshot string, whitelist []string, force bool) userSyncResult {
	x.t.Helper()
	var result userSyncResult
	var disabledEmails, reactivatedEmails pq.StringArray
	require.NoError(x.t, x.exec.QueryRowContext(x.ctx,
		`SELECT inserted_count, disabled_count, reactivated_count, updated_count, disabled_emails, reactivated_emails
FROM apply_user_sync($1::jsonb, $2::text[], $3)`, snapshot, pq.Array(whitelist), force,
	).Scan(&result.inserted, &result.disabled, &result.reactivated, &result.updated, &disabledEmails, &reactivatedEmails))
	result.disabledEmails, result.reactivatedEmails = disabledEmails, reactivatedEmails
	return result
}

func userSyncSnapshot(rows ...[3]string) string {
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		items = append(items, fmt.Sprintf(`{"email":%q,"password_hash":%q,"username":%q}`, row[0], row[1], row[2]))
	}
	return "[" + strings.Join(items, ",") + "]"
}

// usage_exporter may run the export function and nothing else. The export must bucket by
// Asia/Shanghai day, normalize the email and classify the platform the way the report does.
func TestExternalUsageSyncSQL_ExportFunctionIsTheOnlyThingUsageExporterCanRead(t *testing.T) {
	ctx := context.Background()
	prefix := organizationUsageIntegrationPrefix("export-func")
	account := organizationUsageIntegrationAccount(t, prefix)
	cleanupOrganizationUsageIntegrationData(t, prefix)
	user, key := organizationUsageIntegrationUser(t, prefix+"Mixed.Case@xunyou.com", service.StatusActive)
	shanghai := time.FixedZone("Asia/Shanghai", 8*60*60)
	insertOrganizationUsageIntegrationLog(t, user.ID, key.ID, account.ID, 1, 0, 0, 0, 0.1, time.Date(2026, 1, 1, 23, 59, 59, 0, shanghai))
	insertOrganizationUsageIntegrationLog(t, user.ID, key.ID, account.ID, 20, 3, 4, 5, 1.25, time.Date(2026, 1, 2, 0, 0, 0, 0, shanghai))
	insertOrganizationUsageIntegrationLog(t, user.ID, key.ID, account.ID, 40, 0, 0, 0, 0.0000000001, time.Date(2026, 1, 2, 23, 59, 59, 0, shanghai))
	insertOrganizationUsageIntegrationLog(t, user.ID, key.ID, account.ID, 800, 0, 0, 0, 8, time.Date(2026, 1, 3, 0, 0, 0, 0, shanghai))

	x := externalSiteFunctionsTx(t, ctx)
	x.mustExec(`SET LOCAL ROLE usage_exporter`)
	for _, table := range []string{"users", "accounts", "groups", "usage_logs", "api_keys"} {
		x.expectDenied(`SELECT 1 FROM ` + table + ` LIMIT 1`)
	}

	var day, email, platform, cost string
	var requests, input, output, cacheCreation, cacheRead int64
	require.NoError(t, x.exec.QueryRowContext(ctx, `
SELECT bucket_date::text, user_email, platform, requests, input_tokens, output_tokens,
       cache_creation_tokens, cache_read_tokens, actual_cost::text
FROM export_external_usage_daily('2026-01-02', '2026-01-02')
WHERE user_email LIKE $1`, strings.ToLower(prefix)+"%").Scan(&day, &email, &platform, &requests, &input, &output, &cacheCreation, &cacheRead, &cost))
	require.Equal(t, "2026-01-02", day)
	require.Equal(t, strings.ToLower(user.Email), email)
	require.Equal(t, account.Platform, platform)
	require.Equal(t, []int64{2, 60, 3, 4, 5}, []int64{requests, input, output, cacheCreation, cacheRead})
	require.Equal(t, "1.2500000001", cost, "cost stays an exact decimal")

	var rows int
	require.NoError(t, x.exec.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM export_external_usage_daily('2026-01-03', '2026-01-02') WHERE user_email LIKE $1`,
		strings.ToLower(prefix)+"%").Scan(&rows))
	require.Zero(t, rows, "an inverted window is empty, not an error")
	require.NoError(t, x.exec.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM export_external_usage_daily(NULL, '2026-01-02')`).Scan(&rows))
	require.Zero(t, rows)
}

// user_syncer holds EXECUTE on apply_user_sync only. Disabling through the function must still
// invalidate the user's API key auth cache: that trigger is why direct table grants cannot work.
func TestExternalUsageSyncSQL_ApplyUserSyncAppliesDifferenceWithoutTableGrants(t *testing.T) {
	ctx := context.Background()
	prefix := organizationUsageIntegrationPrefix("user-sync")
	cleanupOrganizationUsageIntegrationData(t, prefix)
	admin, _ := organizationUsageIntegrationUser(t, prefix+"admin@example.com", service.StatusActive)
	keep, _ := organizationUsageIntegrationUser(t, prefix+"Keep@xunyou.com", service.StatusActive)
	gone, goneKey := organizationUsageIntegrationUser(t, prefix+"gone@xunyou.com", service.StatusActive)
	localOff, _ := organizationUsageIntegrationUser(t, prefix+"localoff@xunyou.com", service.StatusDisabled)
	_, err := integrationDB.ExecContext(ctx, `UPDATE users SET role='admin', password_hash='admin-own-hash' WHERE id=$1`, admin.ID)
	require.NoError(t, err)

	x := externalSiteFunctionsTx(t, ctx)
	// The function works on every account of the site; hide everyone else's for this transaction.
	x.mustExec(`UPDATE users SET deleted_at = NOW() WHERE deleted_at IS NULL AND email NOT LIKE $1`, prefix+"%")
	x.mustExec(`INSERT INTO settings (key, value) VALUES ('default_concurrency', '9')
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`)

	whitelist := []string{" " + strings.ToUpper(admin.Email) + " "}
	newEmail := prefix + "New@xunyou.com"
	snapshot := userSyncSnapshot(
		[3]string{admin.Email, "hash-from-primary", "must not reach the admin"},
		[3]string{strings.ToLower(keep.Email), "keep-new-hash", "Keep Renamed"},
		[3]string{localOff.Email, "localoff-hash", "local off"},
		[3]string{"  " + newEmail + " ", "new-hash", "New Person"},
		[3]string{strings.ToUpper(newEmail), "ignored-duplicate", "duplicate of the row above"},
	)

	x.mustExec(`SET LOCAL ROLE user_syncer`)
	for _, table := range []string{"users", "api_keys", "auth_identities", "auth_cache_invalidation_outbox", "external_user_sync_state", "settings"} {
		x.expectDenied(`SELECT 1 FROM ` + table + ` LIMIT 1`)
	}
	x.expectDenied(`UPDATE users SET status='disabled' WHERE id=$1`, gone.ID)

	first := x.applyUserSync(snapshot, whitelist, false)
	require.Equal(t, userSyncResult{
		inserted: 1, disabled: 1, updated: 1,
		disabledEmails: []string{gone.Email}, reactivatedEmails: []string{},
	}, first)

	x.mustExec(`RESET ROLE`)
	var status, passwordHash, username string
	var disabledSource *string
	row := func(id int64) {
		require.NoError(t, x.exec.QueryRowContext(ctx,
			`SELECT status, password_hash, username, disabled_source FROM users WHERE id=$1`, id,
		).Scan(&status, &passwordHash, &username, &disabledSource))
	}
	row(gone.ID)
	require.Equal(t, service.StatusDisabled, status)
	require.Equal(t, "other", *disabledSource)
	var invalidations int
	require.NoError(t, x.exec.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_cache_invalidation_outbox WHERE cache_key = encode(sha256(convert_to($1, 'UTF8')), 'hex')`,
		goneKey.Key).Scan(&invalidations))
	require.Equal(t, 1, invalidations, "a disabled user's key must leave the auth cache")

	row(keep.ID)
	require.Equal(t, []string{service.StatusActive, "keep-new-hash", "Keep Renamed"}, []string{status, passwordHash, username})
	row(admin.ID)
	require.Equal(t, "admin-own-hash", passwordHash, "a whitelisted administrator is never overwritten")
	row(localOff.ID)
	require.Equal(t, service.StatusDisabled, status, "an account disabled on this site stays disabled")

	var newID int64
	var role, signupSource, storedEmail string
	var concurrency int
	var balance float64
	require.NoError(t, x.exec.QueryRowContext(ctx, `
SELECT id, email, role, signup_source, concurrency, balance::float8, password_hash
FROM users WHERE deleted_at IS NULL AND LOWER(email) = LOWER($1)`, newEmail,
	).Scan(&newID, &storedEmail, &role, &signupSource, &concurrency, &balance, &passwordHash))
	require.Equal(t, newEmail, storedEmail)
	require.Equal(t, []string{service.RoleUser, "email", "new-hash"}, []string{role, signupSource, passwordHash})
	require.Equal(t, 9, concurrency, "new accounts take this site's default concurrency")
	require.Zero(t, balance)
	var identities int
	require.NoError(t, x.exec.QueryRowContext(ctx, `
SELECT COUNT(*) FROM auth_identities
WHERE user_id=$1 AND provider_type='email' AND provider_key='email' AND provider_subject=$2 AND verified_at IS NOT NULL`,
		newID, strings.ToLower(newEmail)).Scan(&identities))
	require.Equal(t, 1, identities)

	// The primary site re-enables the account: only what the sync disabled comes back.
	back := userSyncSnapshot(
		[3]string{strings.ToLower(keep.Email), "keep-new-hash", "Keep Renamed"},
		[3]string{localOff.Email, "localoff-hash", "local off"},
		[3]string{newEmail, "new-hash", "New Person"},
		[3]string{gone.Email, "gone-hash", "gone"},
	)
	x.mustExec(`SET LOCAL ROLE user_syncer`)
	second := x.applyUserSync(back, whitelist, false)
	require.Equal(t, userSyncResult{
		reactivated: 1, updated: 1,
		disabledEmails: []string{}, reactivatedEmails: []string{gone.Email},
	}, second)
	require.Equal(t, userSyncResult{disabledEmails: []string{}, reactivatedEmails: []string{}}, x.applyUserSync(back, whitelist, false),
		"an unchanged snapshot changes nothing")

	// An administrator of this site disables the account again; the sync must not undo it.
	x.mustExec(`RESET ROLE`)
	x.mustExec(`UPDATE users SET status='disabled' WHERE id=$1`, gone.ID)
	x.mustExec(`SET LOCAL ROLE user_syncer`)
	require.Zero(t, x.applyUserSync(back, whitelist, false).reactivated)

	x.expectRefused("empty active user snapshot", `SELECT * FROM apply_user_sync('[]'::jsonb, $1::text[])`, pq.Array(whitelist))
	x.expectRefused("snapshot row without email or password_hash",
		`SELECT * FROM apply_user_sync('[{"email":"a@xunyou.com","password_hash":""}]'::jsonb, $1::text[])`, pq.Array(whitelist))
	x.expectRefused("empty site administrator whitelist", `SELECT * FROM apply_user_sync($1::jsonb, '{}'::text[])`, back)
	x.expectRefused("has no account on this site", `SELECT * FROM apply_user_sync($1::jsonb, $2::text[])`, back,
		pq.Array([]string{admin.Email, prefix + "typo@example.com"}))
}

// A snapshot that is cut short, or that comes from the wrong place, would disable most of the site.
// Above the threshold the run changes nothing unless an operator forces it. The threshold is 10% of
// the active accounts with a floor of one, so a site with a handful of accounts is protected too.
func TestExternalUsageSyncSQL_ApplyUserSyncRefusesBulkDisableUnlessForced(t *testing.T) {
	ctx := context.Background()
	prefix := organizationUsageIntegrationPrefix("user-sync-bulk")
	cleanupOrganizationUsageIntegrationData(t, prefix)
	admin, _ := organizationUsageIntegrationUser(t, prefix+"admin@example.com", service.StatusActive)
	emails := make([]string, 0, 30)
	for i := 0; i < 30; i++ {
		user, _ := organizationUsageIntegrationUser(t, fmt.Sprintf("%smember%02d@xunyou.com", prefix, i), service.StatusActive)
		emails = append(emails, user.Email)
	}

	x := externalSiteFunctionsTx(t, ctx)
	x.mustExec(`UPDATE users SET deleted_at = NOW() WHERE deleted_at IS NULL AND email NOT LIKE $1`, prefix+"%")
	whitelist := []string{admin.Email}
	snapshotOf := func(kept []string) string {
		rows := make([][3]string, 0, len(kept))
		for _, email := range kept {
			rows = append(rows, [3]string{email, "h", "u"})
		}
		return userSyncSnapshot(rows...)
	}
	activeMembers := func() int {
		var active int
		require.NoError(t, x.exec.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM users WHERE deleted_at IS NULL AND status='active' AND email LIKE $1`, prefix+"member%").Scan(&active))
		return active
	}
	refused := func(message string, kept []string) {
		t.Helper()
		x.mustExec(`SET LOCAL ROLE user_syncer`)
		x.expectRefused(message, `SELECT * FROM apply_user_sync($1::jsonb, $2::text[])`, snapshotOf(kept), pq.Array(whitelist))
		x.mustExec(`RESET ROLE`)
	}
	disabledBy := func(kept []string, force bool) int {
		t.Helper()
		x.mustExec(`SET LOCAL ROLE user_syncer`)
		disabled := x.applyUserSync(snapshotOf(kept), whitelist, force).disabled
		x.mustExec(`RESET ROLE`)
		return disabled
	}
	reactivateAll := func() {
		x.mustExec(`UPDATE users SET status='active' WHERE deleted_at IS NULL AND email LIKE $1`, prefix+"member%")
	}

	// Thirty active accounts: three may leave in one run, four may not.
	refused("would disable 4 of 30 active accounts", emails[4:])
	require.Equal(t, 30, activeMembers(), "a refused run leaves every account as it was")
	require.Equal(t, 3, disabledBy(emails[3:], false))
	reactivateAll()

	// Five active accounts, the size of a site on trial: one may leave, two may not, and a
	// snapshot that knows none of them cannot disable everyone.
	x.mustExec(`UPDATE users SET deleted_at = NOW() WHERE email = ANY($1)`, pq.Array(emails[5:]))
	stranger := []string{prefix + "stranger@xunyou.com"}
	refused("would disable 5 of 5 active accounts", stranger)
	refused("would disable 2 of 5 active accounts", emails[2:5])
	require.Equal(t, 5, activeMembers(), "a refused run leaves every account as it was")
	require.Equal(t, 1, disabledBy(emails[1:5], false))
	reactivateAll()

	require.Equal(t, 5, disabledBy(stranger, true), "an operator can force a confirmed bulk disable")
}
