"""tools/multi-site-sync 的单元测试。

运行：python -m unittest discover -s tools/multi-site-sync -p "test_*.py" -v

不连真实数据库和网络：psql 与 SSH 都换成替身。remote/ 下两个强制命令脚本用假 psql 实跑，
本机没有 bash 或缺所需工具（如 Windows 上的 flock）时这部分自动跳过。
"""
import ast
import contextlib
import hashlib
import io
import json
import logging
import os
import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from datetime import datetime, timedelta, timezone
from decimal import Decimal
from unittest import mock

HERE = os.path.dirname(os.path.abspath(__file__))
if HERE not in sys.path:
    sys.path.insert(0, HERE)

import sync_common as common  # noqa: E402
import sync_external_usage as usage  # noqa: E402
import sync_users as users  # noqa: E402

D = common.parse_date
REMOTE_DIR = os.path.join(HERE, "remote")

YESTERDAY = D("2026-12-10")
FIRST_DATE = D("2026-12-02")
NOW = datetime(2026, 12, 11, 1, 0, tzinfo=common.BEIJING)  # 01:00 北京时间，昨天是 12-10
WINDOW_START = D("2026-12-08")
WINDOW_END = D("2026-12-10")

SITE = {
    "site_id": "site-124",
    "first_date": "2026-12-02",
    "ssh_host": "192.0.2.10",
    "ssh_port": 32333,
    "ssh_user": "syncuser",
    "usage_export_key": "/keys/usage-export",
    "user_sync_key": "/keys/user-sync",
}
CONFIG = {
    "psql": {"command": ["psql", "-d", "testdb"]},
    "ssh": {"command": ["ssh"], "timeout_seconds": 30},
    "sites": [SITE],
}

# 全是编造的值。HASH_A 形似 bcrypt；HASH_B 不像哈希，只能靠精确替换；FOREIGN_HASH 不在快照里，只能靠形状识别。
HASH_A = "$2a$10$" + "abcdefghijklmnopqrstuv" + "ABCDEFGHIJKLMNOPQRSTUVWXYZ01234"
HASH_B = "legacy:" + "0123456789abcdef" * 2
FOREIGN_HASH = "$2b$12$" + "zyxwvutsrqponmlkjihgfe" + "ZYXWVUTSRQPONMLKJIHGFEDCBA98765"
SECRETS = (HASH_A, HASH_B, FOREIGN_HASH)

ACTIVE_USERS = [
    {"id": 7, "norm_email": "bob@example.com", "email": "Bob@Example.com", "password_hash": HASH_B, "username": "bob"},
    {"id": 3, "norm_email": "alice@example.com", "email": "alice@example.com", "password_hash": HASH_A,
     "username": "alice"},
]


def usage_row(day, email, platform="anthropic", requests=1, cost="0.1000000000", tokens=0):
    return {"bucket_date": day, "user_email": email, "platform": platform, "requests": requests,
            "input_tokens": tokens, "output_tokens": tokens, "cache_creation_tokens": 0, "cache_read_tokens": 0,
            "actual_cost": cost}


def export_doc(rows, start="2026-12-08", end="2026-12-10", site_id="site-124", **overrides):
    total = Decimal(0)
    for row in rows:
        total += Decimal(row["actual_cost"])
    doc = {"site_id": site_id, "window_start": start, "window_end": end, "row_count": len(rows),
           "total_requests": sum(row["requests"] for row in rows), "total_actual_cost": format(total, "f"),
           "rows": rows}
    doc.update(overrides)
    return doc


def export_json(rows, **kwargs):
    return json.dumps(export_doc(rows, **kwargs))


def default_rows():
    return [
        usage_row("2026-12-08", "alice@example.com", "anthropic", 3, "1.2500000000", 120),
        usage_row("2026-12-09", "alice@example.com", "openai", 2, "0.1000000000", 40),
        usage_row("2026-12-10", "bob@example.com", "anthropic", 5, "0.2000000000", 75),
    ]


class LogCapture(logging.Handler):
    def __init__(self):
        logging.Handler.__init__(self, level=logging.DEBUG)
        self.lines = []

    def emit(self, record):
        self.lines.append(self.format(record))

    def text(self):
        return "\n".join(self.lines)


class QuietLogs(unittest.TestCase):
    """把脚本日志收进内存：既不刷屏，也方便断言日志里没有不该出现的内容。"""

    def setUp(self):
        super(QuietLogs, self).setUp()
        self.log = LogCapture()
        logger = common.LOG
        previous = (logger.level, logger.propagate)
        logger.addHandler(self.log)
        logger.setLevel(logging.DEBUG)
        logger.propagate = False

        def restore():
            logger.removeHandler(self.log)
            logger.setLevel(previous[0])
            logger.propagate = previous[1]

        self.addCleanup(restore)


class FakePsql(object):
    """按脚本常量分发的 psql 替身。顺带核对每个 :'name' 占位符都有同名变量，反之亦然。"""

    def __init__(self, responses):
        self.responses = responses
        self.calls = []
        self.problems = []

    def run(self, script, variables=None, stdin_text=None):
        variables = dict(variables or {})
        placeholders = set(re.findall(r":'([a-z_]+)'", script))
        if placeholders != set(variables):
            self.problems.append("placeholders %s != variables %s" % (sorted(placeholders), sorted(variables)))
        self.calls.append((script, variables, stdin_text))
        response = self.responses.get(script, "")
        if isinstance(response, Exception):
            raise response
        return response

    def scripts(self):
        return [call[0] for call in self.calls]

    def call(self, script):
        matches = [call for call in self.calls if call[0] is script]
        if len(matches) != 1:
            raise AssertionError("expected exactly one call of the script, got %d" % len(matches))
        return matches[0]


class FakeRunner(object):
    def __init__(self, behavior):
        self.behavior = behavior
        self.calls = []

    def __call__(self, argv, stdin_text=None, timeout=None, env=None):
        self.calls.append({"argv": list(argv), "stdin": stdin_text, "timeout": timeout})
        if isinstance(self.behavior, Exception):
            raise self.behavior
        if callable(self.behavior):
            return self.behavior(argv, stdin_text)
        return self.behavior


class RecordingAlerter(object):
    def __init__(self):
        self.sent = []
        self.cleared = []

    def alert(self, key, subject, body):
        self.sent.append((key, subject, body))
        return True

    def clear(self, prefix):
        self.cleared.append(prefix)

    def keys(self):
        return [item[0] for item in self.sent]


# --------------------------------------------------------------------------- 窗口推导（§6.2）

class WindowTests(unittest.TestCase):
    def test_daily_run_refreshes_the_last_three_days(self):
        self.assertEqual(usage.derive_window(YESTERDAY, D("2026-12-09"), FIRST_DATE), (D("2026-12-08"), YESTERDAY))

    def test_rerun_on_the_same_day_still_covers_three_days(self):
        self.assertEqual(usage.derive_window(YESTERDAY, YESTERDAY, FIRST_DATE), (D("2026-12-08"), YESTERDAY))

    def test_first_run_starts_at_first_date(self):
        self.assertEqual(usage.derive_window(YESTERDAY, None, FIRST_DATE), (FIRST_DATE, YESTERDAY))

    def test_first_run_of_a_brand_new_site_still_covers_three_days(self):
        self.assertEqual(usage.derive_window(YESTERDAY, None, YESTERDAY), (D("2026-12-08"), YESTERDAY))

    def test_resume_after_consecutive_failures_backfills_from_the_watermark(self):
        start, end = usage.derive_window(YESTERDAY, D("2026-12-03"), FIRST_DATE)
        self.assertEqual((start, end), (D("2026-12-03"), YESTERDAY))
        self.assertEqual((end - start).days + 1, 8)

    def test_manual_from_must_not_leave_a_gap_after_the_watermark(self):
        last = D("2026-12-05")
        with self.assertRaises(usage.WindowError) as caught:
            usage.derive_window(YESTERDAY, last, FIRST_DATE, manual_from=D("2026-12-07"))
        self.assertIn("2026-12-06", str(caught.exception))
        self.assertEqual(usage.derive_window(YESTERDAY, last, FIRST_DATE, manual_from=D("2026-12-06")),
                         (D("2026-12-06"), YESTERDAY))
        self.assertEqual(usage.derive_window(YESTERDAY, last, FIRST_DATE, manual_from=D("2026-12-02")),
                         (D("2026-12-02"), YESTERDAY))

    def test_manual_from_before_any_success_must_not_skip_first_date(self):
        with self.assertRaises(usage.WindowError):
            usage.derive_window(YESTERDAY, None, FIRST_DATE, manual_from=D("2026-12-03"))
        self.assertEqual(usage.derive_window(YESTERDAY, None, FIRST_DATE, manual_from=FIRST_DATE),
                         (FIRST_DATE, YESTERDAY))

    def test_to_must_not_be_later_than_yesterday(self):
        today = YESTERDAY + timedelta(days=1)
        for manual_from in (None, D("2026-12-06")):
            for manual_to in (today, today + timedelta(days=30)):
                with self.assertRaises(usage.WindowError):
                    usage.derive_window(YESTERDAY, D("2026-12-05"), FIRST_DATE, manual_from, manual_to)
        self.assertEqual(usage.derive_window(YESTERDAY, D("2026-12-05"), FIRST_DATE, D("2026-12-06"), YESTERDAY),
                         (D("2026-12-06"), YESTERDAY))

    def test_from_later_than_to_is_rejected(self):
        with self.assertRaises(usage.WindowError):
            usage.derive_window(YESTERDAY, D("2026-12-09"), FIRST_DATE, D("2026-12-08"), D("2026-12-07"))

    def test_to_without_from_never_starts_after_the_end(self):
        self.assertEqual(usage.derive_window(YESTERDAY, D("2026-12-09"), FIRST_DATE, None, D("2026-12-05")),
                         (D("2026-12-05"), D("2026-12-05")))

    def test_clock_is_fixed_utc_plus_eight(self):
        self.assertEqual(common.now_beijing().utcoffset(), timedelta(hours=8))
        late_evening_utc = datetime(2026, 12, 10, 16, 30, tzinfo=timezone.utc).astimezone(common.BEIJING)
        self.assertEqual(late_evening_utc.date(), D("2026-12-11"))

    def test_parse_date_is_strict(self):
        self.assertEqual(D("2026-12-02").isoformat(), "2026-12-02")
        for bad in ("2026-2-3", "2026-12-02 ", "20261202", "2026-02-30", "2026-12-02T00:00:00", "", None, 20261202):
            with self.assertRaises(ValueError):
                D(bad)


# --------------------------------------------------------------------------- 负载校验（§6.3）

class PayloadTests(unittest.TestCase):
    def validate(self, doc):
        raw = doc if isinstance(doc, str) else json.dumps(doc)
        return usage.validate_payload(raw, "site-124", WINDOW_START, WINDOW_END)

    def assertRejected(self, doc, fragment=None):
        with self.assertRaises(usage.PayloadError) as caught:
            self.validate(doc)
        if fragment:
            self.assertIn(fragment, str(caught.exception))

    def test_valid_payload_is_returned_normalized(self):
        result = self.validate(export_doc(default_rows()))
        self.assertEqual(result["row_count"], 3)
        self.assertEqual(result["total_requests"], 10)
        self.assertEqual(result["total_actual_cost"], "1.5500000000")
        self.assertEqual(result["rows"], default_rows())

    def test_legitimate_zero_usage_is_valid(self):
        for zero in ("0", "0.0000000000"):
            result = self.validate(export_doc([], total_actual_cost=zero))
            self.assertEqual((result["rows"], result["row_count"], result["total_requests"]), ([], 0, 0))

    def test_row_count_mismatch(self):
        self.assertRejected(export_doc(default_rows(), row_count=4), "row_count")
        self.assertRejected(export_doc([], row_count=1), "row_count")

    def test_total_requests_mismatch(self):
        self.assertRejected(export_doc(default_rows(), total_requests=11), "total_requests")

    def test_total_cost_mismatch_by_one_unit_in_the_last_place(self):
        self.assertRejected(export_doc(default_rows(), total_actual_cost="1.5500000001"), "total_actual_cost")
        self.assertRejected(export_doc(default_rows(), total_actual_cost="1.5499999999"), "total_actual_cost")

    def test_rows_dropped_in_transit_are_detected(self):
        doc = export_doc(default_rows())
        doc["rows"] = doc["rows"][:-1]
        self.assertRejected(doc, "row_count")

    def test_truncated_json_is_rejected(self):
        raw = export_json(default_rows())
        for cut in (1, 20, len(raw) // 2, len(raw) - 1):
            self.assertRejected(raw[:cut], "truncated")
        for empty in ("", "   ", "\n"):
            self.assertRejected(empty, "empty")

    def test_non_object_output_is_rejected(self):
        self.assertRejected("[]", "JSON object")
        self.assertRejected('"ok"', "JSON object")
        doc = export_doc(default_rows())
        del doc["total_requests"]
        self.assertRejected(doc, "missing total_requests")
        doc = export_doc([])
        doc["rows"] = {}
        self.assertRejected(doc, "rows must be an array")

    def test_site_and_window_must_match_the_request(self):
        self.assertRejected(export_doc(default_rows(), site_id="site-125"), "site_id")
        self.assertRejected(export_doc(default_rows(), start="2026-12-07"), "window")
        self.assertRejected(export_doc(default_rows(), end="2026-12-11"), "window")

    def test_decimal_sum_is_exact_where_float_is_not(self):
        rows = [usage_row("2026-12-08", "a@example.com", cost="0.1"),
                usage_row("2026-12-08", "b@example.com", cost="0.2")]
        self.assertNotEqual(0.1 + 0.2, 0.3)
        self.assertEqual(self.validate(export_doc(rows, total_actual_cost="0.3"))["total_actual_cost"], "0.3")
        self.assertEqual(self.validate(export_doc(rows, total_actual_cost="0.3000000000"))["row_count"], 2)

    def test_decimal_boundaries(self):
        biggest = "99999999999999.9999999999"  # DECIMAL(24, 10) 的上限
        self.validate(export_doc([usage_row("2026-12-08", "a@example.com", cost=biggest)]))
        halves = [usage_row("2026-12-08", "a@example.com", cost="49999999999999.9999999999"),
                  usage_row("2026-12-08", "b@example.com", cost="50000000000000.0000000000")]
        self.assertEqual(self.validate(export_doc(halves))["total_actual_cost"], biggest)
        smallest = [usage_row("2026-12-08", "a@example.com", cost="0.0000000001"),
                    usage_row("2026-12-09", "a@example.com", cost="0.0000000001")]
        self.assertEqual(self.validate(export_doc(smallest))["total_actual_cost"], "0.0000000002")

    def test_malformed_amounts_are_rejected(self):
        for bad in ("0.00000000001", "100000000000000", "-1.0", "1e-5", "1.", ".5", " 1.0", "1,5", "NaN",
                    "Infinity", "", 1, None, True):
            doc = export_doc([usage_row("2026-12-08", "a@example.com", cost="1.0")])
            doc["rows"][0]["actual_cost"] = bad
            self.assertRejected(doc, "actual_cost")
        self.assertRejected(export_doc([], total_actual_cost=0), "total_actual_cost")

    def test_floats_never_reach_the_comparison(self):
        doc = export_doc([usage_row("2026-12-08", "a@example.com", cost="0.5")])
        doc["rows"][0]["actual_cost"] = 0.5
        self.assertRejected(doc, "non-integer number")
        self.assertRejected(export_doc([], total_actual_cost=0.0), "non-integer number")
        self.assertRejected(export_doc([], total_requests=float("nan")), "NaN")
        self.assertRejected(export_doc(default_rows(), total_requests=10.0), "non-integer number")

    def test_integer_fields_are_checked(self):
        for field, bad in (("requests", 0), ("requests", -1), ("requests", True), ("requests", "3"),
                           ("requests", 2 ** 63), ("input_tokens", -1), ("output_tokens", None),
                           ("cache_read_tokens", "0"), ("cache_creation_tokens", False)):
            doc = export_doc(default_rows())
            doc["rows"][0][field] = bad
            self.assertRejected(doc, field)

    def test_rows_must_be_inside_the_window_and_well_formed(self):
        for day in ("2026-12-07", "2026-12-11", "2026-02-30", "12/08/2026", 20261208):
            doc = export_doc(default_rows())
            doc["rows"][0]["bucket_date"] = day
            self.assertRejected(doc, "bucket_date")
        doc = export_doc(default_rows())
        del doc["rows"][1]["platform"]
        self.assertRejected(doc, "rows[1] is missing platform")
        doc = export_doc(default_rows())
        doc["rows"][2] = ["2026-12-10"]
        self.assertRejected(doc, "rows[2] must be an object")

    def test_emails_must_already_be_normalized(self):
        for bad in ("Alice@example.com", " alice@example.com", "alice@example.com ", "alice@EXAMPLE.com", "", None):
            doc = export_doc(default_rows())
            doc["rows"][0]["user_email"] = bad
            self.assertRejected(doc, "user_email")
        for bad in (" anthropic", "openai ", "", 5):
            doc = export_doc(default_rows())
            doc["rows"][0]["platform"] = bad
            self.assertRejected(doc, "platform")

    def test_duplicate_keys_are_rejected(self):
        rows = [usage_row("2026-12-08", "a@example.com", "anthropic"),
                usage_row("2026-12-08", "a@example.com", "anthropic")]
        self.assertRejected(export_doc(rows), "duplicates")

    def test_error_text_never_quotes_row_content(self):
        doc = export_doc(default_rows(), total_requests=11)
        with self.assertRaises(usage.PayloadError) as caught:
            self.validate(doc)
        self.assertNotIn("example.com", str(caught.exception))


# --------------------------------------------------------------------------- 只增不减（§6.3、E11）

class ShrinkGuardTests(unittest.TestCase):
    def test_growth_and_new_days_pass(self):
        existing = {"2026-12-08": 3, "2026-12-09": 2}
        self.assertEqual(usage.find_shrunk_days(existing, default_rows()), [])
        self.assertEqual(usage.find_shrunk_days({}, default_rows()), [])
        self.assertEqual(usage.find_shrunk_days({}, []), [])

    def test_a_smaller_day_is_reported(self):
        existing = {"2026-12-08": 3, "2026-12-09": 4, "2026-12-10": 5}
        self.assertEqual(usage.find_shrunk_days(existing, default_rows()), [("2026-12-09", 4, 2)])

    def test_a_day_that_disappeared_is_reported(self):
        rows = [row for row in default_rows() if row["bucket_date"] != "2026-12-09"]
        self.assertEqual(usage.find_shrunk_days({"2026-12-09": 2}, rows), [("2026-12-09", 2, 0)])
        self.assertEqual(usage.find_shrunk_days({"2026-12-08": 1, "2026-12-10": 9}, []),
                         [("2026-12-08", 1, 0), ("2026-12-10", 9, 0)])

    def test_totals_are_per_day_across_users_and_platforms(self):
        rows = [usage_row("2026-12-08", "a@example.com", "anthropic", 4),
                usage_row("2026-12-08", "a@example.com", "openai", 1),
                usage_row("2026-12-08", "b@example.com", "anthropic", 2)]
        self.assertEqual(usage.daily_request_totals(rows), {"2026-12-08": 7})
        self.assertEqual(usage.find_shrunk_days({"2026-12-08": 7}, rows), [])
        self.assertEqual(usage.find_shrunk_days({"2026-12-08": 8}, rows), [("2026-12-08", 8, 7)])


# --------------------------------------------------------------------------- 用量同步编排（§6）

class UsageSyncRunTests(QuietLogs):
    def build(self, export=None, ssh=None, last_synced="2026-12-09", existing=None, apply_result="77\n",
              audit=None, now=NOW):
        if ssh is None:
            ssh = common.CommandResult(0, (export if export is not None else export_json(default_rows())) + "\n", "")
        if audit is None:
            audit = json.dumps({"unmatched": [], "duplicates": [], "updated_runs": 1}) + "\n"
        self.psql = FakePsql({
            usage.SQL_LAST_SYNCED: last_synced if isinstance(last_synced, Exception) else last_synced + "\n",
            usage.SQL_EXISTING_TOTALS: json.dumps(existing or {}) + "\n",
            usage.SQL_APPLY: apply_result,
            usage.SQL_RECORD_FAILED: "5\n",
            usage.SQL_AUDIT: audit,
        })
        self.runner = FakeRunner(ssh)
        self.alerter = RecordingAlerter()
        self.addCleanup(lambda psql=self.psql: self.assertEqual(psql.problems, []))
        return usage.UsageSync(CONFIG, self.psql, self.runner, self.alerter, now=lambda: now)

    def assertFailedRunRecorded(self, fragment):
        self.assertNotIn(usage.SQL_APPLY, self.psql.scripts())
        variables = self.psql.call(usage.SQL_RECORD_FAILED)[1]
        self.assertIn(fragment, variables["error_message"])
        self.assertEqual(variables["site_id"], "site-124")
        self.assertEqual(self.alerter.keys(), ["usage:site-124:failure"])
        return variables

    def test_success_replaces_the_window_in_one_psql_run_and_audits(self):
        result = self.build().run_site(SITE)
        self.assertEqual(result["status"], "success")
        self.assertEqual((result["window_start"], result["window_end"], result["run_id"]),
                         ("2026-12-08", "2026-12-10", 77))
        self.assertEqual(self.psql.scripts(), [usage.SQL_LAST_SYNCED, usage.SQL_EXISTING_TOTALS,
                                               usage.SQL_APPLY, usage.SQL_AUDIT])

        ssh = self.runner.calls[0]
        self.assertEqual(len(self.runner.calls), 1)
        self.assertEqual(ssh["argv"][-2:], ["syncuser@192.0.2.10", "2026-12-08 2026-12-10"])
        self.assertEqual(ssh["argv"][ssh["argv"].index("-i") + 1], "/keys/usage-export")
        self.assertEqual(ssh["argv"][ssh["argv"].index("-p") + 1], "32333")
        self.assertIsNone(ssh["stdin"])
        self.assertEqual(ssh["timeout"], 30.0)

        _, variables, stdin = self.psql.call(usage.SQL_APPLY)
        self.assertEqual(variables, {
            "site_id": "site-124", "window_start": "2026-12-08", "window_end": "2026-12-10", "row_count": 3,
            "total_requests": 10, "total_actual_cost": "1.5500000000", "started_at": NOW.isoformat(),
        })
        self.assertTrue(stdin.endswith("\n"))
        self.assertEqual(stdin.count("\n"), 1)
        stdin.encode("ascii")
        self.assertEqual(json.loads(stdin), default_rows())

        self.assertEqual(self.psql.call(usage.SQL_AUDIT)[1]["run_id"], 77)
        self.assertEqual(self.alerter.sent, [])
        self.assertEqual(self.alerter.cleared, ["usage:site-124:failure"])

    def test_replace_script_is_one_transaction_that_deletes_inserts_and_records_success(self):
        sql = usage.SQL_APPLY
        order = [sql.index(marker) for marker in (
            "BEGIN;", "from pstdin", "DELETE FROM external_usage_user_daily_rollups",
            "INSERT INTO external_usage_user_daily_rollups", "INSERT INTO external_usage_sync_runs", "COMMIT;")]
        self.assertEqual(order, sorted(order))
        self.assertEqual(sql.count("BEGIN;"), 1)
        self.assertEqual(sql.count("COMMIT;"), 1)
        self.assertIn("'success'", sql)
        self.assertIn("'failed'", usage.SQL_RECORD_FAILED)

    def test_legitimate_zero_usage_is_a_success(self):
        result = self.build(export=export_json([])).run_site(SITE)
        self.assertEqual(result["status"], "success")
        _, variables, stdin = self.psql.call(usage.SQL_APPLY)
        self.assertEqual((variables["row_count"], variables["total_requests"], variables["total_actual_cost"]),
                         (0, 0, "0"))
        self.assertEqual(stdin, "[]\n")
        self.assertEqual(self.alerter.sent, [])

    def test_zero_usage_over_stored_rows_is_refused(self):
        result = self.build(export=export_json([]), existing={"2026-12-09": 4}).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertEqual(result["shrunk_days"], [{"bucket_date": "2026-12-09", "stored": 4, "incoming": 0}])
        self.assertFailedRunRecorded("decreased")

    def test_shrunk_day_keeps_stored_rows_and_alerts(self):
        result = self.build(existing={"2026-12-08": 3, "2026-12-09": 9}).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        variables = self.assertFailedRunRecorded("2026-12-09 9->2")
        self.assertIn("--allow-shrink", variables["error_message"])
        self.assertNotIn(usage.SQL_AUDIT, self.psql.scripts())

    def test_allow_shrink_replaces_anyway(self):
        result = self.build(existing={"2026-12-09": 9}).run_site(SITE, allow_shrink=True)
        self.assertEqual(result["status"], "success")
        self.assertEqual(result["shrunk_days"], [{"bucket_date": "2026-12-09", "stored": 9, "incoming": 2}])
        self.assertIn(usage.SQL_APPLY, self.psql.scripts())
        self.assertNotIn(usage.SQL_RECORD_FAILED, self.psql.scripts())

    def test_ssh_failure_records_a_failed_run_and_keeps_old_rows(self):
        ssh = common.CommandResult(255, "", "ssh: connect to host 192.0.2.10 port 32333: Connection timed out\n")
        result = self.build(ssh=ssh).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        variables = self.assertFailedRunRecorded("exit 255")
        self.assertIn("Connection timed out", variables["error_message"])
        self.assertEqual((variables["window_start"], variables["window_end"]), ("2026-12-08", "2026-12-10"))
        self.assertEqual(self.psql.scripts(), [usage.SQL_LAST_SYNCED, usage.SQL_RECORD_FAILED])
        self.assertEqual(self.alerter.cleared, [])

    def test_remote_error_json_is_the_reported_reason(self):
        ssh = common.CommandResult(5, '{"status":"error","error":"sqlstate 42501: permission denied"}\n', "noise\n")
        self.build(ssh=ssh).run_site(SITE)
        self.assertFailedRunRecorded("sqlstate 42501: permission denied")

    def test_truncated_export_records_a_failed_run(self):
        raw = export_json(default_rows())
        result = self.build(export=raw[: len(raw) - 25]).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertFailedRunRecorded("truncated")

    def test_checksum_mismatch_records_a_failed_run(self):
        result = self.build(export=export_json(default_rows(), total_actual_cost="1.5600000000")).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertFailedRunRecorded("total_actual_cost")

    def test_ssh_timeout_records_a_failed_run(self):
        result = self.build(ssh=common.CommandError("ssh timed out after 30.0s")).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertFailedRunRecorded("timed out")

    def test_failed_replace_transaction_records_a_failed_run(self):
        failure = common.CommandError("psql exited 3: ERROR:  external usage post-insert verification failed", 3)
        result = self.build(apply_result=failure).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertEqual(self.psql.scripts()[-2:], [usage.SQL_APPLY, usage.SQL_RECORD_FAILED])
        self.assertIn("verification failed", self.psql.call(usage.SQL_RECORD_FAILED)[1]["error_message"])
        self.assertEqual(self.alerter.keys(), ["usage:site-124:failure"])

    def test_missing_run_id_is_a_failure(self):
        result = self.build(apply_result="\n").run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertIn("run id", result["error"])

    def test_unexpected_exception_is_also_a_failed_run(self):
        result = self.build(ssh=RuntimeError("boom")).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertFailedRunRecorded("internal error: RuntimeError")

    def test_unreadable_watermark_alerts_without_contacting_the_site(self):
        result = self.build(last_synced=common.CommandError("psql exited 2: connection refused", 2)).run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertEqual(self.runner.calls, [])
        self.assertEqual(self.psql.scripts(), [usage.SQL_LAST_SYNCED])
        self.assertEqual(self.alerter.keys(), ["usage:site-124:failure"])

    def test_first_run_requests_from_first_date(self):
        self.build(last_synced="", export=export_json([], start="2026-12-02")).run_site(SITE)
        self.assertEqual(self.runner.calls[0]["argv"][-1], "2026-12-02 2026-12-10")

    def test_recovery_after_failures_requests_everything_since_the_watermark(self):
        rows = [usage_row("2026-12-04", "alice@example.com"), usage_row("2026-12-10", "alice@example.com")]
        result = self.build(last_synced="2026-12-03", export=export_json(rows, start="2026-12-03")).run_site(SITE)
        self.assertEqual(self.runner.calls[0]["argv"][-1], "2026-12-03 2026-12-10")
        self.assertEqual(result["status"], "success")
        self.assertEqual(self.psql.call(usage.SQL_APPLY)[1]["window_start"], "2026-12-03")

    def test_manual_gap_is_rejected_before_any_remote_call_or_write(self):
        sync = self.build(last_synced="2026-12-05")
        with self.assertRaises(usage.WindowError):
            sync.run_site(SITE, manual_from=D("2026-12-08"))
        self.assertEqual(self.runner.calls, [])
        self.assertEqual(self.psql.scripts(), [usage.SQL_LAST_SYNCED])
        self.assertEqual(self.alerter.sent, [])

    def test_manual_window_is_sent_as_requested(self):
        rows = [usage_row("2026-12-04", "alice@example.com")]
        sync = self.build(last_synced="2026-12-05", export=export_json(rows, start="2026-12-03", end="2026-12-06"))
        result = sync.run_site(SITE, manual_from=D("2026-12-03"), manual_to=D("2026-12-06"))
        self.assertEqual(self.runner.calls[0]["argv"][-1], "2026-12-03 2026-12-06")
        self.assertEqual(result["status"], "success")

    def test_dry_run_writes_nothing_and_sends_no_alert(self):
        result = self.build().run_site(SITE, dry_run=True)
        self.assertEqual(result["status"], "dry-run")
        self.assertEqual(self.psql.scripts(), [usage.SQL_LAST_SYNCED, usage.SQL_EXISTING_TOTALS])
        self.assertEqual((self.alerter.sent, self.alerter.cleared), ([], []))

        result = self.build(ssh=common.CommandResult(255, "", "refused\n")).run_site(SITE, dry_run=True)
        self.assertEqual(result["status"], "failed")
        self.assertEqual(self.psql.scripts(), [usage.SQL_LAST_SYNCED])
        self.assertEqual(self.alerter.sent, [])

    def test_audit_findings_are_returned_and_mailed(self):
        audit = json.dumps({"unmatched": ["ghost@example.com"], "duplicates": ["dup@example.com"], "updated_runs": 1})
        result = self.build(audit=audit).run_site(SITE)
        self.assertEqual(result["status"], "success")
        self.assertEqual(result["unmatched_emails"], ["ghost@example.com"])
        self.assertEqual(result["duplicate_emails"], ["dup@example.com"])
        self.assertEqual(self.alerter.keys(), ["usage:site-124:audit"])
        body = self.alerter.sent[0][2]
        self.assertIn("ghost@example.com", body)
        self.assertIn("dup@example.com", body)

    def test_audit_writes_the_unmatched_count_back_to_this_run(self):
        self.assertIn("UPDATE external_usage_sync_runs", usage.SQL_AUDIT)
        self.assertIn("SET unmatched_emails = (SELECT COUNT(*) FROM unmatched)", usage.SQL_AUDIT)
        self.assertIn("WHERE id = :'run_id'::bigint", usage.SQL_AUDIT)

    def test_audit_failure_does_not_undo_the_success(self):
        result = self.build(audit=common.CommandError("psql exited 3: ERROR:  canceling statement", 3)).run_site(SITE)
        self.assertEqual(result["status"], "success")
        self.assertIn("canceling statement", result["audit_error"])
        self.assertEqual(self.alerter.keys(), ["usage:site-124:audit-error"])


# --------------------------------------------------------------------------- 人员快照（§7.3）

class SnapshotTests(unittest.TestCase):
    def test_dedupes_by_normalized_email_keeping_the_smallest_id(self):
        rows = [
            {"id": 9, "norm_email": "alice@example.com", "email": "Alice@Example.com", "password_hash": "hash-9",
             "username": "late"},
            {"id": 3, "norm_email": "alice@example.com", "email": "alice@example.com", "password_hash": "hash-3",
             "username": "early"},
            {"id": 5, "norm_email": "alice@example.com", "email": " alice@example.com ", "password_hash": "hash-5",
             "username": "middle"},
            {"id": 4, "norm_email": "bob@example.com", "email": "bob@example.com", "password_hash": "hash-4",
             "username": "bob"},
        ]
        expected = [
            {"norm_email": "alice@example.com", "email": "alice@example.com", "password_hash": "hash-3",
             "username": "early"},
            {"norm_email": "bob@example.com", "email": "bob@example.com", "password_hash": "hash-4",
             "username": "bob"},
        ]
        for ordering in (rows, list(reversed(rows))):
            snapshot, stats = users.build_snapshot(ordering)
            self.assertEqual(snapshot, expected)
            self.assertEqual(stats, {"exported": 4, "users": 2, "duplicates": 2, "skipped_empty": 0})

    def test_normalizes_the_key_and_keeps_the_original_email(self):
        rows = [{"id": 1, "norm_email": "  Carol@Example.COM ", "email": "  Carol@Example.COM ",
                 "password_hash": "hash-1", "username": None}]
        snapshot, _ = users.build_snapshot(rows)
        self.assertEqual(snapshot, [{"norm_email": "carol@example.com", "email": "  Carol@Example.COM ",
                                     "password_hash": "hash-1", "username": ""}])

    def test_case_and_space_variants_collapse_to_one_user(self):
        rows = [{"id": 2, "norm_email": "Dave@example.com ", "email": "Dave@example.com ", "password_hash": "h2",
                 "username": "second"},
                {"id": 1, "norm_email": "dave@example.com", "email": "dave@example.com", "password_hash": "h1",
                 "username": "first"}]
        snapshot, stats = users.build_snapshot(rows)
        self.assertEqual([user["username"] for user in snapshot], ["first"])
        self.assertEqual(stats["duplicates"], 1)

    def test_items_carry_exactly_the_contract_fields_sorted_by_email(self):
        snapshot, _ = users.build_snapshot(ACTIVE_USERS)
        self.assertEqual([user["norm_email"] for user in snapshot], ["alice@example.com", "bob@example.com"])
        for user in snapshot:
            self.assertEqual(set(user), {"norm_email", "email", "password_hash", "username"})

    def test_empty_emails_are_skipped_and_counted(self):
        rows = [{"id": 1, "norm_email": "", "email": "  ", "password_hash": "h", "username": "blank"}] + ACTIVE_USERS
        snapshot, stats = users.build_snapshot(rows)
        self.assertEqual(len(snapshot), 2)
        self.assertEqual(stats["skipped_empty"], 1)
        self.assertEqual(users.build_snapshot([]), ([], {"exported": 0, "users": 0, "duplicates": 0,
                                                         "skipped_empty": 0}))

    def test_malformed_exports_raise_without_quoting_any_field(self):
        cases = [
            {"not": "a list"},
            ["row"],
            [{"id": "1", "norm_email": "x@example.com", "email": "x@example.com", "password_hash": HASH_A,
              "username": "x"}],
            [{"id": True, "norm_email": "x@example.com", "email": "x@example.com", "password_hash": HASH_A,
              "username": "x"}],
            [{"id": 1, "norm_email": "x@example.com", "email": "x@example.com", "password_hash": None,
              "username": "x"}],
            [{"id": 1, "norm_email": None, "email": "x@example.com", "password_hash": HASH_A, "username": "x"}],
            [{"id": 1, "norm_email": "x@example.com", "email": "x@example.com", "password_hash": HASH_A,
              "username": 5}],
        ]
        for case in cases:
            with self.assertRaises(common.SyncError) as caught:
                users.build_snapshot(case)
            self.assertNotIn(HASH_A, str(caught.exception))
            self.assertNotIn("x@example.com", str(caught.exception))

    def test_encoding_is_one_ascii_line_with_a_checksum_line(self):
        snapshot, _ = users.build_snapshot([
            {"id": 1, "norm_email": "eve@example.com", "email": "eve@example.com", "password_hash": HASH_A,
             "username": "伊芙\n\x01\x02 \"quoted\""}])
        encoded = users.encode_snapshot(snapshot)
        encoded.encode("ascii")
        for forbidden in ("\n", "\r", "\x01", "\x02"):
            self.assertNotIn(forbidden, encoded)
        self.assertEqual(json.loads(encoded), snapshot)

        framed = users.frame_snapshot(encoded)
        checksum, body, tail = framed.split("\n")
        self.assertEqual(tail, "")
        self.assertEqual(body, encoded)
        self.assertEqual(checksum, hashlib.sha256(encoded.encode("ascii")).hexdigest())


class RemoteResultTests(unittest.TestCase):
    OK = {"status": "ok", "mode": "apply", "forced": False, "inserted_count": 1, "disabled_count": 2,
          "reactivated_count": 0, "updated_count": 3, "disabled_emails": ["a@example.com", "b@example.com"],
          "reactivated_emails": []}

    def test_takes_the_last_json_object_with_a_status(self):
        stdout = "Welcome banner\n{\"note\": 1}\n" + json.dumps(self.OK) + "\ntrailing noise\n"
        self.assertEqual(users.parse_remote_result(stdout), self.OK)
        self.assertIsNone(users.parse_remote_result("no json here\n{broken\n"))
        self.assertIsNone(users.parse_remote_result(""))

    def test_valid_result_is_reduced_to_the_contract_fields(self):
        outcome = users.validate_success(dict(self.OK, extra="ignored"))
        self.assertEqual(outcome, {key: value for key, value in self.OK.items() if key != "status"})

    def test_incomplete_or_mistyped_results_are_errors(self):
        for field, bad in (("mode", "force"), ("mode", None), ("inserted_count", -1), ("disabled_count", "2"),
                           ("reactivated_count", True), ("updated_count", None), ("disabled_emails", "a@example.com"),
                           ("reactivated_emails", [1])):
            with self.assertRaises(users.RemoteSyncError) as caught:
                users.validate_success(dict(self.OK, **{field: bad}))
            self.assertEqual(caught.exception.status, "error")

    def test_refusals_and_errors_are_told_apart(self):
        redactor = common.Redactor()
        refused = {"status": "refused", "mode": "apply", "sqlstate": "P0001", "error": "refusing to disable 40 users"}
        failure = users.remote_failure(common.CommandResult(3, "", ""), refused, redactor)
        self.assertEqual(failure.status, "refused")
        self.assertIn("sqlstate P0001", str(failure))
        self.assertIn("refusing to disable 40 users", str(failure))
        self.assertNotIn("force flag", str(failure))

        failure = users.remote_failure(common.CommandResult(3, "", ""), dict(refused, force_consumed=True), redactor)
        self.assertEqual(failure.status, "refused")
        self.assertIn("refusing to disable 40 users; the one-time force flag on the external site was used up",
                      str(failure))

        failure = users.remote_failure(common.CommandResult(255, "", "Permission denied (publickey).\n"), None, redactor)
        self.assertEqual(failure.status, "error")
        self.assertIn("Permission denied (publickey).", str(failure))

        failure = users.remote_failure(common.CommandResult(1, "", ""), dict(self.OK), redactor)
        self.assertEqual(failure.status, "error")
        self.assertIn("exited non-zero", str(failure))


# --------------------------------------------------------------------------- 人员同步编排与快照保密（§7.3）

class UserSyncHarness(object):
    """真实的 Psql 与 Alerter 接上假子进程和假发信，收集所有可能外泄快照的出口。"""

    def __init__(self, test, ssh_behavior, export=None):
        self.tmp = tempfile.mkdtemp(prefix="mss_users_")
        test.addCleanup(shutil.rmtree, self.tmp, True)
        self.state_path = os.path.join(self.tmp, "state.json")
        self.clock = [1000.0]
        self.mails = []
        self.calls = []
        self.scripts = []
        self.ssh_behavior = ssh_behavior
        self.export = ACTIVE_USERS if export is None else export
        alert_config = {"enabled": True, "to": ["ops@example.invalid"], "from": "sync@example.invalid",
                        "smtp_host": "smtp.example.invalid", "backoff_seconds": 3600}
        self.alerter = common.Alerter(alert_config, self.state_path, send=self._send, clock=lambda: self.clock[0])
        self.sync = users.UserSync(CONFIG, common.Psql(CONFIG["psql"], runner=self._runner), self._runner,
                                   self.alerter)

    def _send(self, _config, subject, body):
        self.mails.append((subject, body))

    def _runner(self, argv, stdin_text=None, timeout=None, env=None):
        self.calls.append({"argv": list(argv), "stdin": stdin_text})
        if argv[0] == "psql":
            with open(argv[argv.index("-f") + 1], "r", encoding="utf-8") as handle:
                self.scripts.append(handle.read())
            if isinstance(self.export, Exception):
                raise self.export
            return common.CommandResult(0, json.dumps(self.export) + "\n", "")
        return self.ssh_behavior(argv, stdin_text)

    def ssh_calls(self):
        return [call for call in self.calls if call["argv"][0] == "ssh"]

    def surfaces(self, result, log_text):
        texts = [log_text, json.dumps(result, ensure_ascii=False)]
        texts += [subject + "\n" + body for subject, body in self.mails]
        texts += self.scripts
        texts += ["\x00".join(call["argv"]) for call in self.calls]
        for name in sorted(os.listdir(self.tmp)):
            with open(os.path.join(self.tmp, name), "r", encoding="utf-8") as handle:
                texts.append(handle.read())
        return "\n".join(texts)


def ok_reply(mode="apply", **overrides):
    reply = {"status": "ok", "mode": mode, "forced": False, "inserted_count": 1, "disabled_count": 1,
             "reactivated_count": 0, "updated_count": 2, "disabled_emails": ["left@example.com"],
             "reactivated_emails": []}
    reply.update(overrides)
    return json.dumps(reply) + "\n"


def _raise(exc):
    raise exc


class UserSyncTests(QuietLogs):
    def test_snapshot_goes_only_through_stdin_of_the_forced_command(self):
        harness = UserSyncHarness(self, lambda argv, stdin: common.CommandResult(0, ok_reply(), ""))
        result = harness.sync.run_site(SITE)
        self.assertEqual(result["status"], "ok")
        self.assertEqual((result["mode"], result["inserted_count"], result["disabled_count"],
                          result["reactivated_count"], result["updated_count"]), ("apply", 1, 1, 0, 2))
        self.assertEqual(result["disabled_emails"], ["left@example.com"])
        self.assertEqual(result["snapshot"], {"exported": 2, "users": 2, "duplicates": 0, "skipped_empty": 0})

        (ssh,) = harness.ssh_calls()
        # 没有远端命令：最后一个参数就是 user@host，执行什么由外站 authorized_keys 的强制命令决定。
        self.assertEqual(ssh["argv"][-1], "syncuser@192.0.2.10")
        self.assertEqual(ssh["argv"][ssh["argv"].index("-i") + 1], "/keys/user-sync")
        checksum, body, tail = ssh["stdin"].split("\n")
        self.assertEqual(tail, "")
        self.assertEqual(checksum, hashlib.sha256(body.encode("ascii")).hexdigest())
        sent = json.loads(body)
        self.assertEqual([user["norm_email"] for user in sent], ["alice@example.com", "bob@example.com"])
        self.assertEqual([user["password_hash"] for user in sent], [HASH_A, HASH_B])
        for user in sent:
            self.assertEqual(set(user), {"norm_email", "email", "password_hash", "username"})
        self.assertEqual(harness.mails, [])

    def test_export_selects_only_active_undeleted_users(self):
        sql = users.SQL_EXPORT_ACTIVE_USERS
        self.assertIn("WHERE deleted_at IS NULL AND status = 'active'", sql)
        self.assertIn("LOWER(BTRIM(email))", sql)

    def test_snapshot_never_reaches_logs_results_mail_arguments_or_disk(self):
        scenarios = [
            ("ok", lambda argv, stdin: common.CommandResult(0, ok_reply(), ""), "ok"),
            ("ok, remote echoes a hash inside an email list",
             lambda argv, stdin: common.CommandResult(0, ok_reply(disabled_emails=[HASH_A, "x " + HASH_B]), ""),
             "ok"),
            ("refused, reason quotes hashes",
             lambda argv, stdin: common.CommandResult(3, json.dumps({
                 "status": "refused", "mode": "apply", "sqlstate": "P0001",
                 "error": "bad row %s then %s and %s" % (HASH_A, HASH_B, FOREIGN_HASH)}) + "\n",
                 "apply_user_sync: refused\n"), "refused"),
            ("ssh fails and echoes its stdin on stderr",
             lambda argv, stdin: common.CommandResult(255, "", "debug1: sending\n" + stdin), "error"),
            ("exit 0 but the output is the snapshot itself",
             lambda argv, stdin: common.CommandResult(0, stdin, FOREIGN_HASH + "\n"), "error"),
            ("database error json", lambda argv, stdin: common.CommandResult(5, json.dumps({
                "status": "error", "mode": "apply", "sqlstate": "22P02",
                "error": "database error; see the PostgreSQL log on this site"}) + "\n", ""), "error"),
            ("runner raises with the snapshot in the message",
             lambda argv, stdin: _raise(RuntimeError("write failed: " + stdin)), "error"),
            ("runner raises a SyncError that carries the snapshot",
             lambda argv, stdin: _raise(common.CommandError("ssh failed: " + stdin)), "error"),
        ]
        for name, behavior, expected in scenarios:
            with self.subTest(name):
                del self.log.lines[:]
                harness = UserSyncHarness(self, behavior)
                result = harness.sync.run_site(SITE)
                self.assertEqual(result.get("failure", result["status"]), expected)

                (ssh,) = harness.ssh_calls()
                self.assertIn(HASH_A, ssh["stdin"])
                self.assertIn(HASH_B, ssh["stdin"])
                self.assertEqual(ssh["argv"][-1], "syncuser@192.0.2.10")

                leaked = harness.surfaces(result, self.log.text())
                for secret in SECRETS:
                    self.assertNotIn(secret, leaked)
                    self.assertNotIn(secret[8:28], leaked)
                if expected != "ok":
                    self.assertEqual(len(harness.mails), 1)

    def test_internal_errors_report_only_the_exception_type(self):
        harness = UserSyncHarness(self, lambda argv, stdin: _raise(RuntimeError("write failed: " + stdin)))
        result = harness.sync.run_site(SITE)
        self.assertEqual(result["error"], "internal error: RuntimeError")

    def test_redacted_refusal_keeps_the_readable_reason(self):
        reply = json.dumps({"status": "refused", "mode": "apply", "sqlstate": "P0001",
                            "error": "refusing to disable 40 of 120 users without force"}) + "\n"
        harness = UserSyncHarness(self, lambda argv, stdin: common.CommandResult(3, reply, ""))
        result = harness.sync.run_site(SITE)
        self.assertEqual((result["status"], result["failure"]), ("failed", "refused"))
        self.assertIn("refusing to disable 40 of 120 users without force", result["error"])
        self.assertIn("sqlstate P0001", result["error"])
        (mail,) = harness.mails
        self.assertIn("拒绝", mail[0])
        self.assertIn("refusing to disable 40 of 120 users without force", mail[1])

    def test_repeated_failures_are_mailed_once_per_backoff_and_again_after_recovery(self):
        state = {"reply": common.CommandResult(3, json.dumps({
            "status": "refused", "mode": "apply", "sqlstate": "P0001", "error": "empty whitelist"}) + "\n", "")}
        harness = UserSyncHarness(self, lambda argv, stdin: state["reply"])
        for _ in range(3):  # 每 10 分钟一轮
            harness.sync.run_site(SITE)
            harness.clock[0] += 600
        self.assertEqual(len(harness.mails), 1)

        harness.clock[0] += 3600
        harness.sync.run_site(SITE)
        self.assertEqual(len(harness.mails), 2)

        state["reply"] = common.CommandResult(255, "", "Connection refused\n")  # 另一类问题有自己的告警键
        harness.sync.run_site(SITE)
        self.assertEqual(len(harness.mails), 3)

        state["reply"] = common.CommandResult(0, ok_reply(), "")
        self.assertEqual(harness.sync.run_site(SITE)["status"], "ok")
        state["reply"] = common.CommandResult(255, "", "Connection refused\n")
        harness.sync.run_site(SITE)  # 恢复后再出问题立即告警，不受之前的退避影响
        self.assertEqual(len(harness.mails), 4)

    def test_empty_snapshot_is_never_sent(self):
        harness = UserSyncHarness(self, lambda argv, stdin: common.CommandResult(0, ok_reply(), ""), export=[])
        result = harness.sync.run_site(SITE)
        self.assertEqual((result["status"], result["failure"]), ("failed", "error"))
        self.assertIn("empty", result["error"])
        self.assertEqual(harness.ssh_calls(), [])
        self.assertEqual(len(harness.mails), 1)

    def test_local_export_failure_is_reported_without_contacting_the_site(self):
        harness = UserSyncHarness(self, lambda argv, stdin: common.CommandResult(0, ok_reply(), ""),
                                  export=common.CommandError("psql exited 2: connection refused", 2))
        result = harness.sync.run_site(SITE)
        self.assertEqual(result["status"], "failed")
        self.assertIn("connection refused", result["error"])
        self.assertEqual(harness.ssh_calls(), [])

    def test_export_only_contacts_nobody(self):
        harness = UserSyncHarness(self, lambda argv, stdin: _raise(AssertionError("ssh must not run")))
        result = harness.sync.run_site(SITE, export_only=True)
        self.assertEqual(result, {"site_id": "site-124", "status": "exported",
                                  "snapshot": {"exported": 2, "users": 2, "duplicates": 0, "skipped_empty": 0}})
        self.assertEqual((harness.ssh_calls(), harness.mails), ([], []))

    def test_remote_dry_run_is_reported_as_such(self):
        harness = UserSyncHarness(self, lambda argv, stdin: common.CommandResult(0, ok_reply(mode="dry-run"), ""))
        result = harness.sync.run_site(SITE)
        self.assertEqual((result["status"], result["mode"]), ("ok", "dry-run"))
        self.assertIn("dry-run", self.log.text())

    def test_only_the_snapshot_can_be_sent(self):
        options = set()
        for action in users.build_parser()._actions:
            options.update(action.option_strings)
        self.assertEqual(options, {"-h", "--help", "--config", "--site", "--export-only", "-v", "--verbose"})


# --------------------------------------------------------------------------- 告警退避去重

class AlerterTests(QuietLogs):
    def setUp(self):
        super(AlerterTests, self).setUp()
        self.tmp = tempfile.mkdtemp(prefix="mss_alert_")
        self.addCleanup(shutil.rmtree, self.tmp, True)
        self.state_path = os.path.join(self.tmp, "state", "alerts.json")
        self.now = [1000.0]
        self.sent = []
        self.fail_send = [False]

    def make(self, **overrides):
        config = {"enabled": True, "to": ["ops@example.invalid"], "backoff_seconds": 600, "subject_prefix": "[t]"}
        config.update(overrides)

        def send(_config, subject, body):
            if self.fail_send[0]:
                raise OSError("smtp down")
            self.sent.append((subject, body))

        return common.Alerter(config, self.state_path, send=send, clock=lambda: self.now[0])

    def test_same_key_is_mailed_once_within_the_backoff(self):
        alerter = self.make()
        self.assertTrue(alerter.alert("users:site-124:refused", "subject", "body"))
        self.now[0] += 599
        self.assertFalse(alerter.alert("users:site-124:refused", "subject", "body"))
        self.now[0] += 1
        self.assertTrue(alerter.alert("users:site-124:refused", "subject", "body"))
        self.assertEqual(self.sent, [("[t] subject", "body")] * 2)

    def test_keys_back_off_independently(self):
        alerter = self.make()
        self.assertTrue(alerter.alert("users:site-124:refused", "a", "body"))
        self.assertTrue(alerter.alert("users:site-124:error", "b", "body"))
        self.assertTrue(alerter.alert("users:site-125:refused", "c", "body"))
        self.assertFalse(alerter.alert("users:site-124:error", "b", "body"))
        self.assertEqual(len(self.sent), 3)

    def test_backoff_survives_a_new_process(self):
        self.assertTrue(self.make().alert("usage:site-124:failure", "subject", "body"))
        self.now[0] += 60
        self.assertFalse(self.make().alert("usage:site-124:failure", "subject", "body"))

    def test_clear_lets_the_next_problem_through_immediately(self):
        alerter = self.make()
        for key in ("users:site-124:refused", "users:site-124:error", "usage:site-124:failure"):
            self.assertTrue(alerter.alert(key, "subject", "body"))
        alerter.clear("users:site-124:")
        self.assertTrue(alerter.alert("users:site-124:refused", "subject", "body"))
        self.assertTrue(alerter.alert("users:site-124:error", "subject", "body"))
        self.assertFalse(alerter.alert("usage:site-124:failure", "subject", "body"))

    def test_a_failed_send_is_retried_next_time(self):
        alerter = self.make()
        self.fail_send[0] = True
        self.assertFalse(alerter.alert("usage:site-124:failure", "subject", "body"))
        self.fail_send[0] = False
        self.assertTrue(alerter.alert("usage:site-124:failure", "subject", "body"))
        self.assertEqual(len(self.sent), 1)

    def test_corrupt_or_missing_state_is_treated_as_empty(self):
        os.makedirs(os.path.dirname(self.state_path))
        for garbage in ("{not json", "[]", '{"alerts": "nope"}', '{"alerts": {"usage:site-124:failure": "soon"}}'):
            with open(self.state_path, "w", encoding="utf-8") as handle:
                handle.write(garbage)
            self.assertTrue(self.make().alert("usage:site-124:failure", "subject", "body"))
            os.remove(self.state_path)

    def test_disabled_or_recipientless_config_sends_and_records_nothing(self):
        for overrides in ({"enabled": False}, {"to": []}):
            self.assertFalse(self.make(**overrides).alert("usage:site-124:failure", "subject", "body"))
        self.assertEqual(self.sent, [])
        self.assertFalse(os.path.exists(self.state_path))

    def test_state_file_holds_only_keys_and_times(self):
        self.make().alert("users:site-124:error", "subject", "body with details")
        with open(self.state_path, "r", encoding="utf-8") as handle:
            self.assertEqual(json.load(handle), {"version": 1, "alerts": {"users:site-124:error": 1000.0}})
        self.assertEqual(os.listdir(os.path.dirname(self.state_path)), ["alerts.json"])


# --------------------------------------------------------------------------- psql / ssh / 脱敏

class PsqlTests(unittest.TestCase):
    def setUp(self):
        self.seen = {}

        def runner(argv, stdin_text=None, timeout=None, env=None):
            path = argv[argv.index("-f") + 1]
            with open(path, "r", encoding="utf-8", newline="") as handle:
                script = handle.read()
            self.seen.update(argv=list(argv), path=path, stdin=stdin_text, timeout=timeout, env=env, script=script)
            if isinstance(self.reply, Exception):
                raise self.reply
            return self.reply

        self.reply = common.CommandResult(0, "out\n", "")
        self.psql = common.Psql({"command": ["psql", "-d", "db"], "timeout_seconds": 12,
                                 "env": {"PGPASSFILE": "/secret/pgpass"}}, runner=runner)

    def test_values_travel_as_psql_variables_and_stdin_never_as_sql_text(self):
        hostile = "x'; DROP TABLE users; --"
        self.assertEqual(self.psql.run(usage.SQL_LAST_SYNCED, {"site_id": hostile}, stdin_text="payload\n"), "out\n")
        self.assertEqual(self.seen["script"], usage.SQL_LAST_SYNCED)
        argv = self.seen["argv"]
        self.assertEqual(argv[:3], ["psql", "-d", "db"])
        self.assertEqual(argv[argv.index("ON_ERROR_STOP=1") - 1], "-v")
        self.assertEqual(argv[argv.index("site_id=" + hostile) - 1], "-v")
        for flag in ("-X", "-q", "-A", "-t", "-w"):
            self.assertIn(flag, argv)
        self.assertEqual(self.seen["stdin"], "payload\n")
        self.assertEqual(self.seen["timeout"], 12.0)
        self.assertEqual(self.seen["env"]["PGPASSFILE"], "/secret/pgpass")
        self.assertFalse(os.path.exists(self.seen["path"]))

    def test_script_file_is_removed_when_the_runner_raises(self):
        self.reply = common.CommandError("psql timed out after 12.0s")
        with self.assertRaises(common.CommandError):
            self.psql.run(usage.SQL_LAST_SYNCED, {"site_id": "site-124"})
        self.assertFalse(os.path.exists(self.seen["path"]))

    def test_non_zero_exit_raises_with_the_first_error_line(self):
        self.reply = common.CommandResult(
            3, "", 'psql:x.sql:2: NOTICE:  hello\npsql:x.sql:5: ERROR:  relation "t" does not exist\nLINE 1: ...\n')
        with self.assertRaises(common.CommandError) as caught:
            self.psql.run(usage.SQL_LAST_SYNCED, {"site_id": "site-124"})
        self.assertEqual(caught.exception.returncode, 3)
        self.assertIn('psql exited 3: psql:x.sql:5: ERROR: relation "t" does not exist', str(caught.exception))

    def test_bad_variable_names_are_rejected_before_running(self):
        with self.assertRaises(common.SyncError):
            self.psql.run("SELECT 1;", {"bad-name": 1})
        self.assertEqual(self.seen, {})

    def test_sql_constants_contain_no_python_formatting(self):
        constants = [usage.SQL_LAST_SYNCED, usage.SQL_EXISTING_TOTALS, usage.SQL_APPLY, usage.SQL_RECORD_FAILED,
                     usage.SQL_AUDIT, users.SQL_EXPORT_ACTIVE_USERS]
        for sql in constants:
            self.assertNotIn("%", sql)
        self.assertEqual(set(re.findall(r":'([a-z_]+)'", users.SQL_EXPORT_ACTIVE_USERS)), set())


class CommandTests(unittest.TestCase):
    def test_ssh_argv(self):
        argv = common.ssh_argv({"command": ["ssh"], "options": ["-o", "BatchMode=yes"]}, SITE, "/keys/usage-export",
                               "2026-12-01 2026-12-03")
        self.assertEqual(argv, ["ssh", "-o", "BatchMode=yes", "-T", "-i", "/keys/usage-export", "-p", "32333",
                                "syncuser@192.0.2.10", "2026-12-01 2026-12-03"])
        defaults = common.ssh_argv(None, SITE, "/keys/user-sync")
        self.assertEqual(defaults[-1], "syncuser@192.0.2.10")
        for option in ("BatchMode=yes", "IdentitiesOnly=yes", "StrictHostKeyChecking=yes"):
            self.assertIn(option, defaults)

    def test_run_command_passes_stdin_and_collects_output(self):
        code = "import sys; data = sys.stdin.read(); sys.stdout.write(data.upper()); sys.stderr.write('warn'); sys.exit(4)"
        result = common.run_command([sys.executable, "-c", code], stdin_text="abc", timeout=60)
        self.assertEqual((result.returncode, result.stdout, result.stderr), (4, "ABC", "warn"))

    def test_run_command_errors_name_only_the_program(self):
        with self.assertRaises(common.CommandError) as caught:
            common.run_command(["multi-site-sync-no-such-program", "--password=" + HASH_B], stdin_text=HASH_A)
        self.assertIn("multi-site-sync-no-such-program", str(caught.exception))
        self.assertNotIn(HASH_A, str(caught.exception))
        self.assertNotIn(HASH_B, str(caught.exception))
        self.assertIsNone(caught.exception.__cause__)
        self.assertTrue(caught.exception.__suppress_context__)

    def test_run_command_timeout(self):
        with self.assertRaises(common.CommandError) as caught:
            common.run_command([sys.executable, "-c", "import time; time.sleep(30)"], stdin_text=HASH_A, timeout=0.5)
        self.assertIn("timed out", str(caught.exception))
        self.assertNotIn(HASH_A, str(caught.exception))


class RedactorTests(unittest.TestCase):
    def test_known_hashes_and_hash_shaped_fragments_are_removed(self):
        redactor = common.Redactor([HASH_A, HASH_B])
        text = 'row {"password_hash": "%s"} old=%s other=%s tail' % (HASH_A, HASH_B, FOREIGN_HASH)
        cleaned = redactor.clean(text)
        for secret in SECRETS:
            self.assertNotIn(secret, cleaned)
        self.assertEqual(cleaned.count(common.REDACTED), 3)
        self.assertTrue(cleaned.startswith("row {"))
        self.assertTrue(cleaned.endswith(" tail"))

    def test_ordinary_text_is_left_alone(self):
        redactor = common.Redactor([HASH_A, "short", "", None])
        text = "exit 3, sqlstate P0001: refusing to disable 40 users; short $HOME costs $5"
        self.assertEqual(redactor.clean(text), text)

    def test_truncated_hash_prefix_is_removed_by_shape(self):
        self.assertNotIn(HASH_A[:30], common.Redactor().clean("partial " + HASH_A[:30]))


# --------------------------------------------------------------------------- 配置、示例文件与命令行

class ConfigAndFileTests(unittest.TestCase):
    def read(self, *parts):
        with open(os.path.join(HERE, *parts), "rb") as handle:
            return handle.read()

    def test_example_config_passes_validation(self):
        config = common.load_config(os.path.join(HERE, "config.example.json"))
        (site,) = common.select_sites(config, "site-124")
        self.assertEqual(site["first_date"], "2026-12-02")
        self.assertEqual(common.select_sites(config, None), config["sites"])
        with self.assertRaises(common.ConfigError):
            common.select_sites(config, "site-999")
        for key in ("state_file", "lock_dir", "alert", "ssh", "psql"):
            self.assertIn(key, config)

    def test_invalid_configs_are_rejected(self):
        def broken(**site_overrides):
            site = dict(SITE)
            site.update(site_overrides)
            return {"psql": {"command": ["psql"]}, "sites": [site]}

        cases = [
            [], {}, {"psql": {"command": []}, "sites": [SITE]}, {"psql": {"command": "psql"}, "sites": [SITE]},
            {"psql": {"command": ["psql"]}, "sites": []},
            {"psql": {"command": ["psql"]}, "sites": [SITE, SITE]},
            broken(site_id="bad id"), broken(site_id=""), broken(first_date="2026-2-1"), broken(first_date=None),
            broken(ssh_port="32333"), broken(ssh_port=0), broken(ssh_port=True), broken(ssh_host=""),
            broken(usage_export_key=None), broken(user_sync_key=""),
        ]
        for config in cases:
            with self.assertRaises(common.ConfigError):
                common.validate_config(config)

    def test_unreadable_or_malformed_config_file(self):
        tmp = tempfile.mkdtemp(prefix="mss_cfg_")
        self.addCleanup(shutil.rmtree, tmp, True)
        with self.assertRaises(common.ConfigError):
            common.load_config(os.path.join(tmp, "missing.json"))
        path = os.path.join(tmp, "broken.json")
        with open(path, "w", encoding="utf-8") as handle:
            handle.write("{")
        with self.assertRaises(common.ConfigError):
            common.load_config(path)

    def test_site_conf_example_lists_exactly_the_keys_the_scripts_read(self):
        example = self.read("remote", "site.conf.example").decode("utf-8")
        documented = set(re.findall(r"^([A-Z_]+)=", example, re.M))
        read_by_scripts = set()
        for name in ("export_usage_daily.sh", "apply_user_sync.sh"):
            read_by_scripts.update(re.findall(r"conf_get ([A-Z_]+)", self.read("remote", name).decode("utf-8")))
        self.assertEqual(documented, read_by_scripts)

    def test_shell_scripts_are_strict_and_lf_only(self):
        for name in ("export_usage_daily.sh", "apply_user_sync.sh"):
            data = self.read("remote", name)
            self.assertTrue(data.startswith(b"#!/usr/bin/env bash\n"), name)
            self.assertIn(b"\nset -euo pipefail\n", data, name)
            self.assertNotIn(b"\r", data, name)

    def test_python_sources_parse_as_python_38(self):
        for name in sorted(os.listdir(HERE)):
            if name.endswith(".py"):
                ast.parse(self.read(name).decode("utf-8"), filename=name, feature_version=(3, 8))


class CliTests(QuietLogs):
    def setUp(self):
        super(CliTests, self).setUp()
        self.tmp = tempfile.mkdtemp(prefix="mss_cli_")
        self.addCleanup(shutil.rmtree, self.tmp, True)
        self.config_path = os.path.join(self.tmp, "config.json")
        config = {"psql": {"command": ["psql"]}, "sites": [dict(SITE)],
                  "state_file": os.path.join(self.tmp, "state.json"), "lock_dir": self.tmp}
        with open(self.config_path, "w", encoding="utf-8") as handle:
            json.dump(config, handle)

    def run_main(self, module, argv, psql=None, runner=None):
        alerter = RecordingAlerter()
        out, err = io.StringIO(), io.StringIO()
        with mock.patch.object(module, "setup_logging", lambda verbose: None), \
                mock.patch.object(module, "Psql", lambda _config: psql), \
                mock.patch.object(module, "run_command", runner), \
                mock.patch.object(module, "Alerter", lambda *_args, **_kwargs: alerter), \
                contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            code = module.main(["--config", self.config_path] + argv)
        return code, out.getvalue(), err.getvalue(), alerter

    def test_manual_options_require_a_site(self):
        for argv in (["--from", "2026-12-01"], ["--to", "2026-12-01"], ["--allow-shrink"]):
            code, out, err, _ = self.run_main(usage, argv)
            self.assertEqual((code, out), (2, ""))
            self.assertIn("require --site", err)

    def test_allow_shrink_requires_an_explicit_window(self):
        for argv in ([], ["--from", "2026-12-01"], ["--to", "2026-12-01"]):
            runner = FakeRunner(AssertionError("ssh must not run"))
            code, out, err, alerter = self.run_main(usage, ["--site", "site-124", "--allow-shrink"] + argv,
                                                    FakePsql({}), runner)
            self.assertEqual((code, out), (2, ""))
            self.assertIn("--allow-shrink requires both --from and --to", err)
            self.assertEqual((runner.calls, alerter.sent), ([], []))

    def test_bad_dates_sites_and_config_exit_2(self):
        for argv in (["--site", "site-124", "--from", "2026-13-99"], ["--site", "site-124", "--to", "yesterday"],
                     ["--site", "site-999"]):
            self.assertEqual(self.run_main(usage, argv)[0], 2)
        self.assertEqual(self.run_main(users, ["--site", "site-999"])[0], 2)
        out, err = io.StringIO(), io.StringIO()
        with mock.patch.object(usage, "setup_logging", lambda verbose: None), \
                contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            self.assertEqual(usage.main(["--config", os.path.join(self.tmp, "missing.json")]), 2)

    def test_manual_gap_exits_2_without_writes_or_alerts(self):
        psql = FakePsql({usage.SQL_LAST_SYNCED: "2020-01-01\n"})
        runner = FakeRunner(AssertionError("ssh must not run"))
        code, out, err, alerter = self.run_main(usage, ["--site", "site-124", "--from", "2020-06-01"], psql, runner)
        self.assertEqual((code, out), (2, ""))
        self.assertIn("gap", err)
        self.assertEqual(psql.scripts(), [usage.SQL_LAST_SYNCED])
        self.assertEqual((runner.calls, alerter.sent), ([], []))

    def test_failed_site_exits_1_with_one_json_line(self):
        psql = FakePsql({usage.SQL_LAST_SYNCED: "\n"})
        runner = FakeRunner(common.CommandResult(255, "", "Connection refused\n"))
        code, out, _, alerter = self.run_main(usage, [], psql, runner)
        self.assertEqual(code, 1)
        (line,) = out.splitlines()
        result = json.loads(line)
        self.assertEqual((result["site_id"], result["status"]), ("site-124", "failed"))
        self.assertIn(usage.SQL_RECORD_FAILED, psql.scripts())
        self.assertEqual(alerter.keys(), ["usage:site-124:failure"])
        self.assertEqual(psql.problems, [])

    def test_user_sync_cli_prints_counts_and_no_hashes(self):
        psql = FakePsql({users.SQL_EXPORT_ACTIVE_USERS: json.dumps(ACTIVE_USERS) + "\n"})
        runner = FakeRunner(common.CommandResult(0, ok_reply(), ""))
        code, out, err, _ = self.run_main(users, [], psql, runner)
        self.assertEqual(code, 0)
        result = json.loads(out)
        self.assertEqual((result["status"], result["mode"], result["updated_count"]), ("ok", "apply", 2))
        for secret in SECRETS:
            self.assertNotIn(secret, out + err + self.log.text())

        runner = FakeRunner(common.CommandResult(3, '{"status":"refused","mode":"apply","error":"no"}\n', ""))
        self.assertEqual(self.run_main(users, [], psql, runner)[0], 1)


# --------------------------------------------------------------------------- 外站强制命令脚本（假 psql 实跑）

SCRIPT_PATH = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
# 脚本按 Ubuntu 的 GNU 工具写（date -d、readlink -f、stat -c）；探测不过就跳过，而不是报失败。
PROBE = ('PATH=%s; cd "$1" || exit 8; shift; '
         'for tool in "$@"; do command -v "$tool" >/dev/null 2>&1 || exit 9; done; '
         'date -u -d 2026-01-01 +%%s >/dev/null 2>&1 || exit 9; readlink -f . >/dev/null 2>&1 || exit 9; '
         'stat -c %%Y . >/dev/null 2>&1 || exit 9; pwd' % SCRIPT_PATH)

FAKE_PSQL = r"""#!/usr/bin/env bash
# 测试替身：记下被调用的方式（参数、-f 脚本、stdin），再回放预置的输出与退出码。
dir="$(dirname "$0")"
printf '%s\n' "$@" > "$dir/psql.argv"
script=""
previous=""
for arg in "$@"; do
    if [ "$previous" = "-f" ]; then script="$arg"; fi
    previous="$arg"
done
if [ -n "$script" ]; then cat "$script" > "$dir/psql.script"; fi
cat > "$dir/psql.stdin"
if [ -f "$dir/reply.stderr" ]; then cat "$dir/reply.stderr" >&2; fi
if [ -f "$dir/reply.stdout" ]; then cat "$dir/reply.stdout"; fi
if [ -f "$dir/reply.rc" ]; then exit "$(cat "$dir/reply.rc")"; fi
exit 0
"""


class ScriptResult(object):
    def __init__(self, completed):
        self.returncode = completed.returncode
        self.stdout = completed.stdout.decode("utf-8", "replace")
        self.stderr = completed.stderr.decode("utf-8", "replace")

    def json(self):
        return json.loads(self.stdout)


class RemoteScriptCase(unittest.TestCase):
    script_name = ""
    tools = ()

    def setUp(self):
        super(RemoteScriptCase, self).setUp()
        self.bash = shutil.which("bash")
        if not self.bash:
            self.skipTest("bash is not available")
        self.tmp = tempfile.mkdtemp(prefix="mss_sh_")
        self.addCleanup(shutil.rmtree, self.tmp, True)
        try:
            probe = subprocess.run([self.bash, "-c", PROBE, "probe", self.tmp] + list(self.tools),
                                   stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=60)
        except (OSError, subprocess.SubprocessError):
            self.skipTest("bash cannot be started")
        self.dir = probe.stdout.decode("utf-8", "replace").strip()
        if probe.returncode != 0 or not re.match(r"^/[A-Za-z0-9_./-]+$", self.dir):
            self.skipTest("this bash cannot run the remote scripts (missing tool or unusable temp path)")
        self.install_script()
        self.write("fake-psql", FAKE_PSQL)
        os.chmod(os.path.join(self.tmp, "fake-psql"), 0o755)
        os.mkdir(os.path.join(self.tmp, "run"))
        self.configure()

    def install_script(self):
        shutil.copyfile(os.path.join(REMOTE_DIR, self.script_name), os.path.join(self.tmp, self.script_name))

    def defaults(self):
        return {"SITE_ID": "site-124", "PSQL_BIN": self.dir + "/fake-psql", "PSQL_DATABASE": "testdb"}

    def configure(self, **overrides):
        values = self.defaults()
        values.update(overrides)
        lines = ["# test config"] + ["%s=%s" % (key, values[key]) for key in sorted(values) if values[key] is not None]
        self.write("site.conf", "\n".join(lines) + "\n")

    def write(self, name, text):
        with open(os.path.join(self.tmp, name), "w", encoding="utf-8", newline="\n") as handle:
            handle.write(text)

    def read(self, name):
        with open(os.path.join(self.tmp, name), "r", encoding="utf-8", newline="") as handle:
            return handle.read()

    def exists(self, name):
        return os.path.lexists(os.path.join(self.tmp, name))

    def reply(self, stdout="", stderr="", rc=0):
        self.write("reply.stdout", stdout)
        self.write("reply.stderr", stderr)
        self.write("reply.rc", str(rc))

    def forget_psql_call(self):
        for name in ("psql.argv", "psql.script", "psql.stdin"):
            if self.exists(name):
                os.remove(os.path.join(self.tmp, name))

    def run_script(self, original=None, args=(), stdin=""):
        env = dict(os.environ)
        env.pop("SSH_ORIGINAL_COMMAND", None)
        if original is not None:
            env["SSH_ORIGINAL_COMMAND"] = original
        completed = subprocess.run([self.bash, self.dir + "/" + self.script_name] + list(args),
                                   input=stdin.encode("utf-8"), stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                   env=env, timeout=120)
        return ScriptResult(completed)

    def psql_argv(self):
        return self.read("psql.argv").splitlines()


class ExportUsageScriptTests(RemoteScriptCase):
    script_name = "export_usage_daily.sh"
    tools = ("readlink", "date", "tr", "cut", "grep")

    def test_valid_request_runs_one_read_only_statement_with_psql_variables(self):
        payload = '{"site_id": "site-124", "row_count": 0, "rows": []}'
        self.reply(stdout=payload + "\n")
        result = self.run_script(original="2026-12-01 2026-12-03")
        self.assertEqual((result.returncode, result.stdout), (0, payload + "\n"), result.stderr)

        argv = self.psql_argv()
        self.assertEqual(argv[argv.index("ON_ERROR_STOP=1") - 1], "-v")
        for expected in ("site_id=site-124", "p_start=2026-12-01", "p_end=2026-12-03", "usage_exporter", "testdb",
                         "127.0.0.1", "-X", "-w"):
            self.assertIn(expected, argv)
        script = self.read("psql.script")
        self.assertIn("BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;", script)
        self.assertEqual(script.count("export_external_usage_daily("), 1)
        self.assertIn("export_external_usage_daily(:'p_start'::date, :'p_end'::date)", script)
        self.assertIn("COALESCE(SUM(e.actual_cost), 0)::text", script)
        self.assertIn("e.actual_cost::text", script)
        self.assertNotIn("2026-12-01", script)
        self.assertEqual(self.read("psql.stdin"), "")

    def test_anything_but_two_strict_dates_is_rejected_before_the_database(self):
        bad_requests = [
            None, "", "2026-12-01", "2026-12-01 2026-12-03 2026-12-05", "2026-12-01  2026-12-03",
            " 2026-12-01 2026-12-03", "2026-12-01 2026-12-03 ", "2026-12-01 2026-12-03;id",
            "2026-12-01 2026-12-03\nid", "'2026-12-01' '2026-12-03'", "$(id) 2026-12-03", "2026-12-01 2026-12-3",
            "2026-13-01 2026-12-03", "2026-02-30 2026-03-01", "2026-12-03 2026-12-01", "20261201 20261203",
            "--help", "/bin/sh -c id",
        ]
        for request in bad_requests:
            with self.subTest(request=request):
                result = self.run_script(original=request)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertEqual(result.json()["status"], "error")
                self.assertFalse(self.exists("psql.argv"))

    def test_command_line_arguments_are_rejected(self):
        result = self.run_script(original="2026-12-01 2026-12-03", args=["2026-11-01", "2026-12-03"])
        self.assertEqual(result.returncode, 2)
        self.assertFalse(self.exists("psql.argv"))

    def test_window_longer_than_the_local_limit_is_rejected(self):
        self.configure(MAX_WINDOW_DAYS="2")
        self.assertEqual(self.run_script(original="2026-12-01 2026-12-03").returncode, 2)
        self.assertFalse(self.exists("psql.argv"))
        self.reply(stdout="{}\n")
        self.assertEqual(self.run_script(original="2026-12-02 2026-12-03").returncode, 0)

    def test_database_error_is_reported_by_sqlstate_with_a_non_zero_exit(self):
        self.reply(rc=3, stderr="psql:/dev/fd/63:2: NOTICE:  00000: just saying\n"
                                "psql:/dev/fd/63:2: ERROR:  42501: permission denied for function x\n"
                                "LOCATION:  aclcheck_error, aclchk.c:3650\n")
        result = self.run_script(original="2026-12-01 2026-12-03")
        self.assertEqual(result.returncode, 5)
        self.assertEqual(result.json(), {"status": "error",
                                         "error": "sqlstate 42501: permission denied for function x"})

    def test_missing_output_or_bad_local_config_fail_closed(self):
        self.reply(stdout="\n")
        result = self.run_script(original="2026-12-01 2026-12-03")
        self.assertEqual((result.returncode, result.json()["status"]), (5, "error"))

        self.forget_psql_call()
        self.configure(SITE_ID="bad id")
        result = self.run_script(original="2026-12-01 2026-12-03")
        self.assertEqual((result.returncode, result.json()["status"]), (4, "error"))
        self.assertFalse(self.exists("psql.argv"))


class ApplyUserSyncScriptTests(RemoteScriptCase):
    script_name = "apply_user_sync.sh"
    tools = ("readlink", "date", "tr", "cut", "grep", "head", "sha256sum", "stat", "flock")

    OK = ('{"mode": "dry-run", "forced": false, "status": "ok", "inserted_count": 1, "disabled_count": 0, '
          '"reactivated_count": 0, "updated_count": 0, "disabled_emails": [], "reactivated_emails": []}')

    def defaults(self):
        values = super(ApplyUserSyncScriptTests, self).defaults()
        values.update({"SITE_ADMIN_WHITELIST": "admin@example.com, owner@example.com",
                       "FORCE_FLAG_FILE": self.dir + "/run/user-sync.force",
                       "LOCK_FILE": self.dir + "/run/user-sync.lock"})
        return values

    def snapshot(self):
        return users.encode_snapshot(users.build_snapshot(ACTIVE_USERS)[0])

    def send(self, **kwargs):
        kwargs.setdefault("stdin", users.frame_snapshot(self.snapshot()))
        return self.run_script(**kwargs)

    def variable(self, name):
        prefix = name + "="
        values = [item[len(prefix):] for item in self.psql_argv() if item.startswith(prefix)]
        self.assertEqual(len(values), 1, values)
        return values[0]

    def touch_force_flag(self, age_seconds=0):
        path = os.path.join(self.tmp, "run", "user-sync.force")
        with open(path, "w"):
            pass
        if age_seconds:
            stamp = os.path.getmtime(path) - age_seconds
            os.utime(path, (stamp, stamp))

    def test_default_mode_is_dry_run_and_remote_input_changes_nothing(self):
        self.reply(stdout=self.OK + "\n")
        result = self.send(original="--mode apply --force --whitelist nobody@example.com",
                           args=["apply", "--force"])
        self.assertEqual((result.returncode, result.stdout), (0, self.OK + "\n"), result.stderr)
        self.assertEqual(self.variable("mode"), "dry-run")
        self.assertEqual(self.variable("force"), "false")
        self.assertEqual(self.variable("whitelist"), "admin@example.com,owner@example.com")
        argv = self.psql_argv()
        self.assertEqual(argv[argv.index("ON_ERROR_STOP=1") - 1], "-v")
        self.assertIn("user_syncer", argv)
        script = self.read("psql.script")
        self.assertTrue(script.rstrip().endswith("ROLLBACK;"))
        self.assertNotIn("COMMIT;", script)
        self.assertEqual(script.count("apply_user_sync("), 1)
        self.assertIn("string_to_array(:'whitelist', ',')", script)

    def test_snapshot_reaches_psql_only_through_stdin(self):
        self.reply(stdout=self.OK + "\n")
        result = self.send()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.read("psql.stdin"), self.snapshot() + "\n")
        for text in ("\n".join(self.psql_argv()), self.read("psql.script"), result.stdout, result.stderr):
            for secret in (HASH_A, HASH_B, "alice@example.com"):
                self.assertNotIn(secret, text)
        leftovers = sorted(set(os.listdir(self.tmp)) | set(os.listdir(os.path.join(self.tmp, "run"))))
        self.assertEqual(leftovers, sorted(["apply_user_sync.sh", "fake-psql", "site.conf", "run", "reply.stdout",
                                            "reply.stderr", "reply.rc", "psql.argv", "psql.script", "psql.stdin",
                                            "user-sync.lock"]))

    def test_apply_mode_commits(self):
        self.configure(USER_SYNC_MODE="apply")
        self.reply(stdout=self.OK + "\n")
        self.assertEqual(self.send().returncode, 0)
        self.assertEqual(self.variable("mode"), "apply")
        script = self.read("psql.script")
        self.assertTrue(script.rstrip().endswith("COMMIT;"))
        self.assertNotIn("ROLLBACK;", script)

    def test_force_flag_is_used_once_in_apply_mode(self):
        self.configure(USER_SYNC_MODE="apply")
        self.reply(stdout=self.OK + "\n")
        self.touch_force_flag()
        self.assertEqual(self.send().returncode, 0)
        self.assertEqual(self.variable("force"), "true")
        self.assertFalse(self.exists("run/user-sync.force"))

        self.forget_psql_call()
        self.assertEqual(self.send().returncode, 0)
        self.assertEqual(self.variable("force"), "false")

    def test_dry_run_previews_force_without_consuming_it(self):
        self.reply(stdout=self.OK + "\n")
        self.touch_force_flag()
        self.assertEqual(self.send().returncode, 0)
        self.assertEqual(self.variable("force"), "true")
        self.assertTrue(self.exists("run/user-sync.force"))

    def test_stale_force_flag_is_removed_and_ignored(self):
        self.configure(USER_SYNC_MODE="apply", FORCE_MAX_AGE_SECONDS="600")
        self.reply(stdout=self.OK + "\n")
        self.touch_force_flag(age_seconds=3600)
        self.assertEqual(self.send().returncode, 0)
        self.assertEqual(self.variable("force"), "false")
        self.assertFalse(self.exists("run/user-sync.force"))

    def test_input_refused_before_the_database_keeps_the_force_flag(self):
        self.configure(USER_SYNC_MODE="apply")
        self.touch_force_flag()
        result = self.send(stdin="0" * 64 + "\n" + self.snapshot() + "\n")
        self.assertEqual(result.returncode, 3)
        self.assertIs(result.json()["force_consumed"], False)
        self.assertTrue(self.exists("run/user-sync.force"))

    def test_failure_after_the_force_flag_was_used_says_so(self):
        # 标志在调用数据库前删除（最多生效一次）；之后被函数拒绝或数据库失败都不恢复，但要明说。
        self.configure(USER_SYNC_MODE="apply")
        replies = (
            (3, "psql:/dev/fd/63:20: ERROR:  P0001: apply_user_sync refused: whitelist email x has no account\n", 3),
            (2, 'psql: error: connection to server at "127.0.0.1", port 5432 failed: Connection refused\n', 5),
        )
        for rc, stderr, expected_exit in replies:
            with self.subTest(rc=rc):
                self.forget_psql_call()
                self.touch_force_flag()
                self.reply(rc=rc, stderr=stderr)
                result = self.send()
                self.assertEqual(result.returncode, expected_exit, result.stderr)
                self.assertEqual(self.variable("force"), "true")
                self.assertIs(result.json()["force_consumed"], True)
                self.assertIn("force flag was used up", result.stderr)
                self.assertFalse(self.exists("run/user-sync.force"))

    def test_force_flag_must_be_a_regular_file(self):
        try:
            os.symlink(os.path.join(self.tmp, "site.conf"), os.path.join(self.tmp, "run", "user-sync.force"))
        except (OSError, NotImplementedError, AttributeError):
            self.skipTest("symlinks are not available here")
        result = self.send()
        self.assertEqual((result.returncode, result.json()["status"]), (3, "refused"))
        self.assertFalse(self.exists("psql.argv"))
        self.assertTrue(self.exists("site.conf"))

    def test_corrupted_or_truncated_input_is_refused_before_the_database(self):
        snapshot = self.snapshot()
        framed = users.frame_snapshot(snapshot)
        bad_inputs = {
            "empty": "",
            "checksum only": framed.split("\n")[0] + "\n",
            "no checksum line": snapshot + "\n",
            "wrong checksum": "0" * 64 + "\n" + snapshot + "\n",
            "truncated body": framed[: len(framed) - 40],
            "body cut inside": framed[: len(framed) // 2] + "]\n",
            "two body lines": framed + "[]\n",
            "not an array": users.frame_snapshot('{"users": []}'),
        }
        for name in sorted(bad_inputs):
            with self.subTest(name):
                result = self.send(stdin=bad_inputs[name])
                self.assertEqual(result.returncode, 3, result.stderr)
                self.assertEqual(result.json()["status"], "refused")
                self.assertFalse(self.exists("psql.argv"))
                self.assertNotIn(HASH_A, result.stdout + result.stderr)

    def test_empty_or_malformed_whitelist_is_refused_before_the_database(self):
        for whitelist in ("", "   ", None, "not-an-email", "admin@example.com;DROP"):
            with self.subTest(whitelist=whitelist):
                self.configure(SITE_ADMIN_WHITELIST=whitelist)
                result = self.send()
                self.assertEqual(result.returncode, 3, result.stderr)
                self.assertEqual(result.json()["status"], "refused")
                self.assertFalse(self.exists("psql.argv"))

    def test_bad_local_mode_is_a_config_error(self):
        self.configure(USER_SYNC_MODE="force")
        result = self.send()
        self.assertEqual((result.returncode, result.json()["status"]), (4, "error"))
        self.assertFalse(self.exists("psql.argv"))

    def test_function_refusal_is_reported_as_refused_with_its_reason(self):
        self.configure(USER_SYNC_MODE="apply")
        self.reply(rc=3, stderr="psql:/dev/fd/63:20: NOTICE:  00000: checking\n"
                                "psql:/dev/fd/63:20: ERROR:  P0001: refusing to disable 40 users without force\n"
                                "CONTEXT:  PL/pgSQL function apply_user_sync(jsonb,text[],boolean) line 30 at RAISE\n"
                                "LOCATION:  exec_stmt_raise, pl_exec.c:3911\n")
        result = self.send()
        self.assertEqual(result.returncode, 3)
        self.assertEqual(result.json(), {"status": "refused", "mode": "apply", "sqlstate": "P0001",
                                         "error": "refusing to disable 40 users without force",
                                         "force_consumed": False})
        self.assertNotIn("force flag", result.stderr)

    def test_database_errors_are_not_echoed(self):
        self.reply(rc=3, stderr="psql:/dev/fd/63:4: ERROR:  22P02: invalid input syntax for type json\n"
                                "DETAIL:  Token \"%s\" is invalid.\n"
                                "CONTEXT:  JSON data, line 1: [{\"password_hash\":\"%s\"...\n" % (HASH_A, HASH_B))
        result = self.send()
        self.assertEqual(result.returncode, 5)
        self.assertEqual(result.json(), {"status": "error", "mode": "dry-run", "sqlstate": "22P02",
                                         "error": "database error; see the PostgreSQL log on this site",
                                         "force_consumed": False})
        for secret in (HASH_A, HASH_B, "invalid input syntax"):
            self.assertNotIn(secret, result.stdout + result.stderr)

    def test_connection_failure_and_missing_result_are_errors(self):
        self.reply(rc=2, stderr='psql: error: connection to server at "127.0.0.1", port 5432 failed: '
                                'FATAL:  password authentication failed for user "user_syncer"\n')
        result = self.send()
        self.assertEqual((result.returncode, result.json()["status"], result.json()["sqlstate"]), (5, "error", ""))

        self.reply(stdout="\n")
        result = self.send()
        self.assertEqual((result.returncode, result.json()["status"]), (5, "error"))


if __name__ == "__main__":
    unittest.main()
