#!/usr/bin/env python3
"""118 侧：每日拉取外站（124 等）已封账自然日的用量汇总，替换进本机外站日汇总表。

规则见 docs/features/multi-node-usage-sync-design-cn.md §6。只用标准库，兼容 Python 3.8。

用法（118，cron 每日 01:00 北京时间）：
    python3 sync_external_usage.py [--config PATH] [--site SITE_ID]
        [--from YYYY-MM-DD] [--to YYYY-MM-DD] [--allow-shrink] [--dry-run] [-v]

    --from/--to     手工窗口，必须同时指定 --site。--from 不得在水位之后留缺口，--to 不得晚于昨天。
    --allow-shrink  某天请求数比库内已有的少时仍然替换（124 侧确属有意清理时手工用一次）。
                    必须同时指定 --site、--from 和 --to：放行范围要写明，不落在自动推导的窗口上。
    --dry-run       只拉取、校验和比对，不写库、不记失败、不发告警。

退出码：0 全部成功；1 至少一个站点失败；2 参数或配置错误；3 另一轮正在运行。
每个站点向 stdout 输出一行 JSON 结果，日志写 stderr。
"""
import argparse
import decimal
import json
import os
import re
import sys
from datetime import date, datetime, timedelta
from decimal import Decimal
from typing import Any, Dict, List, Optional, Tuple

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from sync_common import (  # noqa: E402
    DEFAULT_CONFIG_PATH, LOG, Alerter, CommandError, CommandResult, LockBusy, Psql, Runner,
    SyncError, acquire_lock, load_config, lock_path, now_beijing, one_line, parse_date,
    run_command, select_sites, setup_logging, ssh_argv, ssh_timeout,
)

BIGINT_MAX = 2 ** 63 - 1
INT_FIELDS = ("requests", "input_tokens", "output_tokens", "cache_creation_tokens", "cache_read_tokens")
ROW_FIELDS = ("bucket_date", "user_email", "platform") + INT_FIELDS + ("actual_cost",)
TOP_FIELDS = ("site_id", "window_start", "window_end", "row_count", "total_requests", "total_actual_cost", "rows")
# DECIMAL(24, 10)：整数部分最多 14 位，小数最多 10 位，非负，不接受指数写法。
_COST_RE = re.compile(r"^\d{1,14}(\.\d{1,10})?$")
DOC_REF = "docs/features/multi-node-usage-sync-design-cn.md"

SQL_LAST_SYNCED = r"""
SELECT COALESCE(to_char(MAX(window_end), 'YYYY-MM-DD'), '')
FROM external_usage_sync_runs
WHERE site_id = :'site_id' AND status = 'success';
"""

SQL_EXISTING_TOTALS = r"""
SELECT COALESCE(jsonb_object_agg(day, total), '{}'::jsonb)::text
FROM (
    SELECT to_char(bucket_date, 'YYYY-MM-DD') AS day, SUM(requests)::bigint AS total
    FROM external_usage_user_daily_rollups
    WHERE site_id = :'site_id'
      AND bucket_date >= :'window_start'::date
      AND bucket_date <= :'window_end'::date
    GROUP BY bucket_date
) existing;
"""

# 负载经 stdin 以 COPY 进临时表，不出现在语句文本里（不进数据库日志，也没有超长 SQL 字面量）。
# quote/delimiter 取 JSON 里不可能出现的控制字符，整行就是一个字段。
SQL_APPLY = r"""
BEGIN;
CREATE TEMP TABLE multi_site_sync_payload (doc text) ON COMMIT DROP;
\copy multi_site_sync_payload (doc) from pstdin with (format csv, quote e'\x01', delimiter e'\x02')
DELETE FROM external_usage_user_daily_rollups
WHERE site_id = :'site_id'
  AND bucket_date >= :'window_start'::date
  AND bucket_date <= :'window_end'::date;
INSERT INTO external_usage_user_daily_rollups (
    site_id, bucket_date, user_email, platform, requests, input_tokens, output_tokens,
    cache_creation_tokens, cache_read_tokens, actual_cost, synced_at)
SELECT :'site_id', r.bucket_date, r.user_email, r.platform, r.requests, r.input_tokens, r.output_tokens,
    r.cache_creation_tokens, r.cache_read_tokens, r.actual_cost, NOW()
FROM multi_site_sync_payload p,
     jsonb_to_recordset(p.doc::jsonb) AS r(
        bucket_date date, user_email text, platform text, requests bigint, input_tokens bigint,
        output_tokens bigint, cache_creation_tokens bigint, cache_read_tokens bigint,
        actual_cost numeric(24, 10));
SELECT (COUNT(*) = :'row_count'::bigint
        AND COALESCE(SUM(requests), 0) = :'total_requests'::numeric
        AND COALESCE(SUM(actual_cost), 0) = :'total_actual_cost'::numeric) AS verified
FROM external_usage_user_daily_rollups
WHERE site_id = :'site_id'
  AND bucket_date >= :'window_start'::date
  AND bucket_date <= :'window_end'::date \gset
\if :verified
\else
DO $$ BEGIN RAISE EXCEPTION 'external usage post-insert verification failed'; END $$;
\endif
INSERT INTO external_usage_sync_runs (
    site_id, window_start, window_end, row_count, total_requests, total_actual_cost,
    unmatched_emails, status, error_message, started_at, finished_at)
VALUES (:'site_id', :'window_start'::date, :'window_end'::date, :'row_count'::integer,
    :'total_requests'::bigint, :'total_actual_cost'::numeric, 0, 'success', '',
    :'started_at'::timestamptz, NOW())
RETURNING id;
COMMIT;
"""

SQL_RECORD_FAILED = r"""
INSERT INTO external_usage_sync_runs (
    site_id, window_start, window_end, status, error_message, started_at, finished_at)
VALUES (:'site_id', :'window_start'::date, :'window_end'::date, 'failed', :'error_message',
    :'started_at'::timestamptz, NOW())
RETURNING id;
"""

SQL_AUDIT = r"""
WITH unmatched AS (
    SELECT DISTINCT r.user_email
    FROM external_usage_user_daily_rollups r
    WHERE r.site_id = :'site_id'
      AND r.bucket_date >= :'window_start'::date
      AND r.bucket_date <= :'window_end'::date
      AND NOT EXISTS (
          SELECT 1 FROM users u
          WHERE u.deleted_at IS NULL AND u.status = 'active'
            AND LOWER(BTRIM(u.email)) = r.user_email)
), duplicates AS (
    SELECT LOWER(BTRIM(email)) AS norm_email
    FROM users
    WHERE deleted_at IS NULL
    GROUP BY 1
    HAVING COUNT(*) > 1
), updated AS (
    UPDATE external_usage_sync_runs
    SET unmatched_emails = (SELECT COUNT(*) FROM unmatched)
    WHERE id = :'run_id'::bigint
    RETURNING id
)
SELECT jsonb_build_object(
    'unmatched', (SELECT COALESCE(jsonb_agg(user_email ORDER BY user_email), '[]'::jsonb) FROM unmatched),
    'duplicates', (SELECT COALESCE(jsonb_agg(norm_email ORDER BY norm_email), '[]'::jsonb) FROM duplicates),
    'updated_runs', (SELECT COUNT(*) FROM updated)
)::text;
"""


class WindowError(SyncError):
    """手工窗口不合规。属于操作者输入错误：不记失败、不告警。"""


class PayloadError(SyncError):
    pass


class ShrinkError(SyncError):
    pass


def derive_window(yesterday: date, last_synced: Optional[date], first_date: date,
                  manual_from: Optional[date] = None, manual_to: Optional[date] = None) -> Tuple[date, date]:
    """§6.2：返回闭区间 [window_start, window_end]。

    自动：window_end = 昨天，window_start = min(昨天 - 2 天, 上次成功日期或 first_date)。
    手工：--to 不得晚于昨天；--from 不得晚于水位次日（从未成功时不得晚于 first_date），否则留缺口。
    """
    window_end = yesterday if manual_to is None else manual_to
    if window_end > yesterday:
        raise WindowError("--to %s is later than yesterday %s (Asia/Shanghai); only closed days are synced"
                          % (window_end.isoformat(), yesterday.isoformat()))
    if manual_from is None:
        baseline = last_synced if last_synced is not None else first_date
        window_start = min(yesterday - timedelta(days=2), baseline)
        if window_start > window_end:
            window_start = window_end
    else:
        window_start = manual_from
        latest_start = last_synced + timedelta(days=1) if last_synced is not None else first_date
        if window_start > latest_start:
            raise WindowError("--from %s would leave a gap: it must not be later than %s"
                              % (window_start.isoformat(), latest_start.isoformat()))
    if window_start > window_end:
        raise WindowError("--from %s is later than --to %s" % (window_start.isoformat(), window_end.isoformat()))
    return window_start, window_end


def _reject_float(_text: str) -> Any:
    raise PayloadError("payload contains a non-integer number; amounts must be decimal strings")


def _reject_constant(_text: str) -> Any:
    raise PayloadError("payload contains NaN or Infinity")


def _integer(value: Any, name: str, minimum: int) -> int:
    if isinstance(value, bool) or not isinstance(value, int):
        raise PayloadError("%s must be an integer" % name)
    if value < minimum or value > BIGINT_MAX:
        raise PayloadError("%s is out of range" % name)
    return value


def _cost(value: Any, name: str) -> Decimal:
    if not isinstance(value, str) or not _COST_RE.match(value):
        raise PayloadError("%s must be a non-negative decimal string with at most 10 fraction digits" % name)
    return Decimal(value)


def _text(value: Any, name: str) -> str:
    if not isinstance(value, str) or value == "":
        raise PayloadError("%s must be a non-empty string" % name)
    return value


def validate_payload(raw: Any, site_id: str, window_start: date, window_end: date) -> Dict[str, Any]:
    """§6.3：校验 124 导出的 JSON。通过后返回 rows、row_count、total_requests、total_actual_cost。

    合法零用量（row_count == 0、合计为 0、JSON 完整）算成功；截断、合计不符、字段不规范都抛 PayloadError。
    """
    if not isinstance(raw, str) or raw.strip() == "":
        raise PayloadError("empty export output")
    try:
        payload = json.loads(raw, parse_float=_reject_float, parse_constant=_reject_constant)
    except PayloadError:
        raise
    except ValueError:
        raise PayloadError("export output is not complete JSON (truncated or corrupted)") from None
    if not isinstance(payload, dict):
        raise PayloadError("export output must be a JSON object")
    for key in TOP_FIELDS:
        if key not in payload:
            raise PayloadError("export output is missing %s" % key)
    if payload["site_id"] != site_id:
        raise PayloadError("site_id does not match the request")
    if payload["window_start"] != window_start.isoformat() or payload["window_end"] != window_end.isoformat():
        raise PayloadError("window does not match the request")
    row_count = _integer(payload["row_count"], "row_count", 0)
    total_requests = _integer(payload["total_requests"], "total_requests", 0)
    total_cost_text = payload["total_actual_cost"]
    total_cost = _cost(total_cost_text, "total_actual_cost")
    rows = payload["rows"]
    if not isinstance(rows, list):
        raise PayloadError("rows must be an array")

    normalized = []  # type: List[Dict[str, Any]]
    seen = set()
    sum_requests = 0
    with decimal.localcontext() as context:
        context.prec = 80  # 默认 28 位精度在累加 24 位金额时可能舍入
        sum_cost = Decimal(0)
        for index, row in enumerate(rows):
            label = "rows[%d]" % index
            if not isinstance(row, dict):
                raise PayloadError("%s must be an object" % label)
            for key in ROW_FIELDS:
                if key not in row:
                    raise PayloadError("%s is missing %s" % (label, key))
            try:
                bucket = parse_date(row["bucket_date"])
            except ValueError:
                raise PayloadError("%s.bucket_date must be YYYY-MM-DD" % label) from None
            if bucket < window_start or bucket > window_end:
                raise PayloadError("%s.bucket_date is outside the requested window" % label)
            email = _text(row["user_email"], label + ".user_email")
            # 只查空格和 ASCII 大写：非 ASCII 字符的大小写规则以库表 CHECK 为准，Python 与 PostgreSQL 未必一致。
            if email != email.strip(" ") or any("A" <= ch <= "Z" for ch in email):
                raise PayloadError("%s.user_email is not LOWER(BTRIM()) normalized" % label)
            platform = _text(row["platform"], label + ".platform")
            if platform != platform.strip(" "):
                raise PayloadError("%s.platform has surrounding spaces" % label)
            key_tuple = (bucket, email, platform)
            if key_tuple in seen:
                raise PayloadError("%s duplicates an earlier (bucket_date, user_email, platform)" % label)
            seen.add(key_tuple)
            item = {"bucket_date": bucket.isoformat(), "user_email": email, "platform": platform}  # type: Dict[str, Any]
            item["requests"] = _integer(row["requests"], label + ".requests", 1)
            for field in INT_FIELDS[1:]:
                item[field] = _integer(row[field], "%s.%s" % (label, field), 0)
            sum_cost += _cost(row["actual_cost"], label + ".actual_cost")
            item["actual_cost"] = row["actual_cost"]
            sum_requests += item["requests"]
            normalized.append(item)
        if len(normalized) != row_count:
            raise PayloadError("row_count %d does not match %d rows" % (row_count, len(normalized)))
        if sum_requests != total_requests:
            raise PayloadError("total_requests %d does not match the row sum %d" % (total_requests, sum_requests))
        if sum_cost != total_cost:
            raise PayloadError("total_actual_cost %s does not match the row sum %s" % (total_cost, sum_cost))
    return {"rows": normalized, "row_count": row_count, "total_requests": total_requests,
            "total_actual_cost": total_cost_text}


def daily_request_totals(rows: List[Dict[str, Any]]) -> Dict[str, int]:
    totals = {}  # type: Dict[str, int]
    for row in rows:
        totals[row["bucket_date"]] = totals.get(row["bucket_date"], 0) + row["requests"]
    return totals


def find_shrunk_days(existing: Dict[str, int], rows: List[Dict[str, Any]]) -> List[Tuple[str, int, int]]:
    """§6.3「只增不减」：返回请求数比库内已有值少的日期 (日期, 库内, 新值)。"""
    new_totals = daily_request_totals(rows)
    shrunk = []
    for day in sorted(existing):
        old = existing[day]
        new = new_totals.get(day, 0)
        if new < old:
            shrunk.append((day, old, new))
    return shrunk


def encode_rows(rows: List[Dict[str, Any]]) -> str:
    """单行 ASCII JSON：控制字符全部转义，才能安全用于 SQL_APPLY 里的 COPY。"""
    return json.dumps(rows, ensure_ascii=True, separators=(",", ":"), sort_keys=True)


def remote_error_text(result: CommandResult) -> str:
    """导出失败时取远端给的原因：优先 stdout 的 error 字段，其次 stderr 首行。"""
    for line in (result.stdout or "").splitlines():
        try:
            data = json.loads(line)
        except ValueError:
            continue
        if isinstance(data, dict) and isinstance(data.get("error"), str):
            return one_line(data["error"], 200)
    lines = [line for line in (result.stderr or "").splitlines() if line.strip()]
    return one_line(lines[-1], 200) if lines else "no error output"


class UsageSync(object):
    def __init__(self, config: Dict[str, Any], psql: Any, runner: Runner, alerter: Any,
                 now: Any = now_beijing) -> None:
        self.config = config
        self.psql = psql
        self.runner = runner
        self.alerter = alerter
        self.now = now

    def query_last_synced(self, site_id: str) -> Optional[date]:
        text = self.psql.run(SQL_LAST_SYNCED, {"site_id": site_id}).strip()
        if not text:
            return None
        try:
            return parse_date(text)
        except ValueError:
            raise SyncError("unexpected watermark value from external_usage_sync_runs") from None

    def query_existing_totals(self, site_id: str, window_start: date, window_end: date) -> Dict[str, int]:
        text = self.psql.run(SQL_EXISTING_TOTALS, {
            "site_id": site_id, "window_start": window_start.isoformat(), "window_end": window_end.isoformat(),
        }).strip()
        try:
            data = json.loads(text or "{}")
        except ValueError:
            raise SyncError("unexpected existing totals from external_usage_user_daily_rollups") from None
        if not isinstance(data, dict):
            raise SyncError("unexpected existing totals from external_usage_user_daily_rollups")
        return {str(day): _integer(total, "existing total", 0) for day, total in data.items()}

    def fetch(self, site: Dict[str, Any], window_start: date, window_end: date) -> str:
        argv = ssh_argv(self.config.get("ssh"), site, site["usage_export_key"],
                        "%s %s" % (window_start.isoformat(), window_end.isoformat()))
        result = self.runner(argv, stdin_text=None, timeout=ssh_timeout(self.config))
        if result.returncode != 0:
            raise CommandError("usage export over SSH failed (exit %d): %s"
                               % (result.returncode, remote_error_text(result)), returncode=result.returncode)
        return result.stdout

    def apply(self, site_id: str, window_start: date, window_end: date, payload: Dict[str, Any],
              started_at: datetime) -> int:
        output = self.psql.run(SQL_APPLY, {
            "site_id": site_id,
            "window_start": window_start.isoformat(),
            "window_end": window_end.isoformat(),
            "row_count": payload["row_count"],
            "total_requests": payload["total_requests"],
            "total_actual_cost": payload["total_actual_cost"],
            "started_at": started_at.isoformat(),
        }, stdin_text=encode_rows(payload["rows"]) + "\n")
        lines = [line.strip() for line in output.splitlines() if line.strip()]
        if not lines or not lines[-1].isdigit():
            raise SyncError("replace transaction did not return a run id")
        return int(lines[-1])

    def record_failure(self, site_id: str, window_start: date, window_end: date, started_at: datetime,
                       message: str) -> None:
        try:
            self.psql.run(SQL_RECORD_FAILED, {
                "site_id": site_id,
                "window_start": window_start.isoformat(),
                "window_end": window_end.isoformat(),
                "error_message": one_line(message, 500),
                "started_at": started_at.isoformat(),
            })
        except SyncError as exc:
            LOG.error("cannot record failed run for %s: %s", site_id, exc)

    def audit(self, site_id: str, window_start: date, window_end: date, run_id: int) -> Dict[str, List[str]]:
        text = self.psql.run(SQL_AUDIT, {
            "site_id": site_id, "window_start": window_start.isoformat(),
            "window_end": window_end.isoformat(), "run_id": run_id,
        }).strip()
        try:
            data = json.loads(text)
        except ValueError:
            raise SyncError("unexpected audit output") from None
        if not isinstance(data, dict):
            raise SyncError("unexpected audit output")
        return {
            "unmatched": [str(item) for item in data.get("unmatched") or []],
            "duplicates": [str(item) for item in data.get("duplicates") or []],
        }

    def run_site(self, site: Dict[str, Any], manual_from: Optional[date] = None,
                 manual_to: Optional[date] = None, allow_shrink: bool = False,
                 dry_run: bool = False) -> Dict[str, Any]:
        """同步一个站点。WindowError 向上抛（操作者输入错误）；其余失败记录、告警并返回 failed。"""
        site_id = site["site_id"]
        started_at = self.now()
        yesterday = started_at.date() - timedelta(days=1)
        result = {"site_id": site_id, "status": "failed"}  # type: Dict[str, Any]
        failure_key = "usage:%s:failure" % site_id

        try:
            last_synced = self.query_last_synced(site_id)
        except SyncError as exc:
            # 连水位都读不到，说明本机库不可用，失败记录也写不进去，只能告警。
            result["error"] = one_line(exc, 500)
            LOG.error("%s: cannot read watermark: %s", site_id, result["error"])
            if not dry_run:
                self.alerter.alert(failure_key, "%s 外站用量汇总失败" % site_id,
                                   "站点: %s\n错误: %s\n\n读不到本机同步水位，本轮未执行。\n处置见 %s §6。"
                                   % (site_id, result["error"], DOC_REF))
            return result

        window_start, window_end = derive_window(
            yesterday, last_synced, parse_date(site["first_date"]), manual_from, manual_to)
        result["window_start"] = window_start.isoformat()
        result["window_end"] = window_end.isoformat()

        try:
            payload = validate_payload(self.fetch(site, window_start, window_end), site_id, window_start, window_end)
            existing = self.query_existing_totals(site_id, window_start, window_end)
            shrunk = find_shrunk_days(existing, payload["rows"])
            if shrunk:
                result["shrunk_days"] = [{"bucket_date": day, "stored": old, "incoming": new}
                                         for day, old, new in shrunk]
                if not allow_shrink:
                    detail = ", ".join("%s %d->%d" % item for item in shrunk[:10])
                    raise ShrinkError("request totals decreased for %d day(s): %s; "
                                      "kept stored rows (if the cleanup was intended, rerun with "
                                      "--site, --from, --to and --allow-shrink)"
                                      % (len(shrunk), detail))
            result.update(row_count=payload["row_count"], total_requests=payload["total_requests"],
                          total_actual_cost=payload["total_actual_cost"])
            if dry_run:
                result["status"] = "dry-run"
                return result
            run_id = self.apply(site_id, window_start, window_end, payload, started_at)
        except Exception as exc:  # 未预期的异常同样按失败处理：不动旧数据、记失败、告警
            if isinstance(exc, SyncError):
                result["error"] = one_line(exc, 500)
            else:
                result["error"] = one_line("internal error: %s: %s" % (type(exc).__name__, exc), 500)
            LOG.error("%s: sync failed: %s", site_id, result["error"])
            if not dry_run:
                self.record_failure(site_id, window_start, window_end, started_at, result["error"])
                self.alerter.alert(failure_key, "%s 外站用量汇总失败" % site_id,
                                   "站点: %s\n窗口: %s ~ %s\n错误: %s\n\n库内旧数据未被改动，报表页会显示外站汇总延迟或失败。\n处置见 %s §6。"
                                   % (site_id, result["window_start"], result["window_end"], result["error"], DOC_REF))
            return result

        result["status"] = "success"
        result["run_id"] = run_id
        self.alerter.clear(failure_key)
        try:
            audit = self.audit(site_id, window_start, window_end, run_id)
        except SyncError as exc:
            result["audit_error"] = one_line(exc, 300)
            LOG.error("%s: audit failed: %s", site_id, result["audit_error"])
            self.alerter.alert("usage:%s:audit-error" % site_id, "%s 外站用量汇总后核查未完成" % site_id,
                               "站点: %s\n窗口: %s ~ %s\n本轮数据已落库，但核查查询失败: %s"
                               % (site_id, result["window_start"], result["window_end"], result["audit_error"]))
            return result
        result["unmatched_emails"] = audit["unmatched"]
        result["duplicate_emails"] = audit["duplicates"]
        if audit["unmatched"] or audit["duplicates"]:
            self.alerter.alert(
                "usage:%s:audit" % site_id, "%s 外站用量汇总核查发现异常" % site_id,
                "站点: %s\n窗口: %s ~ %s\n\n"
                "外站有用量、但在 118 不存在或非活跃的邮箱（%d 个，这部分用量不计入报表）:\n%s\n\n"
                "118 上规范化后重复的邮箱（%d 个）:\n%s\n\n处置见 %s §6.4、§7.4。"
                % (site_id, result["window_start"], result["window_end"],
                   len(audit["unmatched"]), "\n".join(audit["unmatched"]) or "(无)",
                   len(audit["duplicates"]), "\n".join(audit["duplicates"]) or "(无)", DOC_REF))
        return result


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Pull closed-day usage rollups from external sites into this site's report tables.",
        epilog="Rules: %s section 6." % DOC_REF)
    parser.add_argument("--config", default=DEFAULT_CONFIG_PATH, help="config JSON (default: %(default)s)")
    parser.add_argument("--site", help="only this site_id")
    parser.add_argument("--from", dest="date_from", metavar="YYYY-MM-DD",
                        help="manual window start; must not leave a gap after the watermark (needs --site)")
    parser.add_argument("--to", dest="date_to", metavar="YYYY-MM-DD",
                        help="manual window end; must not be later than yesterday (needs --site)")
    parser.add_argument("--allow-shrink", action="store_true",
                        help="replace even if a day's request total decreased (needs --site, --from and --to)")
    parser.add_argument("--dry-run", action="store_true", help="fetch, validate and compare only; write nothing")
    parser.add_argument("-v", "--verbose", action="store_true")
    return parser


def main(argv: Optional[List[str]] = None) -> int:
    args = build_parser().parse_args(argv)
    setup_logging(args.verbose)
    try:
        config = load_config(args.config)
        sites = select_sites(config, args.site)
        manual_from = parse_date(args.date_from) if args.date_from else None
        manual_to = parse_date(args.date_to) if args.date_to else None
    except SyncError as exc:
        print("error: %s" % exc, file=sys.stderr)
        return 2
    except ValueError:
        print("error: --from/--to must be YYYY-MM-DD", file=sys.stderr)
        return 2
    if (manual_from or manual_to or args.allow_shrink) and not args.site:
        print("error: --from, --to and --allow-shrink require --site", file=sys.stderr)
        return 2
    if args.allow_shrink and not (manual_from and manual_to):
        print("error: --allow-shrink requires both --from and --to", file=sys.stderr)
        return 2
    try:
        lock = acquire_lock(lock_path(config, "sync_external_usage.lock"))
    except LockBusy as exc:
        print("error: %s" % exc, file=sys.stderr)
        return 3
    except OSError as exc:
        print("error: cannot create lock: %s" % (exc.strerror or type(exc).__name__), file=sys.stderr)
        return 2

    sync = UsageSync(config, Psql(config["psql"]), run_command,
                     Alerter(config.get("alert"), config.get("state_file")))
    exit_code = 0
    try:
        for site in sites:
            try:
                result = sync.run_site(site, manual_from, manual_to, args.allow_shrink, args.dry_run)
            except WindowError as exc:
                print("error: %s" % exc, file=sys.stderr)
                return 2
            print(json.dumps(result, ensure_ascii=False, sort_keys=True))
            if result["status"] == "failed":
                exit_code = 1
    finally:
        if lock is not None:
            lock.close()
    return exit_code


if __name__ == "__main__":
    sys.exit(main())
