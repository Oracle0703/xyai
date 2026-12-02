"""Compare mode B client session summaries and 118 events without altering either source."""
import argparse
from collections import Counter, defaultdict
from datetime import datetime, timedelta, timezone
import json
import math
from pathlib import Path

from report import atomic, ZONE


def timestamp(value):
    if isinstance(value, str):
        dt = datetime.fromisoformat(value.replace("Z", "+00:00"))
        if dt.tzinfo is None:
            raise ValueError("timestamp has no timezone")
        value = dt.timestamp()
    if isinstance(value, bool) or not isinstance(value, (int, float)) or not math.isfinite(value):
        raise ValueError("invalid timestamp")
    return value


def label(ts):
    return datetime.fromtimestamp(ts, ZONE).isoformat(timespec="milliseconds")


def minutes(begin, finish, first, last):
    if finish < first or begin >= last:
        return []
    lo = int(max(begin, first) // 60) * 60
    hi = int(min(finish, last - 0.001) // 60) * 60
    return range(lo, hi + 60, 60)


def load_rows(path, issues):
    with path.open(encoding="utf-8-sig") as stream:
        for number, line in enumerate(stream, 1):
            try:
                record = json.loads(line)
                if not isinstance(record, dict):
                    raise ValueError()
            except ValueError:
                issues.append({"source":path.name,"line":number,"issue":"invalid_json_record"})
                continue
            yield number, record


def quantile(values, q):
    if not values:
        return None
    return sorted(values)[max(0, math.ceil(q * len(values)) - 1)]


def choose_fields(obj, keys):
    return {k:obj[k] for k in keys if k in obj}


def number(value):
    return isinstance(value,(int,float)) and not isinstance(value,bool) and math.isfinite(value) and value >= 0


def ratio_summary(rows):
    if not rows:
        return {"observed_sessions":0,"known_lost":None,"known_denominator":None,
                "loss_pct_complete_sessions":None,"max_loss_run":None,"uncertain_sessions":0}
    complete = [r for r in rows if r.get("unknown_loss") == 0 and number(r.get("sent"))
                and number(r.get("lost_packets")) and r["sent"] >= r["lost_packets"]]
    den = sum(r["sent"] for r in complete)
    lost = sum(r["lost_packets"] for r in complete)
    known = [r["lost_packets"] for r in rows if number(r.get("lost_packets"))]
    return {"observed_sessions":len(rows), "complete_directional_sessions":len(complete),
            "known_lost":sum(known) if known else None,"known_denominator":den if complete else None,
            "complete_session_lost":lost if complete else None,
            "loss_pct_complete_sessions":100*lost/den if den else None,
            "max_loss_run":max((r["max_loss_run"] for r in rows if number(r.get("max_loss_run"))),default=None),
            "uncertain_sessions":len(rows)-len(complete)}


def compare(server_data, peer, day, out, offset_ms=None, uncertainty_ms=None):
    first = datetime.strptime(day, "%Y%m%d").replace(tzinfo=ZONE).timestamp()
    last = first + 86400
    if (offset_ms is not None and not math.isfinite(offset_ms) or uncertainty_ms is not None and
        (not number(uncertainty_ms) or offset_ms is None)):
        raise ValueError("clock uncertainty needs a finite offset and nonnegative uncertainty")
    server, peer, out = (Path(p).resolve() for p in (server_data, peer, out))
    if not server.is_dir() or not peer.exists():
        raise FileNotFoundError("server data or peer input missing")
    if out == server or server in out.parents or (peer.is_dir() and (out == peer or peer in out.parents)):
        raise ValueError("choose a separate output directory outside both source directories")
    files = sorted(peer.glob("probes-????????.jsonl")) if peer.is_dir() else [peer]
    if not files:
        raise FileNotFoundError("peer directory contains no probes-YYYYMMDD.jsonl")
    offset = (offset_ms or 0) * .001
    state = ("unknown_offset" if offset_ms is None else "offset_uncertainty_unknown" if uncertainty_ms is None
             else "uncertainty_above_one_second" if uncertainty_ms > 1000 else "offset_and_error_supplied")
    index = defaultdict(lambda:dict(peer_rows=[],server_events=[]))
    row_list, event_list, issues = [], [], []
    groups = defaultdict(list)
    unknown_by_session = {}
    failed = Counter()
    health = []
    unsupported_mode = 0
    for f in files:
        for n, r in load_rows(f, issues):
            kind = r.get("kind")
            if kind not in ("health","irtt"):
                continue
            if kind == "irtt" and r.get("mode") not in (None,"B"):
                unsupported_mode += 1
                continue
            ref = "%s:%d" % (f.name,n)
            try:
                ts = timestamp(r["ts"])
                begin, finish = timestamp(r["start"]) if r.get("start") else ts, ts
                if kind == "health" and number(r.get("total_ms")):
                    finish += r["total_ms"] / 1000
                if finish < begin:
                    raise ValueError()
            except (KeyError,TypeError,ValueError,OverflowError):
                issues.append({"source":ref,"issue":"invalid_time"})
                continue
            spans = minutes(begin+offset,finish+offset,first,last)
            if not spans:
                continue
            for minute in spans:
                index[minute]["peer_rows"].append(ref)
            record = dict(source=ref,kind=kind,begin_peer=label(begin),end_peer=label(finish),
                          approximate_start_118=label(begin+offset),approximate_end_118=label(finish+offset))
            # Keep directional summaries intact and preserve packet sequence fields when a peer exports them.
            record.update(choose_fields(r,("direction","ok","mode","sent","lost_packets","unknown_loss",
                          "loss_pct","max_loss_run","jitter_p95_ms","rtt_min_ms","rtt_p50_ms","rtt_p95_ms",
                          "late_round_trips","status","connect_ms","ttfb_ms","total_ms","error","seqno",
                          "lost_seqnos","unknown_seqnos")))
            row_list.append(record)
            direction = r.get("direction")
            if r.get("ok") is not True:
                failed[kind] += 1
            elif kind == "health":
                health.append(r)
            elif direction in ("s2c","c2s"):
                groups[direction].append(record)
                # irtt duplicates a session's unresolved round trips across its two direction summaries.
                # De-duplicate only when a true session start is present.
                if r.get("start") and number(r.get("unknown_loss")):
                    session = str(r["start"])
                    if session in unknown_by_session and unknown_by_session[session] != r["unknown_loss"]:
                        issues.append({"source":ref,"issue":"inconsistent_session_unknown_loss"})
                    unknown_by_session[session] = max(unknown_by_session.get(session,0),r["unknown_loss"])
    event_file = server / "events.jsonl"
    if event_file.exists():
        for n, e in load_rows(event_file, issues):
            try:
                begin, finish = timestamp(e["start"]),timestamp(e["end"])
                if finish < begin:
                    raise ValueError()
            except (KeyError,TypeError,ValueError,OverflowError):
                issues.append({"source":"events.jsonl:%d" % n,"issue":"invalid_time"})
                continue
            spans = minutes(begin,finish,first,last)
            if spans:
                item = choose_fields(e,("direction","group","tags","severity","prefixes","scope","metrics_file","evidence"))
                item.update(source="events.jsonl:%d" % n,start=label(begin),end=label(finish))
                event_list.append(item)
                for minute in spans:
                    index[minute]["server_events"].append(item["source"])
    clock = dict(state=state,peer_to_118_offset_ms=offset_ms,uncertainty_ms=uncertainty_ms,
                 convention="118 时间约等于内网时间加修正值。窗口并排反映关联线索，两端先后仍受实测误差限制。")
    result = dict(day=day,timezone="Asia/Shanghai",clock=clock,
                  udp={d:ratio_summary(groups[d]) for d in ("c2s","s2c")},
                  unresolved_packets_with_session_id=sum(unknown_by_session.values()) if unknown_by_session else None,
                  health={"ok":len(health),"failed":failed["health"],
                          "p95_ttfb_ms":quantile([h["ttfb_ms"] for h in health if number(h.get("ttfb_ms"))],.95)},
                  failed_udp_sessions=failed["irtt"],peer_sources=[f.name for f in files],
                  server_events_available=event_file.exists(),unsupported_mode_rows=unsupported_mode,
                  peer_rows=row_list,server_events=event_list,
                  windows=[dict(minute=label(k),**index[k]) for k in sorted(index)],input_issues=issues)
    ol = [out / (day + "-peer." + suffix) for suffix in ("json","md")]
    for p in ol:
        if p.resolve() in files or p.resolve() == event_file.resolve():
            raise ValueError("output overlaps an input file")
    out.mkdir(parents=True, exist_ok=True,mode=0o700)
    atomic(ol[0],json.dumps(result,indent=2,ensure_ascii=False)+"\n")
    clock_text = {"unknown_offset":"两端时钟偏移未知，按各自主机显示时间并排。跨端先后与归因均待确认。",
                  "offset_uncertainty_unknown":"已采用人工提供的时钟修正值，误差未知。跨端先后与归因均待确认。",
                  "uncertainty_above_one_second":"时钟修正误差超过 1 秒。跨端先后与归因均待确认。",
                  "offset_and_error_supplied":"已按提供的时钟偏移与误差对齐，同窗为相关线索。"}
    lines = ["# %s 内网探针对照日报" % day,"",clock_text[state],"",
             "| 方向 | 有效会话 | 确认丢包数 | 方向可判定会话的丢包率 | 最长确认连续丢包 |",
             "| --- | ---: | ---: | ---: | ---: |"]
    for d,s in result["udp"].items():
        pct = s["loss_pct_complete_sessions"]
        lines.append("| %s | %d | %s | %s | %s |" % (d,s["observed_sessions"],s["known_lost"],
                     "未知" if pct is None else "%.3f%%" % pct,s["max_loss_run"]))
    lines.extend(["","按会话起始时间去重后，方向待定包数为 %s。原始探针提供的包序号字段保留在 JSON 中，未导出序号的会话可按源文件行号复核摘要。"
                  % result["unresolved_packets_with_session_id"],
                  "","健康检查成功 %d 次，失败 %d 次，成功样本首字节耗时 P95 为 %s ms。" %
                  (len(health),failed["health"],result["health"]["p95_ttfb_ms"]),
                  "","## 客户端探针与 118 事件的分钟窗口","",
                  "跨分钟的会话可出现在多个窗口，整日计数按源记录计算一次。JSON 保存所有窗口、数据源行号和错误。","",
                  "| 北京时间 | 内网记录数 | 118 事件数 |","| --- | ---: | ---: |"])
    for win in result["windows"]:
        if win["server_events"] or not event_file.exists() and win["peer_rows"]:
            lines.append("| %s | %s | %s |" % (win["minute"],len(win["peer_rows"]),len(win["server_events"]) if event_file.exists() else "缺少文件"))
    if not event_file.exists():
        lines += ["","118 事件文件缺失。"]
    elif not event_list:
        lines += ["","所选日期的 118 事件文件中没有记录。"]
    atomic(ol[1],"\n".join(lines)+"\n")
    return result


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--server-data",required=True)
    p.add_argument("--peer",required=True)
    p.add_argument("--day",required=True,metavar="YYYYMMDD")
    p.add_argument("--out",required=True)
    p.add_argument("--peer-to-server-offset-ms",type=float)
    p.add_argument("--offset-uncertainty-ms",type=float)
    a = p.parse_args()
    compare(a.server_data,a.peer,a.day,a.out,a.peer_to_server_offset_ms,a.offset_uncertainty_ms)
