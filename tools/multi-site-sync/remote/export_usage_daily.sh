#!/usr/bin/env bash
# 外站（124）用量导出强制命令，对应 SSH 密钥 1。
# 规则见 docs/features/multi-node-usage-sync-design-cn.md §4.2、§6.3。
#
# 部署：与 site.conf 放在同一目录（/opt/xyai-multi-site-sync/，root 所有），专用登录用户的 authorized_keys
# （root 所有，登录用户自己改不了）写：
#   restrict,from="192.168.164.52",command="/opt/xyai-multi-site-sync/export_usage_daily.sh" ssh-ed25519 AAAA... usage-export
#
# 输入：两个日期只从 SSH_ORIGINAL_COMMAND 读取，格式必须严格是 "YYYY-MM-DD YYYY-MM-DD"（闭区间），
#       不接受命令行参数，不读 stdin。本机自测：
#   SSH_ORIGINAL_COMMAND="2026-12-01 2026-12-03" /opt/xyai-multi-site-sync/export_usage_daily.sh
#
# 输出：stdout 一行 JSON：site_id、window_start、window_end、row_count、total_requests、
#       total_actual_cost、rows。金额是十进制字符串。明细与合计出自同一条语句（同一快照）。
#       失败时 stdout 输出 {"status":"error","error":"..."} 并以非 0 退出。
# 退出码：0 成功；2 请求不合规；4 本机配置错误；5 数据库调用失败。
set -euo pipefail
umask 077
export LC_ALL=C
PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

SCRIPT_DIR="$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")"
CONF_FILE="${SCRIPT_DIR}/site.conf"

sanitize() {
    printf '%s' "$1" | tr -c 'A-Za-z0-9 _.,:;@()=<>%/+-' '?' | cut -c1-300
}

fail() {
    local code="$1" message
    message="$(sanitize "$2")"
    printf '{"status":"error","error":"%s"}\n' "$message"
    printf 'export_usage_daily: %s\n' "$message" >&2
    exit "$code"
}

# 只认 KEY=VALUE 行，不执行配置文件。
conf_get() {
    local key="$1" default="${2-}" line value="" found=0
    while IFS= read -r line || [ -n "$line" ]; do
        line="${line%$'\r'}"
        case "$line" in
            "${key}="*) value="${line#*=}"; found=1 ;;
        esac
    done < "$CONF_FILE"
    if [ "$found" -eq 1 ]; then printf '%s' "$value"; else printf '%s' "$default"; fi
}

require_match() {
    local name="$1" value="$2" pattern="$3"
    [[ "$value" =~ $pattern ]] || fail 4 "invalid ${name} in site.conf"
}

[ -r "$CONF_FILE" ] || fail 4 "site.conf is missing or unreadable"

SITE_ID="$(conf_get SITE_ID)"
PSQL_BIN="$(conf_get PSQL_BIN psql)"
PSQL_HOST="$(conf_get PSQL_HOST 127.0.0.1)"
PSQL_PORT="$(conf_get PSQL_PORT 5432)"
PSQL_DATABASE="$(conf_get PSQL_DATABASE)"
DB_USER="$(conf_get USAGE_EXPORTER_USER usage_exporter)"
PASSFILE="$(conf_get PGPASSFILE)"
MAX_WINDOW_DAYS="$(conf_get MAX_WINDOW_DAYS 400)"
STATEMENT_TIMEOUT_MS="$(conf_get STATEMENT_TIMEOUT_MS 120000)"

require_match SITE_ID "$SITE_ID" '^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$'
require_match PSQL_BIN "$PSQL_BIN" '^[A-Za-z0-9_./-]+$'
require_match PSQL_HOST "$PSQL_HOST" '^[A-Za-z0-9_./:-]+$'
require_match PSQL_PORT "$PSQL_PORT" '^[0-9]{1,5}$'
require_match PSQL_DATABASE "$PSQL_DATABASE" '^[A-Za-z0-9_.-]+$'
require_match USAGE_EXPORTER_USER "$DB_USER" '^[A-Za-z0-9_]+$'
require_match MAX_WINDOW_DAYS "$MAX_WINDOW_DAYS" '^[0-9]{1,5}$'
require_match STATEMENT_TIMEOUT_MS "$STATEMENT_TIMEOUT_MS" '^[0-9]{1,9}$'
if [ -n "$PASSFILE" ]; then
    require_match PGPASSFILE "$PASSFILE" '^[A-Za-z0-9_./-]+$'
    export PGPASSFILE="$PASSFILE"
fi

[ "$#" -eq 0 ] || fail 2 "arguments are not accepted; dates come from SSH_ORIGINAL_COMMAND"

request="${SSH_ORIGINAL_COMMAND-}"
request_pattern='^([0-9]{4}-[0-9]{2}-[0-9]{2}) ([0-9]{4}-[0-9]{2}-[0-9]{2})$'
[[ "$request" =~ $request_pattern ]] || fail 2 "expected exactly: YYYY-MM-DD YYYY-MM-DD"
p_start="${BASH_REMATCH[1]}"
p_end="${BASH_REMATCH[2]}"

valid_date() {
    [ "$(date -u -d "$1" +%Y-%m-%d 2>/dev/null || true)" = "$1" ]
}
valid_date "$p_start" || fail 2 "start is not a calendar date"
valid_date "$p_end" || fail 2 "end is not a calendar date"
start_epoch="$(date -u -d "$p_start" +%s)"
end_epoch="$(date -u -d "$p_end" +%s)"
[ "$start_epoch" -le "$end_epoch" ] || fail 2 "start is later than end"
window_days=$(( (end_epoch - start_epoch) / 86400 + 1 ))
[ "$window_days" -le "$MAX_WINDOW_DAYS" ] || fail 2 "window is longer than MAX_WINDOW_DAYS"

read -r -d '' EXPORT_SQL <<'SQL' || true
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;
SELECT jsonb_build_object(
    'site_id', :'site_id'::text,
    'window_start', :'p_start'::text,
    'window_end', :'p_end'::text,
    'row_count', COUNT(*),
    'total_requests', COALESCE(SUM(e.requests), 0),
    'total_actual_cost', COALESCE(SUM(e.actual_cost), 0)::text,
    'rows', COALESCE(jsonb_agg(jsonb_build_object(
        'bucket_date', to_char(e.bucket_date, 'YYYY-MM-DD'),
        'user_email', e.user_email,
        'platform', e.platform,
        'requests', e.requests,
        'input_tokens', e.input_tokens,
        'output_tokens', e.output_tokens,
        'cache_creation_tokens', e.cache_creation_tokens,
        'cache_read_tokens', e.cache_read_tokens,
        'actual_cost', e.actual_cost::text
    ) ORDER BY e.bucket_date, e.user_email, e.platform), '[]'::jsonb)
)::text
FROM export_external_usage_daily(:'p_start'::date, :'p_end'::date) AS e;
COMMIT;
SQL

export PGCONNECT_TIMEOUT=10
export PGAPPNAME=multi-site-usage-export
export PGOPTIONS="-c statement_timeout=${STATEMENT_TIMEOUT_MS}"

rc=0
output="$("$PSQL_BIN" -X -q -A -t -w -v ON_ERROR_STOP=1 -v VERBOSITY=verbose \
    -h "$PSQL_HOST" -p "$PSQL_PORT" -U "$DB_USER" -d "$PSQL_DATABASE" \
    -v site_id="$SITE_ID" -v p_start="$p_start" -v p_end="$p_end" \
    -f <(printf '%s\n' "$EXPORT_SQL") </dev/null 2>&1)" || rc=$?

if [ "$rc" -ne 0 ]; then
    # VERBOSITY=verbose 的报错行形如 "psql:...: ERROR:  42501: message"：严重级别后是冒号加两个空格，
    # SQLSTATE 后是冒号加一个空格。按这个固定分隔识别 SQLSTATE，不依赖严重级别的文字
    # （它随服务端 lc_messages 变化，且 ERROR/FATAL 本身也是 5 个大写字母）；00/01/02 类是提示，不是错误。
    reason="psql exited with status ${rc}"
    state_pattern=':  ([0-9A-Z]{5}): (.*)$'
    while IFS= read -r line; do
        if [[ "$line" =~ $state_pattern ]]; then
            case "${BASH_REMATCH[1]}" in
                00*|01*|02*) continue ;;
            esac
            reason="sqlstate ${BASH_REMATCH[1]}: ${BASH_REMATCH[2]}"
            break
        fi
    done < <(printf '%s\n' "$output")
    fail 5 "$reason"
fi

json_line="$(printf '%s\n' "$output" | grep -m1 '^{' || true)"
[ -n "$json_line" ] || fail 5 "export returned no JSON"
printf '%s\n' "$json_line"
