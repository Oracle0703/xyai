package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The two files under sql/ are installed by hand on external sites, so nothing recompiles them
// when this package changes. These tests are what keeps them in step with the report queries.
func readExternalSiteSQL(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("sql", name))
	require.NoError(t, err)
	return string(body)
}

// The external site computes the platform itself, and the report filters and groups external
// rows by that stored value next to local rows it classifies with usageLogEffectivePlatformExpr.
// If the two drift after an upstream change, one platform silently splits in two.
func TestExternalUsageExportFuncPlatformExpr(t *testing.T) {
	body := readExternalSiteSQL(t, "external_usage_export_func.sql")
	require.Contains(t, body, usageLogEffectivePlatformExpr)
	require.Contains(t, organizationUsagePlatformExpr, usageLogEffectivePlatformExpr)
	require.Contains(t, body, "LOWER(BTRIM(u.email))")
}

func TestExternalSiteFunctionsAreRestrictedDefinerFunctions(t *testing.T) {
	for name, grant := range map[string]string{
		"external_usage_export_func.sql": "GRANT EXECUTE ON FUNCTION export_external_usage_daily(DATE, DATE) TO usage_exporter;",
		"external_user_sync_func.sql":    "GRANT EXECUTE ON FUNCTION apply_user_sync(JSONB, TEXT[], BOOLEAN) TO user_syncer;",
	} {
		body := readExternalSiteSQL(t, name)
		require.Contains(t, body, "SECURITY DEFINER", name)
		// Without a pinned search_path the caller could shadow users or api_keys from pg_temp.
		require.Contains(t, body, "SET search_path = public, pg_temp", name)
		require.Contains(t, body, "FROM PUBLIC;", name)
		require.Contains(t, body, grant, name)
		require.Equal(t, 1, strings.Count(body, "GRANT "), "%s must grant nothing but EXECUTE on its function", name)
	}
}
