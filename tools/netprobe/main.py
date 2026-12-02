"""118 observation service. Wall time identifies evidence, monotonic time schedules work."""
import argparse
from collections import Counter, deque
from datetime import datetime
import fcntl
import gzip
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import threading
import time

from classify import classify_window
from collector import PassiveCollector
from evidence import EvidenceManager
from probes import ProbeRunner


def json_line(value):
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"), allow_nan=False) + "\n"


def append(path, value):
    opener = gzip.open if path.suffix == ".gz" else open
    with opener(path, "at", encoding="utf-8") as out:
        out.write(json_line(value))


def replace_json(path, value):
    temp = path.with_suffix(".tmp")
    temp.write_text(json_line(value), encoding="utf-8")
    os.replace(str(temp), str(path))


def rotate_events(path, cutoff):
    if not path.is_file():
        return
    temp = path.with_suffix(".tmp")
    with path.open(encoding="utf-8") as src, temp.open("w", encoding="utf-8") as dest:
        for line in src:
            try:
                end = float(json.loads(line)["end"])
            except (ValueError, TypeError, KeyError):
                dest.write(line)
                continue
            if end >= cutoff:
                dest.write(line)
    os.replace(str(temp), str(path))


def work_hours(local, settings):
    return local.weekday() in settings["weekdays"] and settings["start"] <= local.hour < settings["end"]


def run(config, root, duration):
    os.umask(0o077)
    root.mkdir(parents=True, exist_ok=True, mode=0o700)
    lock = (root / "collector.lock").open("a")
    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    stop = threading.Event()
    for sig in (signal.SIGTERM, signal.SIGINT):
        signal.signal(sig, lambda *_: stop.set())
    schedule = config["schedule"]
    passive = PassiveCollector(config)
    probes = ProbeRunner(config)
    evidence = EvidenceManager(root, config)
    since = time.time()
    start = next_sample = time.monotonic()
    next_status = 0
    day = datetime.now().strftime("%Y%m%d")
    hour = None
    recent_probes, samples = deque(), []
    sources, counts, probe_counts = {}, Counter(), Counter()
    kinds_last = {}
    active_evidence = {}
    report_job = None
    disk_low = False
    last_capture = {}
    def summarize(state):
        replace_json(root / "summary.json", dict(state=state, started=since, updated=time.time(),
                     counts=dict(counts), probe_counts=dict(probe_counts), latest_probes=kinds_last,
                     evidence=last_capture, retention_days=config["evidence"]["retention_days"],
                     public_combined_mbps=config["public_combined_mbps"],
                     udp_mode=config["probes"]["irtt"].get("mode"), disk_low=disk_low))
    def flush_window():
        if not samples:
            return
        rows = [p for _, p in recent_probes]
        for event in classify_window(samples, rows, config):
            counts["events"] += 1
            eid = "%d-%s-%d" % (since, event["direction"], counts["events"])
            target = event.get("target")
            targets = {"tunnel": config["evidence"].get("tunnel_peer")}
            if target:
                key = "client" if event["direction"] in ("c2s", "s2c") else "upstream"
                targets[key] = target
            event["event_id"] = eid
            now_event = time.time()
            signature = json.dumps({k: event.get(k) for k in ("direction", "group", "tags", "prefixes")},
                                   sort_keys=True, separators=(",", ":"))
            previous = active_evidence.get(signature)
            event_path = None
            if previous and now_event <= previous["until"]:
                event_path = evidence.extend(previous["path"], now_event)
            if event_path is None:
                event_path = evidence.trigger(eid, now_event, {k:v for k,v in targets.items() if v})
            active_evidence[signature] = {"path": event_path, "until": now_event + 120}
            event["evidence"] = event_path
            event["metrics_file"] = datetime.fromtimestamp(samples[0]["ts"]).strftime("metrics-%Y%m%d-%H.jsonl.gz")
            append(root / "events.jsonl", event)
        samples.clear()
    try:
        while not stop.is_set() and (not duration or time.monotonic()-start < duration):
            mono, now = time.monotonic(), time.time()
            local = datetime.fromtimestamp(now)
            active_hours = work_hours(local, schedule)
            last_capture = evidence.tick(now, active_hours)
            if last_capture["low_disk"]:
                if not disk_low:
                    probes.close()
                    append(root / "events.jsonl", dict(start=now,end=now,direction="host",tags=["low_disk"]))
                    disk_low = True
                    summarize("paused_low_disk")
                stop.wait(5)
                continue
            if disk_low:
                probes = ProbeRunner(config)
                disk_low = False
                samples.clear()
                recent_probes.clear()
            for row in probes.poll(sources):
                append(root / local.strftime("probes-%Y%m%d.jsonl"), row)
                recent_probes.append((now, row))
                kind = row["kind"]
                probe_counts[kind] += 1
                kinds_last[kind] = {k:row[k] for k in ("ts","ok","route_valid") if k in row}
            while recent_probes and recent_probes[0][0] < now - 310:
                recent_probes.popleft()
            if mono >= next_sample:
                if samples and int(samples[0]["ts"]//60) != int(now//60):
                    flush_window()
                sample = passive.sample()
                sources = sample["business_sources"]
                sample["capture"] = last_capture
                append(root / local.strftime("metrics-%Y%m%d-%H.jsonl.gz"), sample)
                samples.append(sample)
                counts["samples"] += 1
                next_sample = mono + schedule["work_seconds" if active_hours else "off_seconds"]
            if local.strftime("%Y%m%d%H") != hour:
                hour = local.strftime("%Y%m%d%H")
                rotate_events(root/"events.jsonl", now-86400*config["evidence"]["retention_days"])
            if local.strftime("%Y%m%d") != day and report_job is None:
                report_job = subprocess.Popen([sys.executable, "-c",
                    "from report import write_daily; import sys; write_daily(sys.argv[1],sys.argv[2])",str(root),day],
                    cwd=str(Path(__file__).resolve().parent))
                day = local.strftime("%Y%m%d")
            if report_job is not None and report_job.poll() is not None:
                counts["reports_ok" if report_job.returncode == 0 else "report_errors"] += 1
                report_job = None
            if mono >= next_status:
                summarize("running")
                next_status = mono + 30
            stop.wait(1)
    finally:
        try:
            if not disk_low:
                flush_window()
        finally:
            evidence.close()
            passive.close()
            probes.close()
            if report_job and report_job.poll() is None:
                report_job.wait(timeout=30)
        summarize("stopped")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--config", default="/etc/xyai-netprobe/config.json")
    ap.add_argument("--data-dir", default="/var/lib/xyai-netprobe/data")
    ap.add_argument("--duration", type=int, default=0, help="Stop after this many seconds (0 = continuous)")
    args = ap.parse_args()
    run(json.loads(Path(args.config).read_text()), Path(args.data_dir), args.duration)
