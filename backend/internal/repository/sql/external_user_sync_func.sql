-- Installed by hand on an external site (e.g. 124), not by the migration runner.
-- Applies the primary site's active-user snapshot to this site. The user_syncer role holds
-- EXECUTE on apply_user_sync and no privilege on any table.
--
-- Why a SECURITY DEFINER function instead of table grants: the triggers on users are not
-- SECURITY DEFINER. enqueue_user_auth_cache_invalidation (migration 184) reads api_keys.key and
-- writes auth_cache_invalidation_outbox as the role running the UPDATE, so a role allowed to
-- update users directly would either fail to disable anyone or need to read plaintext API keys.
--
-- Prerequisite: CREATE ROLE user_syncer LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
-- Run as the role that owns the application tables (not a superuser). Re-run after every change;
-- when the signature changes, DROP FUNCTION the old signature first or an overload stays behind.

CREATE TABLE IF NOT EXISTS external_user_sync_state (
    user_id          BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    disabled_by_sync BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE external_user_sync_state IS '人员同步停用标记：只有 disabled_by_sync 为真的账号会被同步恢复，站点管理员本地停用的账号不受影响。';

-- p_active_users: JSON array of {email, password_hash, username}; extra keys are ignored.
-- p_whitelist_emails: this site's administrators. They are never disabled, restored, created
--   or updated. It must come from this site's own configuration, never from the caller's input:
--   whoever controls it can overwrite an administrator's password through the snapshot.
-- p_force: allow a run that disables more accounts than the bulk-disable threshold.
--
-- Every deliberate refusal is a plain RAISE EXCEPTION (SQLSTATE P0001) whose message starts with
-- "apply_user_sync refused:". remote/apply_user_sync.sh relays the message of a P0001 error to
-- the primary site and hides the text of any other error, so keep refusals free of snapshot data.
CREATE OR REPLACE FUNCTION apply_user_sync(
    p_active_users     JSONB,
    p_whitelist_emails TEXT[],
    p_force            BOOLEAN DEFAULT FALSE
)
RETURNS TABLE (
    inserted_count     INTEGER,
    disabled_count     INTEGER,
    reactivated_count  INTEGER,
    updated_count      INTEGER,
    disabled_emails    TEXT[],
    reactivated_emails TEXT[]
)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_snapshot           JSONB;
    v_whitelist          TEXT[];
    v_missing_admin      TEXT;
    v_disable_ids        BIGINT[];
    v_inserted_ids       BIGINT[];
    v_active_count       INTEGER;
    v_setting            TEXT;
    v_concurrency        INTEGER := 5;
    v_inserted           INTEGER := 0;
    v_disabled           INTEGER := 0;
    v_reactivated        INTEGER := 0;
    v_updated            INTEGER := 0;
    v_disabled_emails    TEXT[] := '{}';
    v_reactivated_emails TEXT[] := '{}';
BEGIN
    -- One run at a time: two overlapping runs would each compute a difference from stale rows.
    PERFORM pg_advisory_xact_lock(hashtextextended('sub2api.apply_user_sync', 0));

    IF p_active_users IS NULL OR jsonb_typeof(p_active_users) <> 'array' THEN
        RAISE EXCEPTION 'apply_user_sync refused: snapshot must be a JSON array';
    END IF;
    IF EXISTS (
        SELECT 1
        FROM jsonb_array_elements(p_active_users) AS x
        WHERE jsonb_typeof(x) <> 'object'
           OR BTRIM(COALESCE(x->>'email', '')) = ''
           OR COALESCE(x->>'password_hash', '') = ''
    ) THEN
        RAISE EXCEPTION 'apply_user_sync refused: snapshot row without email or password_hash';
    END IF;

    -- Normalize once; the first occurrence of a normalized email wins.
    SELECT COALESCE(jsonb_agg(to_jsonb(t)), '[]'::jsonb)
    INTO v_snapshot
    FROM (
        SELECT DISTINCT ON (LOWER(BTRIM(a.x->>'email')))
            LOWER(BTRIM(a.x->>'email')) AS norm_email,
            BTRIM(a.x->>'email')        AS email,
            a.x->>'password_hash'       AS password_hash,
            COALESCE(a.x->>'username', '') AS username
        FROM jsonb_array_elements(p_active_users) WITH ORDINALITY AS a(x, ord)
        ORDER BY LOWER(BTRIM(a.x->>'email')), a.ord
    ) AS t;

    -- An empty or truncated snapshot would otherwise disable every account of this site.
    IF jsonb_array_length(v_snapshot) = 0 THEN
        RAISE EXCEPTION 'apply_user_sync refused: empty active user snapshot';
    END IF;

    SELECT COALESCE(array_agg(DISTINCT LOWER(BTRIM(e))), '{}')
    INTO v_whitelist
    FROM unnest(COALESCE(p_whitelist_emails, '{}')) AS e
    WHERE BTRIM(COALESCE(e, '')) <> '';
    IF cardinality(v_whitelist) = 0 THEN
        RAISE EXCEPTION 'apply_user_sync refused: empty site administrator whitelist';
    END IF;
    -- A mistyped whitelist entry leaves the real administrator unprotected.
    SELECT w INTO v_missing_admin
    FROM unnest(v_whitelist) AS w
    WHERE NOT EXISTS (
        SELECT 1 FROM users u WHERE u.deleted_at IS NULL AND LOWER(BTRIM(u.email)) = w
    )
    ORDER BY w
    LIMIT 1;
    IF v_missing_admin IS NOT NULL THEN
        RAISE EXCEPTION 'apply_user_sync refused: whitelist email % has no account on this site', v_missing_admin
           ;
    END IF;

    SELECT value INTO v_setting FROM settings WHERE key = 'default_concurrency';
    IF v_setting ~ '^[0-9]{1,6}$' AND v_setting::INTEGER > 0 THEN
        v_concurrency := v_setting::INTEGER;
    END IF;

    -- An account that is active again was re-enabled on this site after the sync disabled it.
    -- Drop the marker so a later local disable is not undone.
    UPDATE external_user_sync_state st
    SET disabled_by_sync = FALSE, updated_at = NOW()
    FROM users u
    WHERE u.id = st.user_id
      AND st.disabled_by_sync
      AND (u.status <> 'disabled' OR u.deleted_at IS NOT NULL);

    SELECT COALESCE(array_agg(u.id ORDER BY u.id), '{}')
    INTO v_disable_ids
    FROM users u
    WHERE u.deleted_at IS NULL
      AND u.status = 'active'
      AND LOWER(BTRIM(u.email)) <> ALL (v_whitelist)
      AND NOT EXISTS (
          SELECT 1 FROM jsonb_to_recordset(v_snapshot) AS s(norm_email TEXT)
          WHERE s.norm_email = LOWER(BTRIM(u.email))
      );

    SELECT COUNT(*)::INTEGER
    INTO v_active_count
    FROM users u
    WHERE u.deleted_at IS NULL
      AND u.status = 'active'
      AND LOWER(BTRIM(u.email)) <> ALL (v_whitelist);

    -- The floor is 1, not a fixed head count: on a site with a handful of accounts a fixed floor
    -- would let a snapshot that disables everyone through.
    IF NOT COALESCE(p_force, FALSE)
       AND cardinality(v_disable_ids) > GREATEST(1, FLOOR(v_active_count * 0.10)) THEN
        RAISE EXCEPTION 'apply_user_sync refused: would disable % of % active accounts',
            cardinality(v_disable_ids), v_active_count
            USING HINT = 'Verify the snapshot, then run once with p_force => TRUE.';
    END IF;

    -- Disable accounts that left the snapshot. The users triggers run as this function's owner:
    -- they fill disabled_source and enqueue the auth cache invalidation of every API key.
    WITH changed AS (
        UPDATE users u
        SET status = 'disabled', updated_at = NOW()
        WHERE u.id = ANY (v_disable_ids)
        RETURNING u.id, LOWER(BTRIM(u.email)) AS norm_email
    ), marked AS (
        INSERT INTO external_user_sync_state (user_id, disabled_by_sync, updated_at)
        SELECT c.id, TRUE, NOW() FROM changed c
        ON CONFLICT (user_id) DO UPDATE SET disabled_by_sync = TRUE, updated_at = NOW()
    )
    SELECT COUNT(*)::INTEGER, COALESCE(array_agg(c.norm_email ORDER BY c.norm_email), '{}')
    INTO v_disabled, v_disabled_emails
    FROM changed c;

    -- Restore only what the sync itself disabled.
    WITH changed AS (
        UPDATE users u
        SET status = 'active', updated_at = NOW()
        FROM external_user_sync_state st
        WHERE st.user_id = u.id
          AND st.disabled_by_sync
          AND u.deleted_at IS NULL
          AND u.status = 'disabled'
          AND LOWER(BTRIM(u.email)) <> ALL (v_whitelist)
          AND EXISTS (
              SELECT 1 FROM jsonb_to_recordset(v_snapshot) AS s(norm_email TEXT)
              WHERE s.norm_email = LOWER(BTRIM(u.email))
          )
        RETURNING u.id, LOWER(BTRIM(u.email)) AS norm_email
    ), cleared AS (
        UPDATE external_user_sync_state st
        SET disabled_by_sync = FALSE, updated_at = NOW()
        FROM changed c
        WHERE st.user_id = c.id
    )
    SELECT COUNT(*)::INTEGER, COALESCE(array_agg(c.norm_email ORDER BY c.norm_email), '{}')
    INTO v_reactivated, v_reactivated_emails
    FROM changed c;

    -- Create accounts for snapshot emails this site has never seen. An existing account, even a
    -- disabled one, is left alone. Mirrors userRepository.create: user row plus email identity.
    WITH inserted AS (
        INSERT INTO users (email, password_hash, username, role, admin_permissions, status, signup_source, balance, concurrency)
        SELECT s.email, s.password_hash, s.username, 'user', '[]'::jsonb, 'active', 'email', 0, v_concurrency
        FROM jsonb_to_recordset(v_snapshot) AS s(norm_email TEXT, email TEXT, password_hash TEXT, username TEXT)
        WHERE s.norm_email <> ALL (v_whitelist)
          AND NOT EXISTS (
              SELECT 1 FROM users u WHERE u.deleted_at IS NULL AND LOWER(BTRIM(u.email)) = s.norm_email
          )
        RETURNING id, LOWER(BTRIM(email)) AS norm_email
    ), identities AS (
        INSERT INTO auth_identities (user_id, provider_type, provider_key, provider_subject, verified_at, metadata)
        SELECT i.id, 'email', 'email', i.norm_email, NOW(), '{"source":"user_sync"}'::jsonb
        FROM inserted i
        ON CONFLICT (provider_type, provider_key, provider_subject) DO NOTHING
    )
    SELECT COUNT(*)::INTEGER, COALESCE(array_agg(i.id), '{}')
    INTO v_inserted, v_inserted_ids
    FROM inserted i;

    -- Same rule as ErrAuthIdentityOwnershipConflict: an email identity owned by someone else
    -- must not be silently skipped.
    IF EXISTS (
        SELECT 1
        FROM users u
        JOIN auth_identities ai
          ON ai.provider_type = 'email'
         AND ai.provider_key = 'email'
         AND ai.provider_subject = LOWER(BTRIM(u.email))
        WHERE u.id = ANY (v_inserted_ids)
          AND ai.user_id <> u.id
    ) THEN
        RAISE EXCEPTION 'apply_user_sync: email identity of a new account belongs to another user'
            USING ERRCODE = '23505';
    END IF;

    WITH changed AS (
        UPDATE users u
        SET password_hash = s.password_hash, username = s.username, updated_at = NOW()
        FROM jsonb_to_recordset(v_snapshot) AS s(norm_email TEXT, password_hash TEXT, username TEXT)
        WHERE u.deleted_at IS NULL
          AND u.status = 'active'
          AND LOWER(BTRIM(u.email)) = s.norm_email
          AND s.norm_email <> ALL (v_whitelist)
          AND (u.password_hash IS DISTINCT FROM s.password_hash OR u.username IS DISTINCT FROM s.username)
        RETURNING 1
    )
    SELECT COUNT(*)::INTEGER INTO v_updated FROM changed;

    RETURN QUERY SELECT v_inserted, v_disabled, v_reactivated, v_updated, v_disabled_emails, v_reactivated_emails;
END;
$$;

REVOKE ALL ON FUNCTION apply_user_sync(JSONB, TEXT[], BOOLEAN) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION apply_user_sync(JSONB, TEXT[], BOOLEAN) TO user_syncer;
