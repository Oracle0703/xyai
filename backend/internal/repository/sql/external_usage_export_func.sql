-- Installed by hand on an external site (e.g. 124), not by the migration runner.
-- Exposes daily usage per normalized email and effective platform to the usage_exporter role,
-- which holds EXECUTE on this function and no privilege on any table.
--
-- Prerequisite: CREATE ROLE usage_exporter LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
-- Run as the role that owns the application tables (not a superuser): a SECURITY DEFINER
-- function reads with its owner's privileges.
--
-- The platform expression must stay byte-identical to usageLogEffectivePlatformExpr in
-- backend/internal/repository/usage_log_repo.go; a unit test enforces it.

CREATE OR REPLACE FUNCTION export_external_usage_daily(p_start DATE, p_end DATE)
RETURNS TABLE (
    bucket_date           DATE,
    user_email            TEXT,
    platform              TEXT,
    requests              BIGINT,
    input_tokens          BIGINT,
    output_tokens         BIGINT,
    cache_creation_tokens BIGINT,
    cache_read_tokens     BIGINT,
    actual_cost           DECIMAL(24, 10)
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT
        (ul.created_at AT TIME ZONE 'Asia/Shanghai')::date AS bucket_date,
        LOWER(BTRIM(u.email)) AS user_email,
        COALESCE(
            NULLIF(
                CASE WHEN g.platform = 'composite' THEN a.platform ELSE COALESCE(NULLIF(g.platform,''), a.platform) END,
                ''
            ),
            'unknown'
        ) AS platform,
        COUNT(*)::bigint AS requests,
        COALESCE(SUM(ul.input_tokens), 0)::bigint AS input_tokens,
        COALESCE(SUM(ul.output_tokens), 0)::bigint AS output_tokens,
        COALESCE(SUM(ul.cache_creation_tokens), 0)::bigint AS cache_creation_tokens,
        COALESCE(SUM(ul.cache_read_tokens), 0)::bigint AS cache_read_tokens,
        COALESCE(SUM(ul.actual_cost), 0)::numeric(24, 10) AS actual_cost
    FROM usage_logs ul
    JOIN users u ON u.id = ul.user_id
    LEFT JOIN groups g ON g.id = ul.group_id
    LEFT JOIN accounts a ON a.id = ul.account_id
    WHERE p_start IS NOT NULL
      AND p_end IS NOT NULL
      AND p_start <= p_end
      AND ul.created_at >= (p_start::timestamp AT TIME ZONE 'Asia/Shanghai')
      AND ul.created_at < ((p_end + 1)::timestamp AT TIME ZONE 'Asia/Shanghai')
    GROUP BY 1, 2, 3
    ORDER BY 1, 2, 3;
$$;

REVOKE ALL ON FUNCTION export_external_usage_daily(DATE, DATE) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION export_external_usage_daily(DATE, DATE) TO usage_exporter;
