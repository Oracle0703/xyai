-- Daily usage of independently deployed sites, merged only into /admin/organization-usage.
-- Rows are keyed by normalized email because user ids differ between sites. Nothing here is
-- written to usage_logs or usage_user_daily_rollups, so the local rollup reconcile never sees it.

CREATE TABLE IF NOT EXISTS external_usage_user_daily_rollups (
    site_id               TEXT NOT NULL,
    bucket_date           DATE NOT NULL,
    user_email            TEXT NOT NULL,
    platform              TEXT NOT NULL,
    requests              BIGINT NOT NULL,
    input_tokens          BIGINT NOT NULL,
    output_tokens         BIGINT NOT NULL,
    cache_creation_tokens BIGINT NOT NULL,
    cache_read_tokens     BIGINT NOT NULL,
    actual_cost           DECIMAL(24, 10) NOT NULL,
    synced_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (site_id, bucket_date, user_email, platform),
    CHECK (site_id <> '' AND site_id = BTRIM(site_id)),
    CHECK (user_email <> '' AND user_email = LOWER(BTRIM(user_email))),
    CHECK (platform <> '' AND platform = BTRIM(platform)),
    CHECK (requests > 0),
    CHECK (input_tokens >= 0 AND output_tokens >= 0 AND cache_creation_tokens >= 0 AND cache_read_tokens >= 0),
    CHECK (actual_cost >= 0)
);

CREATE INDEX IF NOT EXISTS idx_external_usage_daily_date_email
    ON external_usage_user_daily_rollups (bucket_date, user_email);

COMMENT ON TABLE external_usage_user_daily_rollups IS '外部独立站点的北京时间自然日 × 规范化邮箱 × 有效平台用量汇总，供组织用量报表合并统计。';
COMMENT ON COLUMN external_usage_user_daily_rollups.site_id IS '外部站点唯一标识，如 site-124。';
COMMENT ON COLUMN external_usage_user_daily_rollups.bucket_date IS 'Asia/Shanghai 自然日。';
COMMENT ON COLUMN external_usage_user_daily_rollups.user_email IS 'LOWER(BTRIM(email)) 规范化后的用户邮箱。';
COMMENT ON COLUMN external_usage_user_daily_rollups.platform IS '外部站点按 usageLogEffectivePlatformExpr 预计算的有效平台名，空值规范为 unknown。';

CREATE TABLE IF NOT EXISTS external_usage_sync_runs (
    id                 BIGSERIAL PRIMARY KEY,
    site_id            TEXT NOT NULL,
    window_start       DATE NOT NULL,
    window_end         DATE NOT NULL,
    row_count          INTEGER NOT NULL DEFAULT 0,
    total_requests     BIGINT NOT NULL DEFAULT 0,
    total_actual_cost  DECIMAL(24, 10) NOT NULL DEFAULT 0,
    unmatched_emails   INTEGER NOT NULL DEFAULT 0,
    status             TEXT NOT NULL CHECK (status IN ('success', 'failed')),
    error_message      TEXT NOT NULL DEFAULT '',
    started_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_external_usage_sync_runs_site_started
    ON external_usage_sync_runs (site_id, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_external_usage_sync_runs_site_success_end
    ON external_usage_sync_runs (site_id, window_end DESC)
    WHERE status = 'success';

COMMENT ON TABLE external_usage_sync_runs IS '外部站点用量定时汇总任务执行审计、动态续传水位与报表同步状态来源。';
