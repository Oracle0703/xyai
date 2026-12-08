"""Header-only pcap rotation and incident preservation on the 118 host."""

import hashlib
import ipaddress
import json
import os
from pathlib import Path
import re
import shutil
import signal
import stat
import subprocess
import time


GIB = 1024 ** 3
SEGMENT_SECONDS = 60
RING_SECONDS = 600
BEFORE, AFTER = 300, 120
SEGMENT_LIMIT = 64 * 1024 ** 2
# A capture that fills a segment is resumed within the same minute, at most
# this many segments per capture per minute so the ring stays bounded.
SEGMENTS_PER_SLOT = 4
SEGMENT = re.compile(r"^([0-9]{9,12})-(client4|upstream4|upstream6)\.(pcap|stats.json)$")
EVENT = re.compile(r"^event-([0-9]{9,12})-[0-9a-f]{16}$")
TRACE = re.compile(r"^mtr-(client|upstream|tunnel)\.txt$")
METRIC = re.compile(r"^(?:metrics-[0-9]{8}-[0-9]{2}\.jsonl\.gz|probes-[0-9]{8}\.jsonl)$")


def _private_dir(path):
    if path.is_symlink():
        raise ValueError("symlink in evidence path")
    path.mkdir(mode=0o700, parents=True, exist_ok=True)
    return path


def _write_json(path, data):
    tmp = path.with_suffix(path.suffix + ".new")
    if tmp.is_symlink() or path.is_symlink():
        raise ValueError("symlink in metadata path")
    with tmp.open("w", encoding="utf-8") as output:
        json.dump(data, output, ensure_ascii=True, separators=(",", ":"))
        output.write("\n")
    os.replace(str(tmp), str(path))


def _regular(path):
    return stat.S_ISREG(path.lstat().st_mode)


def _capture_plans(config):
    # EN10MB Ethernet + minimal IPv4/IPv6 + minimal TCP headers.
    # The explicit DLT and EtherType exclude cooked and VLAN-displaced layouts.
    plans = [("client4", config.get("client_interface", "eth0"), 54,
              "ether proto 0x0800 and ip and tcp port 52997")]
    addresses = [ipaddress.ip_address(addr) for addr in config.get("upstream_local_addresses", [])]
    for version, snaplen in ((4, 54), (6, 74)):
        hosts = ["host " + str(addr) for addr in addresses if addr.version == version]
        if hosts:
            family = "ether proto 0x0800 and ip" if version == 4 else "ether proto 0x86dd and ip6 and ip6[6] = 6"
            plans.append(("upstream" + str(version), config.get("tunnel_interface", "looped-network"),
                          snaplen, family + " and tcp port 443 and (" + " or ".join(hosts) + ")"))
    return plans


class EvidenceManager:
    def __init__(self, data_dir, config):
        self.cfg = config.get("evidence", {})
        self.mode = self.cfg.get("capture_mode", "ring")
        if self.mode not in {"ring", "trigger", "off"}:
            raise ValueError("invalid capture_mode")
        root = Path(data_dir).absolute()
        if (root != root.resolve() or root == Path(root.anchor)
                or any(p.startswith("xyai-netdiag-") for p in root.parts)):
            raise ValueError("unsafe evidence data directory")
        self.root = _private_dir(root)
        self.ring = _private_dir(root / "ring")
        self.archive = _private_dir(root / "evidence")
        self.retention = float(self.cfg.get("retention_days", 3)) * 86400
        self.quota = int(float(self.cfg.get("max_evidence_gib", 20)) * GIB)
        self.floor = int(float(self.cfg.get("min_free_gib", 10)) * GIB)
        if self.retention <= 0 or self.quota <= 0 or self.floor < 0:
            raise ValueError("invalid evidence retention limit")
        self.plans = _capture_plans(self.cfg)
        self.allowed = {str(ipaddress.ip_address(s)) for s in self.cfg.get("mtr_allowlist", [])}
        self.jobs = {}
        self.running_traces = []
        self.last_trace = {}
        self.pending = {}
        self.last_start_slot = None
        self.slot_starts = (None, {})
        self.refill = set()
        self.last_cleanup = None
        self.now = None
        self.last_cpu = None
        self.total_drops = 0
        self.unknown_drops = 0
        self.completed_segments = 0
        self.packet_cap_segments = 0
        self.errors = []
        self.low_disk = False
        self.evidence_bytes = 0
        self._recover()

    def _error(self, message):
        if not self.errors or self.errors[-1] != message:
            self.errors = (self.errors + [str(message)[:280]])[-10:]

    def _archives(self):
        return sorted(d for d in self.archive.iterdir()
                      if EVENT.fullmatch(d.name) and not d.is_symlink() and d.is_dir())

    @staticmethod
    def _files(directory):
        for path in directory.iterdir():
            if ((SEGMENT.fullmatch(path.name) or TRACE.fullmatch(path.name)
                 or path.name in {"manifest.json", "manifest.json.new"})
                    and _regular(path)):
                yield path

    def _recover(self):
        # A killed process can leave a partial last pcap without kernel statistics.
        # Keep it visible as incomplete rather than pinning it as a valid segment.
        for p in self.ring.iterdir():
            m = SEGMENT.fullmatch(p.name)
            if m and m[3] == "pcap" and _regular(p) and not p.with_suffix(".stats.json").exists():
                _write_json(p.with_suffix(".stats.json"),
                            {"start": int(m[1]), "end": p.stat().st_mtime,
                             "kernel_drops": None, "complete": False, "reason": "unclean_stop"})
        for d in self._archives():
            try:
                p = d / "manifest.json"
                if _regular(p):
                    record = json.loads(p.read_text(encoding="utf-8"))
                    if record.get("state") == "collecting":
                        self.pending[d] = record
            except (ValueError, OSError) as exc:
                self._error("incident manifest: " + str(exc))
        self._recount()

    def _recount(self):
        # Conservative logical size (each reference counts), including overlapping events.
        self.evidence_bytes = sum(p.stat().st_size for d in self._archives() for p in self._files(d))

    def _remove_archive(self, directory):
        for p in self._files(directory):
            self.evidence_bytes -= p.stat().st_size
            p.unlink()
        try:
            directory.rmdir()
        except OSError:
            self._error("unrecognized file retained in " + directory.name)

    def _space(self, size):
        if self.evidence_bytes + size <= self.quota:
            return True
        for directory in self._archives():
            if directory in self.pending:
                continue
            self._remove_archive(directory)
            if self.evidence_bytes + size <= self.quota:
                return True
        return False

    def _cleanup(self, now):
        for path in self.ring.iterdir():
            match = SEGMENT.fullmatch(path.name)
            if match and int(match[1]) + SEGMENT_SECONDS < now - RING_SECONDS and _regular(path):
                if path not in self.jobs:
                    path.unlink()
        for path in self.root.iterdir():
            if METRIC.fullmatch(path.name) and _regular(path) and path.stat().st_mtime < now - self.retention:
                path.unlink()
        self._recount()
        for directory in self._archives():
            match = EVENT.fullmatch(directory.name)
            if int(match[1]) < now - self.retention and directory not in self.pending:
                self._remove_archive(directory)
        self._space(0)

    def _pin(self, d, record):
        for stats in sorted(self.ring.glob("*.stats.json")):
            match = SEGMENT.fullmatch(stats.name)
            if not match or not _regular(stats):
                continue
            start = int(match[1])
            if start > record["until"] or start + SEGMENT_SECONDS + 30 < record["since"]:
                continue
            path = self.ring / stats.name.replace(".stats.json", ".pcap")
            if not path.exists() or not _regular(path) or (d / stats.name).exists():
                continue
            info = json.loads(stats.read_text(encoding="utf-8"))
            if info["end"] <= record["since"] or start >= record["until"]:
                continue
            needed = stats.stat().st_size + path.stat().st_size
            if not self._space(needed + 8192):
                record["quota_limited"] = True
                continue
            for src in (path, stats):
                dest = d / src.name
                if not dest.exists():
                    os.link(str(src), str(dest))
                    self.evidence_bytes += src.stat().st_size

    def trigger(self, event_id, now_epoch, targets=None):
        now = float(now_epoch)
        if self.low_disk or shutil.disk_usage(self.root).free < self.floor:
            return None
        key = hashlib.sha256(str(event_id).encode("utf-8")).hexdigest()[:16]
        d = self.archive / ("event-%d-%s" % (now, key))
        if d.exists():
            return str(d.relative_to(self.root))
        if not self._space(8192):
            self._error("evidence quota reached")
            return None
        _private_dir(d)
        record = {"event_id": str(event_id)[:160], "since": now - BEFORE, "until": now + AFTER,
                  "trigger": now, "state": "collecting", "capture_mode": self.mode, "quota_limited": False}
        _write_json(d / "manifest.json", record)
        self.evidence_bytes += (d / "manifest.json").stat().st_size
        self.pending[d] = record
        self._pin(d, record)
        self._traces(d, targets or {}, now)
        return str(d.relative_to(self.root))

    def extend(self, relative, now_epoch):
        """Extend an open incident so repeated minute windows share evidence."""
        candidate = (self.root / str(relative)).resolve()
        if self.root not in candidate.parents or not EVENT.fullmatch(candidate.name):
            return None
        record = self.pending.get(candidate)
        if record is None:
            return None
        record["until"] = max(float(record["until"]), float(now_epoch) + AFTER)
        _write_json(candidate / "manifest.json", record)
        self._pin(candidate, record)
        return str(candidate.relative_to(self.root))

    def _traces(self, directory, targets, now):
        for role in ("upstream", "tunnel", "client"):
            if role not in targets or len(self.running_traces) >= 3 or now - self.last_trace.get(role, -1e15) < 600:
                continue
            try:
                address = str(ipaddress.ip_address(targets[role]))
            except ValueError:
                continue
            if address not in self.allowed or not self._space(64 * 1024):
                continue
            command = ["mtr", "-n", "-r", "-c", "5", "-m", "16", "-i", "1"]
            if role == "upstream":
                command.extend(["-T", "-P", "443"])
            command.append(address)
            try:
                with (directory / ("mtr-%s.txt" % role)).open("xb") as output:
                    proc = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=output,
                                            stderr=subprocess.STDOUT)
                self.running_traces.append((proc, time.monotonic() + 40))
                self.last_trace[role] = now
            except OSError as exc:
                self._error("mtr: " + str(exc))

    def _start(self, now, only=None):
        slot = int(now // SEGMENT_SECONDS)
        if only is None:
            self.last_start_slot = slot
        if self.slot_starts[0] != slot:
            self.slot_starts = (slot, {})
        starts = self.slot_starts[1]
        for name, dev, snaplen, expression in self.plans:
            if only is not None and name not in only:
                continue
            if starts.get(name, 0) >= SEGMENTS_PER_SLOT:
                self._error("%s filled %d segments in one minute; capture resumes next minute"
                            % (name, SEGMENTS_PER_SLOT))
                continue
            starts[name] = starts.get(name, 0) + 1
            path = self.ring / ("%d-%s.pcap" % (now, name))
            # Also bounded if the controlling tick is delayed or a busy hour exceeds estimates.
            count = (SEGMENT_LIMIT - 24) // (snaplen + 16)
            command = ["tcpdump", "-nn", "-p", "-i", dev, "-y", "EN10MB", "-U",
                       "-s", str(snaplen), "-c", str(count), "-w", "-", expression]
            try:
                with path.open("xb") as output:
                    proc = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=output,
                                            stderr=subprocess.PIPE, env=dict(os.environ, LC_ALL="C"))
                self.jobs[path] = (proc, int(now), count)
            except OSError as exc:
                self._error("tcpdump: " + str(exc))

    def _finish(self, path, now):
        proc, start, count = self.jobs.pop(path)
        if proc.poll() is None:
            proc.send_signal(signal.SIGINT)
        try:
            _, stderr = proc.communicate(timeout=3)
        except subprocess.TimeoutExpired:
            proc.kill()
            _, stderr = proc.communicate()
        message = stderr.decode("utf-8", "replace")
        drops = re.search(r"(\d+) packets? dropped by kernel", message)
        captured = re.search(r"(\d+) packets? captured", message)
        dropped = int(drops[1]) if drops else None
        at_packet_cap = bool(captured and int(captured[1]) >= count)
        self.total_drops += dropped or 0
        self.unknown_drops += int(dropped is None)
        self.completed_segments += 1
        if proc.returncode or dropped is None:
            self._error(path.name + ": " + message.strip()[-190:])
        if at_packet_cap:
            self.packet_cap_segments += 1
            # tick() resumes only this capture; the others are still running.
            if start // SEGMENT_SECONDS == now // SEGMENT_SECONDS:
                self.refill.add(SEGMENT.fullmatch(path.name)[2])
        _write_json(path.with_suffix(".stats.json"), {
            "start": start, "end": now, "kernel_drops": dropped,
            "captured": int(captured[1]) if captured else None, "returncode": proc.returncode,
            "complete": proc.returncode == 0 and dropped is not None,
            "at_packet_cap": at_packet_cap, "packet_cap": count,
        })

    def _cpu_guard(self):
        # CPU seconds per real second across active capture workers (one core = 1.0).
        mono = time.monotonic()
        current = {}
        try:
            hz = os.sysconf("SC_CLK_TCK")
            for proc, _, _ in self.jobs.values():
                p = Path("/proc/%d/stat" % proc.pid)
                if p.exists():
                    values = p.read_text().rsplit(")", 1)[1].split()
                    current[proc.pid] = (int(values[11]) + int(values[12])) / hz
        except (OSError, ValueError, AttributeError):
            current.clear()
        if self.last_cpu:
            prior, previous = self.last_cpu
            elapsed = mono - prior
            usage = sum(max(0, val - previous[pid]) for pid, val in current.items() if pid in previous)
            if elapsed >= 1 and usage / elapsed > 0.30 and self.mode == "ring":
                self.mode = "trigger"
                self._error("tcpdump CPU exceeded 30% of one core; switched to trigger mode")
        self.last_cpu = (mono, current)

    def tick(self, now_epoch, work_hours):
        now = float(now_epoch)
        self.now = now
        self.low_disk = shutil.disk_usage(self.root).free < self.floor
        self._cpu_guard()
        should_capture = (not self.low_disk and work_hours and
                          (self.mode == "ring" or (self.mode == "trigger" and
                           any(r["until"] > now for r in self.pending.values()))))
        for path, (proc, start, _) in list(self.jobs.items()):
            if proc.poll() is not None or not should_capture or start // SEGMENT_SECONDS != now // SEGMENT_SECONDS:
                self._finish(path, now)
        if should_capture and not self.jobs and self.last_start_slot != int(now // SEGMENT_SECONDS):
            self._start(now)
        elif should_capture and self.refill:
            self._start(now, self.refill)
        self.refill = set()
        for proc, deadline in list(self.running_traces):
            if proc.poll() is None and (time.monotonic() >= deadline or self.low_disk):
                proc.kill()
                proc.wait()
            if proc.poll() is not None:
                self.running_traces.remove((proc, deadline))
        if not self.low_disk:
            for d, record in list(self.pending.items()):
                self._pin(d, record)
                if now >= record["until"] and not any(start < record["until"] for _, start, _ in self.jobs.values()):
                    record["state"] = "closed"
                    _write_json(d / "manifest.json", record)
                    del self.pending[d]
            if self.last_cleanup is None or now - self.last_cleanup >= 60:
                self._cleanup(now)
                self.last_cleanup = now
        return {"low_disk": self.low_disk, "capture_mode": self.mode,
                "capture_active": len(self.jobs), "completed_segments": self.completed_segments,
                "packet_cap_segments": self.packet_cap_segments,
                "kernel_drops": self.total_drops if self.completed_segments > self.unknown_drops else None,
                "segments_without_drop_count": self.unknown_drops, "errors": list(self.errors)}

    def close(self):
        now = time.time()
        for path in list(self.jobs):
            self._finish(path, now)
        for proc, _ in self.running_traces:
            if proc.poll() is None:
                proc.kill()
            proc.wait()
        self.running_traces.clear()
        for d, record in self.pending.items():
            self._pin(d, record)
