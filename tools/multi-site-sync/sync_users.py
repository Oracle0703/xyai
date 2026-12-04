#!/usr/bin/env python3
"""118 侧：把活跃用户快照单向送到外站（124 等），由外站的受限函数按差集落库。

规则见 docs/features/multi-node-usage-sync-design-cn.md §4.3、§7.3。只用标准库，兼容 Python 3.8。

用法（118，cron 每 10 分钟）：
    python3 sync_users.py [--config PATH] [--site SITE_ID] [--export-only] [-v]

    --export-only   只导出并统计快照人数，不连接外站。

118 只能送快照：白名单、apply/dry-run 模式和一次性 force 都只在外站本机配置，本脚本没有对应参数。
快照含 password_hash：只经 stdin 送给 SSH，不写文件、不写日志，错误文本经过脱敏。

发给远端的 stdin 共两行：第 1 行是第 2 行内容的 SHA-256（十六进制），第 2 行是单行 JSON 数组，
元素为 {"norm_email","email","password_hash","username"}。

退出码：0 全部成功；1 至少一个站点失败或被拒绝；2 参数或配置错误；3 另一轮正在运行。
每个站点向 stdout 输出一行 JSON 结果，日志写 stderr。
"""
import argparse
import hashlib
import json
import os
import re
import sys
from typing import Any, Dict, List, Optional, Tuple

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from sync_common import (  # noqa: E402
    DEFAULT_CONFIG_PATH, LOG, Alerter, CommandResult, LockBusy, Psql, Redactor, Runner, SyncError,
    acquire_lock, load_config, lock_path, one_line, run_command, select_sites, setup_logging,
    ssh_argv, ssh_timeout,
)

DOC_REF = "docs/features/multi-node-usage-sync-design-cn.md"
COUNT_FIELDS = ("inserted_count", "disabled_count", "reactivated_count", "updated_count")
EMAIL_LIST_FIELDS = ("disabled_emails", "reactivated_emails")
_SQLSTATE_RE = re.compile(r"^[0-9A-Z]{5}$")

# 规范化邮箱由数据库算（LOWER(BTRIM())），与报表和外站函数的口径一致。
SQL_EXPORT_ACTIVE_USERS = r"""
SELECT COALESCE(jsonb_agg(jsonb_build_object(
    'id', id,
    'norm_email', LOWER(BTRIM(email)),
    'email', email,
    'password_hash', password_hash,
    'username', username
) ORDER BY id), '[]'::jsonb)::text
FROM users
WHERE deleted_at IS NULL AND status = 'active';
"""


class RemoteSyncError(SyncError):
    """外站拒绝或执行失败。status 为 refused 或 error。"""

    def __init__(self, status: str, message: str) -> None:
        super().__init__(message)
        self.status = status


def build_snapshot(raw_rows: Any) -> Tuple[List[Dict[str, str]], Dict[str, int]]:
    """把导出的活跃用户整理成快照：按规范化邮箱去重（保留 id 最小的），跳过空邮箱，按邮箱排序。

    返回 (快照, 统计)。错误消息不带任何字段内容。
    """
    if not isinstance(raw_rows, list):
        raise SyncError("unexpected active user export (not an array)")
    chosen = {}  # type: Dict[str, Tuple[int, Dict[str, str]]]
    duplicates = 0
    skipped_empty = 0
    for row in raw_rows:
        if not isinstance(row, dict):
            raise SyncError("unexpected active user export (row is not an object)")
        user_id = row.get("id")
        norm_email = row.get("norm_email")
        email = row.get("email")
        password_hash = row.get("password_hash")
        username = row.get("username")
        if isinstance(user_id, bool) or not isinstance(user_id, int):
            raise SyncError("unexpected active user export (id is not an integer)")
        if not isinstance(norm_email, str) or not isinstance(email, str) or not isinstance(password_hash, str):
            raise SyncError("unexpected active user export (email or password_hash is not a string)")
        if username is None:
            username = ""
        if not isinstance(username, str):
            raise SyncError("unexpected active user export (username is not a string)")
        norm_email = norm_email.strip(" ").lower()
        if norm_email == "":
            skipped_empty += 1
            continue
        item = {"norm_email": norm_email, "email": email, "password_hash": password_hash, "username": username}
        existing = chosen.get(norm_email)
        if existing is not None:
            duplicates += 1
            if existing[0] <= user_id:
                continue
        chosen[norm_email] = (user_id, item)
    snapshot = [chosen[key][1] for key in sorted(chosen)]
    stats = {"exported": len(raw_rows), "users": len(snapshot), "duplicates": duplicates,
             "skipped_empty": skipped_empty}
    return snapshot, stats


def encode_snapshot(snapshot: List[Dict[str, str]]) -> str:
    """单行 ASCII JSON：控制字符全部转义，外站才能把整行当作一个 COPY 字段。"""
    return json.dumps(snapshot, ensure_ascii=True, separators=(",", ":"), sort_keys=True)


def frame_snapshot(encoded: str) -> str:
    """加上校验行。传输被截断时外站在碰数据库之前就能发现。"""
    digest = hashlib.sha256(encoded.encode("ascii")).hexdigest()
    return "%s\n%s\n" % (digest, encoded)


def parse_remote_result(stdout: str) -> Optional[Dict[str, Any]]:
    """取远端 stdout 里最后一个带 status 的 JSON 对象；没有则返回 None。"""
    for line in reversed((stdout or "").splitlines()):
        line = line.strip()
        if not line.startswith("{"):
            continue
        try:
            data = json.loads(line)
        except ValueError:
            continue
        if isinstance(data, dict) and isinstance(data.get("status"), str):
            return data
    return None


# 外站在调用数据库之前就删掉一次性 force 标志（最多生效一次），失败后不恢复。
FORCE_CONSUMED_NOTE = ("; the one-time force flag on the external site was used up by this run, "
                       "create it again after fixing the cause")


def remote_failure(result: CommandResult, parsed: Optional[Dict[str, Any]], redactor: Redactor) -> RemoteSyncError:
    """把远端失败整理成可记录的错误。远端文本只取限定字段，并先脱敏再截断。"""
    status = "error"
    sqlstate = ""
    reason = ""
    if parsed is not None:
        if parsed.get("status") == "refused":
            status = "refused"
        if isinstance(parsed.get("sqlstate"), str) and _SQLSTATE_RE.match(parsed["sqlstate"]):
            sqlstate = parsed["sqlstate"]
        if isinstance(parsed.get("error"), str):
            reason = one_line(redactor.clean(parsed["error"]), 300)
        elif parsed.get("status") == "ok":
            reason = "remote reported ok but exited non-zero"
    if not reason:
        lines = [line for line in (result.stderr or "").splitlines() if line.strip()]
        reason = one_line(redactor.clean(lines[-1]), 300) if lines else "no error output"
    if parsed is not None and parsed.get("force_consumed") is True:
        reason += FORCE_CONSUMED_NOTE
    return RemoteSyncError(status, "remote user sync %s (exit %d%s): %s" % (
        status, result.returncode, ", sqlstate %s" % sqlstate if sqlstate else "", reason))


def validate_success(parsed: Dict[str, Any]) -> Dict[str, Any]:
    outcome = {}  # type: Dict[str, Any]
    mode = parsed.get("mode")
    if mode not in ("apply", "dry-run"):
        raise RemoteSyncError("error", "remote result has an unknown mode")
    outcome["mode"] = mode
    outcome["forced"] = parsed.get("forced") is True
    for field in COUNT_FIELDS:
        value = parsed.get(field)
        if isinstance(value, bool) or not isinstance(value, int) or value < 0:
            raise RemoteSyncError("error", "remote result has an invalid %s" % field)
        outcome[field] = value
    for field in EMAIL_LIST_FIELDS:
        value = parsed.get(field)
        if not isinstance(value, list) or not all(isinstance(item, str) for item in value):
            raise RemoteSyncError("error", "remote result has an invalid %s" % field)
        outcome[field] = value
    return outcome


class UserSync(object):
    def __init__(self, config: Dict[str, Any], psql: Any, runner: Runner, alerter: Any) -> None:
        self.config = config
        self.psql = psql
        self.runner = runner
        self.alerter = alerter

    def export_snapshot(self) -> Tuple[List[Dict[str, str]], Dict[str, int]]:
        raw = self.psql.run(SQL_EXPORT_ACTIVE_USERS)
        try:
            raw_rows = json.loads(raw.strip() or "[]")
        except ValueError:
            raise SyncError("active user export is not valid JSON") from None
        return build_snapshot(raw_rows)

    def send(self, site: Dict[str, Any], snapshot: List[Dict[str, str]], redactor: Redactor) -> Dict[str, Any]:
        # 不带远端命令：外站 authorized_keys 的强制命令决定执行什么，快照只走 stdin。
        argv = ssh_argv(self.config.get("ssh"), site, site["user_sync_key"])
        result = self.runner(argv, stdin_text=frame_snapshot(encode_snapshot(snapshot)),
                             timeout=ssh_timeout(self.config))
        parsed = parse_remote_result(result.stdout)
        if result.returncode != 0 or parsed is None or parsed.get("status") != "ok":
            raise remote_failure(result, parsed, redactor)
        outcome = validate_success(parsed)
        for field in EMAIL_LIST_FIELDS:  # 远端回来的文本一律先脱敏，再进结果、日志和告警
            outcome[field] = [redactor.clean(item) for item in outcome[field]]
        return outcome

    def run_site(self, site: Dict[str, Any], export_only: bool = False) -> Dict[str, Any]:
        site_id = site["site_id"]
        result = {"site_id": site_id, "status": "failed"}  # type: Dict[str, Any]
        redactor = Redactor()
        try:
            snapshot, stats = self.export_snapshot()
            redactor = Redactor(user["password_hash"] for user in snapshot)
            result["snapshot"] = stats
            if not snapshot:
                raise SyncError("active user snapshot is empty; refusing to send it")
            if export_only:
                result["status"] = "exported"
                return result
            result.update(self.send(site, snapshot, redactor))
        except SyncError as exc:
            failure = getattr(exc, "status", "error")
            message = one_line(redactor.clean(exc), 500)
        except Exception as exc:  # 未预期的异常只报类型名，异常文本可能带出数据
            failure = "error"
            message = "internal error: %s" % type(exc).__name__
        else:
            result["status"] = "ok"
            self.alerter.clear("users:%s:" % site_id)
            if result["mode"] == "dry-run":
                LOG.warning("%s: remote is in dry-run mode, nothing was applied", site_id)
            LOG.info("%s: user sync %s: inserted=%d disabled=%d reactivated=%d updated=%d", site_id,
                     result["mode"], result["inserted_count"], result["disabled_count"],
                     result["reactivated_count"], result["updated_count"])
            return result

        result["failure"] = failure
        result["error"] = message
        LOG.error("%s: user sync %s: %s", site_id, failure, message)
        if not export_only:
            if failure == "refused":
                subject = "%s 人员同步被外站拒绝" % site_id
                hint = ("外站未做任何变更。常见原因：快照为空或校验不符、外站白名单为空、"
                        "本轮待停用人数超过批量停用保护阈值。确认属实的大批量停用，由运维在外站本机"
                        "创建一次性 force 标志文件后等待下一轮。")
            else:
                subject = "%s 人员同步失败" % site_id
                hint = "外站人员状态可能落后于 118：新停用的员工在外站仍可用，直到同步恢复。"
            self.alerter.alert("users:%s:%s" % (site_id, failure), subject,
                               "站点: %s\n错误: %s\n\n%s\n处置见 %s §4.3、§7.3。"
                               % (site_id, message, hint, DOC_REF))
        return result


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Send the active-user snapshot of this site to external sites (one-way).",
        epilog="Whitelist, apply/dry-run mode and force are configured on the external site only. "
               "Rules: %s sections 4.3 and 7.3." % DOC_REF)
    parser.add_argument("--config", default=DEFAULT_CONFIG_PATH, help="config JSON (default: %(default)s)")
    parser.add_argument("--site", help="only this site_id")
    parser.add_argument("--export-only", action="store_true",
                        help="export and count the snapshot without contacting any external site")
    parser.add_argument("-v", "--verbose", action="store_true")
    return parser


def main(argv: Optional[List[str]] = None) -> int:
    args = build_parser().parse_args(argv)
    setup_logging(args.verbose)
    try:
        config = load_config(args.config)
        sites = select_sites(config, args.site)
    except SyncError as exc:
        print("error: %s" % exc, file=sys.stderr)
        return 2
    try:
        lock = acquire_lock(lock_path(config, "sync_users.lock"))
    except LockBusy as exc:
        print("error: %s" % exc, file=sys.stderr)
        return 3
    except OSError as exc:
        print("error: cannot create lock: %s" % (exc.strerror or type(exc).__name__), file=sys.stderr)
        return 2

    sync = UserSync(config, Psql(config["psql"]), run_command,
                    Alerter(config.get("alert"), config.get("state_file")))
    exit_code = 0
    try:
        for site in sites:
            result = sync.run_site(site, export_only=args.export_only)
            print(json.dumps(result, ensure_ascii=False, sort_keys=True))
            if result["status"] == "failed":
                exit_code = 1
    finally:
        if lock is not None:
            lock.close()
    return exit_code


if __name__ == "__main__":
    sys.exit(main())
