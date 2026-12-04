#!/usr/bin/env bash
# 外站（124）人员同步强制命令，对应 SSH 密钥 2。
# 规则见 docs/features/multi-node-usage-sync-design-cn.md §4.3、§7.3。
#
# 部署：与 site.conf 放在同一目录（/opt/sub2api/ops/），专用登录用户的 authorized_keys 写：
#   from="192.168.164.52",command="/opt/sub2api/ops/apply_user_sync.sh",no-port-forwarding,no-X11-forwarding,no-agent-forwarding,no-pty ssh-ed25519 AAAA... user-sync
#
# 118 只能送快照。SSH_ORIGINAL_COMMAND 与命令行参数一律忽略，下面三项只取自本机：
#   白名单        site.conf 的 SITE_ADMIN_WHITELIST（逗号分隔，不能为空）
#   模式          site.conf 的 USER_SYNC_MODE=apply|dry-run（缺省 dry-run；dry-run 在事务内调用后 ROLLBACK）
#   一次性 force  FORCE_FLAG_FILE 指向的标志文件。运维在本机 touch 它，下一轮 apply 用掉并删除；
#                 超过 FORCE_MAX_AGE_SECONDS 的旧标志直接删除、不生效；dry-run 只预览、不消耗。
#                 标志在调用数据库之前删除，保证最多生效一次：此后函数拒绝或数据库失败都不恢复，
#                 失败输出带 "force_consumed":true，需要时重新 touch。
#
# 输入（stdin）：第 1 行是第 2 行内容的 SHA-256（十六进制），第 2 行是单行 JSON 数组（活跃用户快照）。
#   快照含 password_hash：只留在内存里，经 COPY 进入会话级临时表，不写文件、不进进程参数、
#   不出现在 SQL 语句文本里（因此也不进数据库日志）。
#
# 输出：stdout 一行 JSON。
#   成功 {"status":"ok","mode","forced","inserted_count","disabled_count","reactivated_count",
#         "updated_count","disabled_emails","reactivated_emails"}
#   失败 {"status":"refused"|"error","mode","sqlstate","error","force_consumed"}
# 退出码：0 成功；3 被拒绝（输入不合规、白名单为空、另一轮在跑、函数主动拒绝即 SQLSTATE P0001）；
#         4 本机配置错误；5 数据库调用失败。
set -euo pipefail
umask 077
export LC_ALL=C
PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

SCRIPT_DIR="$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")"
CONF_FILE="${SCRIPT_DIR}/site.conf"
MODE="unknown"
FORCE_CONSUMED=false

sanitize() {
    printf '%s' "$1" | tr -c 'A-Za-z0-9 _.,:;@()=<>%/+-' '?' | cut -c1-300
}

# emit_failure STATUS EXIT_CODE SQLSTATE MESSAGE
emit_failure() {
    local message
    message="$(sanitize "$4")"
    printf '{"status":"%s","mode":"%s","sqlstate":"%s","error":"%s","force_consumed":%s}\n' \
        "$1" "$MODE" "$3" "$message" "$FORCE_CONSUMED"
    printf 'apply_user_sync: %s: %s\n' "$1" "$message" >&2
    if [ "$FORCE_CONSUMED" = true ]; then
        printf 'apply_user_sync: the force flag was used up by this run; touch it again if still needed\n' >&2
    fi
    exit "$2"
}
refuse() { emit_failure refused 3 "" "$1"; }
config_error() { emit_failure error 4 "" "$1"; }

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
    [[ "$value" =~ $pattern ]] || config_error "invalid ${name} in site.conf"
}

[ -r "$CONF_FILE" ] || config_error "site.conf is missing or unreadable"

PSQL_BIN="$(conf_get PSQL_BIN psql)"
PSQL_HOST="$(conf_get PSQL_HOST 127.0.0.1)"
PSQL_PORT="$(conf_get PSQL_PORT 5432)"
PSQL_DATABASE="$(conf_get PSQL_DATABASE)"
DB_USER="$(conf_get USER_SYNCER_USER user_syncer)"
PASSFILE="$(conf_get PGPASSFILE)"
STATEMENT_TIMEOUT_MS="$(conf_get STATEMENT_TIMEOUT_MS 120000)"
MAX_SNAPSHOT_BYTES="$(conf_get MAX_SNAPSHOT_BYTES 16777216)"
FORCE_FLAG_FILE="$(conf_get FORCE_FLAG_FILE "${SCRIPT_DIR}/run/user-sync.force")"
FORCE_MAX_AGE_SECONDS="$(conf_get FORCE_MAX_AGE_SECONDS 3600)"
LOCK_FILE="$(conf_get LOCK_FILE "${SCRIPT_DIR}/run/user-sync.lock")"
mode_value="$(conf_get USER_SYNC_MODE dry-run)"
whitelist="$(conf_get SITE_ADMIN_WHITELIST)"
whitelist="${whitelist// /}"

require_match PSQL_BIN "$PSQL_BIN" '^[A-Za-z0-9_./-]+$'
require_match PSQL_HOST "$PSQL_HOST" '^[A-Za-z0-9_./:-]+$'
require_match PSQL_PORT "$PSQL_PORT" '^[0-9]{1,5}$'
require_match PSQL_DATABASE "$PSQL_DATABASE" '^[A-Za-z0-9_.-]+$'
require_match USER_SYNCER_USER "$DB_USER" '^[A-Za-z0-9_]+$'
require_match STATEMENT_TIMEOUT_MS "$STATEMENT_TIMEOUT_MS" '^[0-9]{1,9}$'
require_match MAX_SNAPSHOT_BYTES "$MAX_SNAPSHOT_BYTES" '^[0-9]{1,10}$'
require_match FORCE_FLAG_FILE "$FORCE_FLAG_FILE" '^/[A-Za-z0-9_./-]+$'
require_match FORCE_MAX_AGE_SECONDS "$FORCE_MAX_AGE_SECONDS" '^[0-9]{1,7}$'
require_match LOCK_FILE "$LOCK_FILE" '^/[A-Za-z0-9_./-]+$'
require_match USER_SYNC_MODE "$mode_value" '^(apply|dry-run)$'
MODE="$mode_value"
if [ -n "$PASSFILE" ]; then
    require_match PGPASSFILE "$PASSFILE" '^[A-Za-z0-9_./-]+$'
    export PGPASSFILE="$PASSFILE"
fi

[ -n "$whitelist" ] || refuse "SITE_ADMIN_WHITELIST is empty"
whitelist_pattern='^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+(,[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+)*$'
[[ "$whitelist" =~ $whitelist_pattern ]] || refuse "SITE_ADMIN_WHITELIST is malformed"

# 快照只读进内存。先读校验行，再按上限读正文。
expected_sha=""
IFS= read -r expected_sha || refuse "missing checksum line"
sha_pattern='^[0-9a-f]{64}$'
[[ "$expected_sha" =~ $sha_pattern ]] || refuse "malformed checksum line"
snapshot="$(head -c "$(( MAX_SNAPSHOT_BYTES + 1 ))")"
[ "${#snapshot}" -le "$MAX_SNAPSHOT_BYTES" ] || refuse "snapshot is larger than MAX_SNAPSHOT_BYTES"
[ "${#snapshot}" -ge 2 ] || refuse "snapshot is empty"
case "$snapshot" in
    *$'\n'*|*$'\r'*|*$'\x01'*|*$'\x02'*) refuse "snapshot must be a single line without control characters" ;;
esac
[ "${snapshot:0:1}" = "[" ] && [ "${snapshot: -1}" = "]" ] || refuse "snapshot must be a JSON array"
actual_sha="$(printf '%s' "$snapshot" | sha256sum | cut -d' ' -f1)"
[ "$actual_sha" = "$expected_sha" ] || refuse "snapshot checksum mismatch (truncated or corrupted transfer)"

lock_dir="$(dirname "$LOCK_FILE")"
[ -d "$lock_dir" ] && [ -w "$lock_dir" ] || config_error "lock directory is missing or not writable"
exec 9>>"$LOCK_FILE"
flock -n 9 || refuse "another user sync is running"

# 一次性 force：输入校验通过、拿到锁之后才消耗，避免被一次无效请求白白用掉。
# 在调用数据库之前删除而不是成功之后：删不掉就拒绝运行，标志最多生效一次。
force=false
if [ -e "$FORCE_FLAG_FILE" ] || [ -L "$FORCE_FLAG_FILE" ]; then
    if [ -L "$FORCE_FLAG_FILE" ] || [ ! -f "$FORCE_FLAG_FILE" ]; then
        refuse "force flag must be a regular file"
    fi
    flag_age=$(( $(date +%s) - $(stat -c %Y "$FORCE_FLAG_FILE") ))
    if [ "$flag_age" -lt 0 ] || [ "$flag_age" -gt "$FORCE_MAX_AGE_SECONDS" ]; then
        rm -f -- "$FORCE_FLAG_FILE" || true
        [ ! -e "$FORCE_FLAG_FILE" ] || refuse "cannot remove the stale force flag"
        printf 'apply_user_sync: stale force flag removed and ignored\n' >&2
    else
        force=true
        if [ "$MODE" = "apply" ]; then
            rm -f -- "$FORCE_FLAG_FILE" || true
            [ ! -e "$FORCE_FLAG_FILE" ] || refuse "cannot consume the force flag; refusing to run forced"
            FORCE_CONSUMED=true
        fi
    fi
fi

if [ "$MODE" = "apply" ]; then end_statement="COMMIT;"; else end_statement="ROLLBACK;"; fi

# quote/delimiter 取 JSON 里不可能出现的控制字符，整行就是一个字段。
read -r -d '' APPLY_SQL <<'SQL' || true
BEGIN;
CREATE TEMP TABLE multi_site_user_snapshot (doc text) ON COMMIT DROP;
\copy multi_site_user_snapshot (doc) from pstdin with (format csv, quote e'\x01', delimiter e'\x02')
SELECT jsonb_build_object(
    'status', 'ok'::text,
    'mode', :'mode'::text,
    'forced', :'force'::boolean,
    'inserted_count', r.inserted_count,
    'disabled_count', r.disabled_count,
    'reactivated_count', r.reactivated_count,
    'updated_count', r.updated_count,
    'disabled_emails', to_jsonb(COALESCE(r.disabled_emails, ARRAY[]::text[])),
    'reactivated_emails', to_jsonb(COALESCE(r.reactivated_emails, ARRAY[]::text[]))
)::text
FROM apply_user_sync(
    (SELECT s.doc::jsonb FROM multi_site_user_snapshot s),
    string_to_array(:'whitelist', ','),
    :'force'::boolean
) AS r;
SQL

export PGCONNECT_TIMEOUT=10
export PGAPPNAME=multi-site-user-sync
export PGOPTIONS="-c statement_timeout=${STATEMENT_TIMEOUT_MS}"

# psql 的输出（含报错）只进内存变量，原样不外传：报错上下文里可能带出快照片段。
rc=0
output="$(printf '%s\n' "$snapshot" | "$PSQL_BIN" -X -q -A -t -w -v ON_ERROR_STOP=1 -v VERBOSITY=verbose \
    -h "$PSQL_HOST" -p "$PSQL_PORT" -U "$DB_USER" -d "$PSQL_DATABASE" \
    -v mode="$MODE" -v force="$force" -v whitelist="$whitelist" \
    -f <(printf '%s\n%s\n' "$APPLY_SQL" "$end_statement") 2>&1)" || rc=$?
snapshot=""

if [ "$rc" -ne 0 ]; then
    # VERBOSITY=verbose 的报错行形如 "psql:...: ERROR:  P0001: message"：严重级别后是冒号加两个空格，
    # SQLSTATE 后是冒号加一个空格。按这个固定分隔识别 SQLSTATE，不依赖严重级别的文字
    # （它随服务端 lc_messages 变化，且 ERROR/FATAL 本身也是 5 个大写字母）；00/01/02 类是提示，不是错误。
    # 逐行读用进程替换而不是 here-string：here-string 会把内容写进临时文件。
    sqlstate=""
    message=""
    state_pattern=':  ([0-9A-Z]{5}): (.*)$'
    while IFS= read -r line; do
        if [[ "$line" =~ $state_pattern ]]; then
            case "${BASH_REMATCH[1]}" in
                00*|01*|02*) continue ;;
            esac
            sqlstate="${BASH_REMATCH[1]}"
            message="${BASH_REMATCH[2]}"
            break
        fi
    done < <(printf '%s\n' "$output")
    output=""
    if [ "$sqlstate" = "P0001" ]; then
        # 函数自己 RAISE EXCEPTION 的拒绝理由（空快照、空白名单、批量停用保护等），文本由函数给出。
        emit_failure refused 3 "$sqlstate" "$message"
    fi
    if [ -n "$sqlstate" ]; then
        emit_failure error 5 "$sqlstate" "database error; see the PostgreSQL log on this site"
    fi
    emit_failure error 5 "" "cannot connect to PostgreSQL or run psql (exit ${rc})"
fi

json_line="$(printf '%s\n' "$output" | grep -m1 '^{' || true)"
output=""
[ -n "$json_line" ] || emit_failure error 5 "" "apply_user_sync returned no result"
printf '%s\n' "$json_line"
