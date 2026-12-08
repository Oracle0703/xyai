"""Summarize an Asia/Shanghai sampling day; optional read-only exported usage CSV."""
import argparse
import csv
import gzip
import json
import os
import re
import tempfile
from collections import Counter, defaultdict
from datetime import datetime, timedelta, timezone
from pathlib import Path

from classify import epoch
from collector import prefix

ZONE = timezone(timedelta(hours=8))


def parse_datetime(value):
    """Parse PostgreSQL and ISO timestamps on Python 3.8."""
    text = str(value).strip().replace("Z", "+00:00")
    # PostgreSQL may render Asia/Shanghai as +08 rather than +08:00.
    text = re.sub(r"([+-]\d{2})$", r"\1:00", text)
    # PostgreSQL trims trailing zeros; Python 3.8 needs exactly six digits.
    text = re.sub(r"\.(\d{1,6})\d*(?=$|[+-])", lambda m: "." + m[1].ljust(6, "0"), text)
    return datetime.fromisoformat(text)


def local(ts):
    return datetime.fromtimestamp(ts, ZONE).isoformat(timespec="seconds")


def json_rows(path, issues):
    opener = gzip.open if path.suffix == ".gz" else open
    try:
        with opener(path, "rt", encoding="utf-8") as stream:
            for index, line in enumerate(stream, 1):
                try:
                    yield json.loads(line)
                except (ValueError, TypeError):
                    issues.append("%s:%s 行不完整" % (path.name, index))
    except (OSError, EOFError) as exc:
        issues.append("%s 读取异常 %s" % (path.name, type(exc).__name__))


def atomic(path, text):
    with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", dir=path.parent,
                                     prefix=path.name + ".", delete=False) as fh:
        name = fh.name
        fh.write(text)
    try:
        os.replace(name, path)
    finally:
        if os.path.exists(name):
            os.unlink(name)


def gap_list(timestamps, start, end, period):
    result = []
    prev = start
    for ts in sorted(timestamps):
        if ts - prev > 2.5 * period:
            result.append([local(prev), local(ts)])
        prev = ts
    if end - prev > 2.5 * period:
        result.append([local(prev), local(end)])
    return result


def usage_matches(path, events, start, end, slow_ms, errors):
    matches = []
    with open(path, encoding="utf-8-sig", newline="") as src:
        for i, row in enumerate(csv.DictReader(src), 2):
            try:
                dt = parse_datetime(row["created_at"])
                finish = (dt if dt.tzinfo else dt.replace(tzinfo=ZONE)).timestamp()
                duration = float(row["duration_ms"])
                begin = finish - duration / 1000
                if duration < slow_ms or finish < start or begin >= end:
                    continue
                net = prefix(row["ip_address"]) if row.get("ip_address") else None
            except (ValueError, KeyError, TypeError):
                errors.append("CSV 第 %s 行无法解析" % i)
                continue
            overlap = [e for e in events if e.get("end", 0) >= begin and e.get("start", finish + 1) <= finish
                       and (not e.get("prefixes") or net in e["prefixes"])]
            matches.append({"request_id": row.get("request_id"), "prefix": net, "model": row.get("model"),
                            "start_approx": local(begin), "end_approx": local(finish),
                            "duration_ms": duration, "first_token_ms": row.get("first_token_ms"),
                            "events": [{k:e.get(k) for k in ("start", "direction", "tags", "prefixes")} for e in overlap]})
    return matches


def write_daily(data_dir, day_yyyymmdd, usage_csv=None, slow_ms=10000):
    root = Path(data_dir)
    day = str(day_yyyymmdd)
    start = datetime.strptime(day, "%Y%m%d").replace(tzinfo=ZONE).timestamp()
    end = min(start + 86400, datetime.now(tz=ZONE).timestamp())
    dest = root / "daily"
    dest.mkdir(exist_ok=True, mode=0o700)
    issues, times, tcp_sampled, tcp_host, clock, capture, events = [], [], [], [], [], [], []
    peak = defaultdict(float)
    traffic, observed = Counter(), Counter()
    socket_failures = 0
    for path in sorted(root.glob("metrics-%s-*.jsonl.gz" % day)):
        for sample in json_rows(path, issues):
            ts = epoch(sample["ts"])
            if not start <= ts < end:
                continue
            times.append(ts)
            host = sample.get("host", {})
            errors = sample.get("errors", {})
            socket_failures += int(bool(errors) or not sample.get("pid"))
            groups = sample.get("groups", {})
            for key, g in groups.items():
                for direction, metric in ([("s2c", "bytes_sent"), ("c2s", "bytes_received")] if key == "client"
                                           else [("s2u", "bytes_sent"), ("u2s", "bytes_received")]):
                    if g.get(metric) is not None:
                        traffic[direction] += g[metric]
                        observed[direction] += 1
            host_retrans = host.get("delta", {}).get("Tcp.RetransSegs")
            if host_retrans is not None and not errors and sample.get("interval") is not None:
                tcp_host.append(host_retrans)
                tcp_sampled.append(sum(g.get("retrans_segs") or 0 for g in groups.values()))
            for iface, data in host.get("ifaces", {}).items():
                if data.get("rx_mbps") is not None and data.get("tx_mbps") is not None:
                    peak[iface] = max(peak[iface], data["rx_mbps"] + data["tx_mbps"])
            if "clock" in host:
                value = host["clock"]
                clock.append({"ts": local(ts), "state": value})
            if sample.get("capture"):
                capture.append((ts, sample["capture"]))
    probes = defaultdict(list)
    failed = Counter()
    invalid_tls = 0
    probe_path = root / ("probes-%s.jsonl" % day)
    if probe_path.exists():
        for p in json_rows(probe_path, issues):
            ts = epoch(p["ts"])
            if start <= ts < end:
                probes[p.get("kind", "unknown")].append(ts)
                failed[p.get("kind", "unknown")] += int(not p.get("ok"))
                invalid_tls += int(p.get("kind") == "tls" and p.get("route_valid") is not True)
    for path in [root / "events.jsonl"]:
        if path.exists():
            for e in json_rows(path, issues):
                when = e.get("start", e.get("ts", 0))
                if not when or not start <= epoch(when) < end:
                    continue
                events.append({k: e[k] for k in ("id", "event_id", "start", "end", "direction", "group", "tags",
                                     "severity", "prefixes", "scope", "features", "metrics_file") if k in e})
    probe_periods = {"tls":30, "irtt":60, "pmtu":3600, "icmp":10, "health":10}
    probe_quality = {kind: {"rows":len(probes[kind]), "failed":failed[kind],
                            "gaps":gap_list(probes[kind], start, end, probe_periods[kind])}
                     for kind in probe_periods}
    bounds = {"sample_count": len(times), "first_sample": local(min(times)) if times else None,
              "last_sample": local(max(times)) if times else None}
    known_retrans, all_retrans = sum(tcp_sampled), sum(tcp_host)
    quality = {**bounds, "sample_gaps_over_75s":gap_list(times, start, end, 30), "socket_errors":socket_failures,
               "observed_socket_retrans_segs":known_retrans if tcp_sampled else None,
               "host_retrans_segs":all_retrans if tcp_host else None,
               "socket_to_host_retrans_ratio":known_retrans / all_retrans if all_retrans else None,
               "coverage_note":"同一采样间隔、按重传段数对账。分母含全机非业务流量，短连接与无计数段影响分子。",
               "probes":probe_quality, "invalid_or_unverified_tls":invalid_tls,
               "clock":clock, "kernel_drops_last_in_process":capture[-1][1].get("kernel_drops") if capture else None,
               "capture_unknown_segments_last_in_process":capture[-1][1].get("segments_without_drop_count") if capture else None,
               "read_errors":issues}
    reasons = ["隧道与公司出口的额定容量及对端利用率、队列和丢弃数据缺失。",
               "阶段 1 需慢请求样本与业务时间窗支持上游服务耗时归因。"]
    if not probes["irtt"]:
        reasons.append("无客户端双向 UDP 样本。客户端到 118 的乱序计数不能换算为单向丢包率。")
    if not clock or any("NTPSynchronized=no" in record["state"] or "Not synchronised" in record["state"]
                        for record in clock):
        reasons.append("时钟同步缺少保证，跨主机时间先后关系无法确认。")
    for row in clock:
        offset = re.search(r"System time\s*:\s*([0-9.]+) seconds", row["state"])
        if offset and float(offset[1]) > 1:
            reasons.append("观测到时钟偏移超过 1 秒，跨主机时间顺序无法确认。")
            break
    if not times:
        reasons.append("当天缺少被动采样。")
    facts = {"observed_bytes": {k:int(traffic[k]) if observed[k] else None for k in ("c2s","s2c","s2u","u2s")},
             "peak_combined_mbps": dict(peak), "event_count": len(events)}
    result = dict(day=day, timezone="Asia/Shanghai", facts=facts, events=events,
                  unknowns=reasons, quality=quality)
    if usage_csv:
        result["slow_request_matches"] = usage_matches(usage_csv, events, start, end, slow_ms, issues)
        result["request_timing_note"] = "usage_logs.created_at 在记录用量时取 time.Now()，按耗时回推。异步调度可使近似窗口偏移。"
    atomic(dest / (day + ".json"), json.dumps(result, ensure_ascii=False, indent=2) + "\n")
    lines = ["# %s 链路观测日报" % day, "", "## 已确认事实", "",
             "采样 %s 次，北京时间 %s 至 %s。" % (len(times), bounds["first_sample"], bounds["last_sample"]),
             "", "| 方向 | 可配对套接字的字节增量 |", "| --- | ---: |"]
    lines.extend("| %s | %s |" % (k, v if v is not None else "未知") for k,v in facts["observed_bytes"].items())
    lines += ["", "## 待核实事件", "", "共 %s 条窗口记录。完整记录可按时间查询同日日报 JSON。" % len(events)]
    lines.extend("- %s %s %s %s" % (local(e["start"]), e.get("direction", "?"), ", ".join(e.get("tags", [])),
                                      ", ".join(e.get("prefixes", []))) for e in events[:30] if "start" in e)
    lines += ["", "## 尚无结论的部分", ""] + ["- " + reason for reason in reasons]
    lines += ["", "## 采集质量", "", "- 重传段对账 %s / %s，分母含全机流量。" % (known_retrans, all_retrans),
              "- 套接字采集失败 %s 次，采样间隔异常或窗口缺失 %s 段。" % (socket_failures, len(quality["sample_gaps_over_75s"])),
              "- 最近一次可见的采集进程抓包内核丢弃计数 %s。" % quality["kernel_drops_last_in_process"],
              "- 最新时钟观测 %s。" % (clock[-1]["state"].replace("\n", " ") if clock else "未知"),
              "- 校验失败或缺少同路由依据的 TLS 记录 %s 条。" % invalid_tls,
              "", "| 探针 | 记录数 | 失败数 | 缺失时段数 |", "| --- | ---: | ---: | ---: |"]
    lines.extend("| %s | %s | %s | %s |" % (k,v["rows"],v["failed"],len(v["gaps"])) for k,v in probe_quality.items())
    if usage_csv:
        lines += ["", "## 慢请求对齐", "", result["request_timing_note"],
                  "", "| 请求 ID | 客户端前缀 | 耗时毫秒 | 时间重叠的事件数 |", "| --- | --- | ---: | ---: |"]
        lines.extend("| %s | %s | %s | %s |" % (r["request_id"], r["prefix"], r["duration_ms"], len(r["events"]))
                     for r in result["slow_request_matches"][:100])
    atomic(dest / (day + ".md"), "\n".join(lines) + "\n")
    return result


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--data-dir", default="/var/lib/xyai-netprobe/data")
    cli.add_argument("--day", required=True, metavar="YYYYMMDD")
    cli.add_argument("--usage-csv")
    cli.add_argument("--slow-ms", type=int, default=10000)
    args = cli.parse_args()
    write_daily(args.data_dir, args.day, args.usage_csv, args.slow_ms)
