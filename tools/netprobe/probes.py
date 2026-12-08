"""Low-volume stage-one probes. All latency measurements use a monotonic clock."""
import argparse
import datetime as dt
import ipaddress
import json
import math
import os
from pathlib import Path
import queue
import re
import signal
import socket
import ssl
import stat
import statistics
import subprocess
import threading
import time


HOSTS = ("chatgpt.com", "api.openai.com")


def timestamp():
    return dt.datetime.now(dt.timezone.utc).isoformat(timespec="milliseconds")


def ms(start):
    return round(1000 * (time.monotonic() - start), 3)


def row(kind, **fields):
    return dict(ts=timestamp(), kind=kind, **fields)


def resolve(host):
    if host not in HOSTS:
        raise ValueError("unapproved upstream domain")
    addresses = {str(ipaddress.ip_address(sockaddr[0])) for _, _, _, _, sockaddr in
                 socket.getaddrinfo(host, 443, socket.AF_UNSPEC, socket.SOCK_STREAM)}
    return sorted(addr for addr in addresses if ipaddress.ip_address(addr).is_global)


def tls_probe(host, address, sources, ctx):
    ip = ipaddress.ip_address(address)
    result = row("tls", host=host, target=address, family=ip.version,
                 connect_ms=None, tls_ms=None, local_ip=None, route_valid=None, ok=False)
    started = time.monotonic()
    stage = "connect"
    try:
        with socket.socket(socket.AF_INET6 if ip.version == 6 else socket.AF_INET) as sock:
            sock.settimeout(2)
            try:
                sock.connect((address, 443))
            finally:
                result["connect_ms"] = ms(started)
                local = sock.getsockname()[0]
                if not ipaddress.ip_address(local).is_unspecified:
                    result["local_ip"] = local
                    candidates = sources.get(address, ())
                    result["route_valid"] = local in candidates if candidates else None
            stage = "tls"
            started = time.monotonic()
            try:
                with ctx.wrap_socket(sock, server_hostname=host):
                    result["ok"] = True
            finally:
                result["tls_ms"] = ms(started)
    except OSError as exc:
        result.update(error_stage=stage, error=type(exc).__name__, errno=exc.errno)
    return result


def health_probe(address):
    ip = ipaddress.ip_address(address)
    result = row("health", target=address, connect_ms=None, ttfb_ms=None, total_ms=None, ok=False)
    started = time.monotonic()
    try:
        with socket.create_connection((address, 52997), timeout=3) as sock:
            result["connect_ms"] = ms(started)
            host_header = "[%s]" % ip if ip.version == 6 else str(ip)
            req = "GET /health HTTP/1.1\r\nHost: %s:52997\r\nConnection: close\r\n\r\n" % host_header
            sock.sendall(req.encode("ascii"))
            first = sock.recv(1)
            if not first:
                raise ValueError("empty response")
            result["ttfb_ms"] = ms(started)
            header = bytearray(first)
            seen = 1
            while seen <= 65536:
                sock.settimeout(max(0.01, 5 - (time.monotonic() - started)))
                if time.monotonic() - started >= 5:
                    raise TimeoutError()
                part = sock.recv(8192)
                if not part:
                    break
                seen += len(part)
                if b"\r\n" not in header:
                    header.extend(part[:512])
            if seen > 65536:
                raise ValueError("oversized response")
            code = int(header.split(b"\r\n", 1)[0].split()[1])
            result.update(status=code, ok=200 <= code < 300)
    except (OSError, ValueError, IndexError) as exc:
        result["error"] = type(exc).__name__
    result["total_ms"] = ms(started)
    return result


def decoded_irtt(document, mode):
    """irtt loss windows distinguish true_up/down; trailing losses can stay unknown."""
    if mode not in ("A", "B"):
        raise ValueError("invalid irtt mode")
    trips = document["round_trips"]
    if not trips or len(trips) != document["stats"]["packets_sent"]:
        raise ValueError("incomplete irtt session")
    statuses, rtts = [], []
    for seq, trip in enumerate(trips):
        status = str(trip["lost"]).lower()
        if trip["seqno"] != seq or status not in ("false", "true", "true_up", "true_down"):
            raise ValueError("unrecognized irtt packet sequence or loss field")
        statuses.append(status)
        rtt = trip.get("delay", {}).get("rtt")
        if rtt is not None:
            rtts.append(rtt / 1e6)
    rtts.sort()
    unknown = statuses.count("true")
    rows = []
    for lost, direction, jitterkey in (("true_up", "s2c" if mode == "A" else "c2s", "send"),
                                       ("true_down", "c2s" if mode == "A" else "s2c", "receive")):
        # Consecutive replies on the return path count only requests that reached the responder.
        streak = longest = 0
        for status in statuses:
            if lost == "true_down" and status == "true_up":
                continue
            streak = streak + 1 if status == lost else 0
            longest = max(longest, streak)
        observed_sent = len(trips) if lost == "true_up" else len(trips) - statuses.count("true_up") - unknown
        count = statuses.count(lost)
        jitter = sorted(abs(t["ipdv"][jitterkey]) / 1e6 for t in trips if jitterkey in t.get("ipdv", {}))
        rows.append(row("irtt", mode=mode, direction=direction, ok=True,
                        sent=observed_sent if not unknown or lost == "true_up" else None,
                        lost_packets=count, unknown_loss=unknown,
                        loss_pct=100*count/observed_sent if observed_sent and not unknown else None,
                        max_loss_run=longest, jitter_p95_ms=percentile95(jitter),
                        rtt_min_ms=rtts[0] if rtts else None,
                        rtt_p50_ms=statistics.median(rtts) if rtts else None,
                        rtt_p95_ms=percentile95(rtts), late_round_trips=document["stats"].get("late_packets")))
    return rows


def percentile95(values):
    return values[math.ceil(len(values)*0.95)-1] if values else None


def udp_args(config, side, server):
    mode = config["mode"]
    if mode not in ("A", "B") or (side == "118") != ((mode == "B") == server):
        raise ValueError("irtt role conflicts with deployment mode")
    addr = ipaddress.ip_address(config["bind" if server else "peer"])
    port = int(config.get("port", 2112))
    if addr.is_unspecified or addr.is_multicast or not 1024 <= port <= 65535:
        raise ValueError("irtt requires a specific unicast address and unprivileged port")
    endpoint = ("[%s]:%d" if addr.version == 6 else "%s:%d") % (addr, port)
    keyfile = Path(config["key_file"])
    # The client runs under the dedicated group and uses a root-owned 0440 key.
    # Other users must have no permissions.
    if not keyfile.is_file() or keyfile.stat().st_mode & stat.S_IRWXO:
        raise ValueError("irtt key file must have private permissions")
    # The private wrapper reads the HMAC itself. The host process list contains
    # only its file name, even on Ubuntu with procfs hidepid=0.
    private_binary = config.get("private_binary", "/opt/xyai-netprobe/irtt-private")
    if not os.path.isabs(private_binary):
        raise ValueError("irtt private binary must be an absolute path")
    if server:
        if side == "118":
            raise ValueError("run the dedicated source-filtered responder on 118")
        return [private_binary, "server", str(keyfile), "-b", endpoint, "-d", "60s", "-i", "100ms", "-l", "96", "--no-dscp"]
    return [private_binary, "client", str(keyfile), "-Q", "-o", "-", "-i", "100ms", "-l", "96", "-d", "60s",
            "--wait=1s", "--timeouts=1s,2s", endpoint]


class ProbeRunner:
    """poll(snapshot) drains rows; independent workers maintain intervals between passive samples."""
    def __init__(self, config, side="118"):
        self.cfg = config.get("probes", {})
        self.side = side
        self.jobs = []
        self.children = set()
        self.lock = threading.Lock()
        self.outputs = queue.Queue(maxsize=4096)
        self.stop = threading.Event()
        self.started = False
        self.snapshot = ({}, 0)
        self.hosts = list(self.cfg.get("upstream_hosts", HOSTS))
        if not self.hosts or len(set(self.hosts)) != len(self.hosts) or any(h not in HOSTS for h in self.hosts):
            raise ValueError("invalid upstream_hosts")
        self.iface = self.cfg.get("tunnel_interface", "looped-network")
        self.hop = self.cfg.get("next_hop")
        if self.hop:
            self.hop = str(ipaddress.ip_address(self.hop))
        self.udp = self.cfg.get("irtt", {})
        self.ssl_context = ssl.create_default_context()

    def command(self, args, timeout, discard_output=False):
        # Pass a fixed locale so that iputils and iproute2 output is stable.
        with self.lock:
            if self.stop.is_set():
                raise InterruptedError()
            proc = subprocess.Popen(args, stdout=subprocess.DEVNULL if discard_output else subprocess.PIPE,
                                    stderr=subprocess.STDOUT,
                                    env=dict(os.environ, LC_ALL="C"))
            self.children.add(proc)
        try:
            try:
                buf, _ = proc.communicate(timeout=timeout)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.communicate()
                raise TimeoutError("probe timed out") from None
            return proc.returncode, (buf or b"").decode("utf-8", errors="replace")
        finally:
            with self.lock:
                self.children.discard(proc)

    def queue_rows(self, rows):
        for result in rows:
            while not self.stop.is_set():
                try:
                    self.outputs.put(result, timeout=0.25)
                    break
                except queue.Full:
                    pass

    def job(self, kind, interval, function):
        def worker():
            while not self.stop.is_set():
                began = time.monotonic()
                try:
                    self.queue_rows(function())
                except Exception as exc:
                    self.queue_rows([row(kind, ok=False, error=type(exc).__name__)])
                self.stop.wait(max(0.1, interval - (time.monotonic() - began)))
        thread = threading.Thread(target=worker, daemon=True, name="probe-" + kind)
        self.jobs.append(thread)
        thread.start()

    def poll(self, business_sources=None):
        if business_sources is not None:
            self.snapshot = ({k: frozenset(v) for k, v in business_sources.items()}, time.monotonic())
        if not self.started:
            self.started = True
            if self.side == "118":
                if self.cfg.get("tls", True):
                    self.job("tls", 30, self.upstream_tls)
                if self.hop and self.cfg.get("icmp", True):
                    self.job("icmp", 10, self.icmp)
                if self.cfg.get("pmtu", True):
                    self.job("pmtu", 3600, self.pmtu)
            elif self.cfg.get("health_address"):
                self.job("health", 10, lambda: [health_probe(self.cfg["health_address"])])
            if self.udp.get("enabled"):
                is_server = (self.udp["mode"] == "B") == (self.side == "118")
                if not (is_server and self.side == "118"):
                    self.job("irtt", 60 if not is_server else 10, lambda: self.irtt(is_server))
        rows = []
        while True:
            try:
                rows.append(self.outputs.get_nowait())
            except queue.Empty:
                return rows

    def close(self):
        self.stop.set()
        with self.lock:
            for proc in self.children:
                try:
                    proc.terminate()
                except ProcessLookupError:
                    pass
        for thread in self.jobs:
            thread.join(timeout=1)

    def upstream_tls(self):
        for host in self.hosts:
            try:
                addrs = resolve(host)
            except OSError:
                addrs = []
            if not addrs:
                yield row("tls", host=host, ok=False, error_stage="dns", error="no_public_address", route_valid=None)
            for addr in addrs:
                if self.stop.is_set():
                    return
                sources, taken = self.snapshot
                yield tls_probe(host, addr, sources if time.monotonic()-taken < 65 else {}, self.ssl_context)

    def icmp(self):
        _, out = self.command(["ping", "-n", "-I", self.iface, "-c", "10", "-i", "0.9", "-W", "1", "-w", "10", self.hop], 12)
        matches = re.search(r"(\d+) packets transmitted, (\d+) (?:packets )?received", out)
        if not matches:
            return [row("icmp", target=self.hop, ok=False, error="missing_ping_summary")]
        sent, received = map(int, matches.groups())
        latency = re.search(r"= [\d.]+/([\d.]+)/", out)
        return [row("icmp", target=self.hop, ok=bool(received), sent=sent, received=received,
                    loss_pct=100*(sent-received)/sent if sent else None,
                    rtt_avg_ms=float(latency[1]) if latency else None)]

    def pmtu(self):
        try:
            addrs = resolve(self.hosts[0])
        except OSError:
            addrs = []
        target = next((a for a in addrs if ":" not in a), next(iter(addrs), None))
        if not target:
            yield row("pmtu", ok=False, error="no_upstream_address")
        for address in filter(None, (self.hop, target)):
            if self.stop.is_set():
                return
            version = ipaddress.ip_address(address).version
            overhead = 48 if version == 6 else 28
            max_size = int((Path("/sys/class/net") / self.iface / "mtu").read_text())
            def ping(size):
                rc, out = self.command(["ping", "-%d" % version, "-n", "-c", "1", "-W", "1",
                                         "-M", "do", "-I", self.iface, "-s", str(size-overhead), address], 2)
                if rc == 0:
                    return "success"
                if re.search(r"message too long|frag needed|packet too big", out, re.I):
                    return "too_big"
                return "unknown"
            yield dict(row("pmtu", target=address, family=version, interface_mtu=max_size),
                       **search_pmtu(max_size, ping))

    def irtt(self, server=False):
        args = udp_args(self.udp, self.side, server)
        if server:
            # Keep the restricted responder running until service shutdown.
            rc, _ = self.command(args, None, discard_output=True)
            return [row("irtt", ok=False, role="responder", error="responder_exited", returncode=rc)]
        started = timestamp()
        rc, output = self.command(args, 75)
        if rc:
            return [row("irtt", ok=False, start=started, error="session_failed", returncode=rc)]
        data = json.loads(output)
        if data.get("send_err") or data.get("receive_err"):
            return [row("irtt", ok=False, start=started, error="session_incomplete")]
        return [dict(r, start=started) for r in decoded_irtt(data, self.udp["mode"])]


def search_pmtu(limit, probe):
    low, high = 84, limit
    if probe(low) != "success":
        return dict(ok=False, max_confirmed_ip_bytes=None, upper_bound_ip_bytes=limit, exact=False,
                    error="small_probe_unanswered")
    upper_result = probe(high)
    if upper_result == "success":
        return dict(ok=True, max_confirmed_ip_bytes=high, upper_bound_ip_bytes=high, exact=True)
    # Known interface MTU bounds the search even when the largest echo was filtered.
    high = high if upper_result == "too_big" else high + 1
    while high - low > 1:
        mid = (low+high)//2
        result = probe(mid)
        if result == "success":
            low = mid
        elif result == "too_big":
            high = mid
        else:
            return dict(ok=True, max_confirmed_ip_bytes=low, upper_bound_ip_bytes=high-1, exact=False,
                        reason="icmp_inconclusive")
    return dict(ok=True, max_confirmed_ip_bytes=low, upper_bound_ip_bytes=low,
                exact=True, reason="interface_or_explicit_ceiling")


def client_service():
    parser = argparse.ArgumentParser()
    parser.add_argument("--client-config", required=True)
    args = parser.parse_args()
    cfg = json.loads(Path(args.client_config).read_text())
    out = Path(cfg.get("data_dir", "/var/lib/xyai-netprobe-client"))
    out.mkdir(mode=0o700, parents=True, exist_ok=True)
    runner = ProbeRunner(cfg, side="client")
    done = threading.Event()
    for sig in (signal.SIGINT, signal.SIGTERM):
        signal.signal(sig, lambda *_: done.set())
    next_cleanup = 0.0
    try:
        while not done.is_set():
            if time.monotonic() >= next_cleanup:
                cutoff = time.time() - int(cfg.get("retention_days", 3))*86400
                for path in out.glob("probes-????????.jsonl"):
                    if path.stat().st_mtime < cutoff:
                        path.unlink()
                next_cleanup = time.monotonic()+3600
            for item in runner.poll():
                day = dt.datetime.now().strftime("%Y%m%d")
                with (out / ("probes-"+day+".jsonl")).open("a", encoding="utf8") as f:
                    f.write(json.dumps(item, separators=(",", ":"))+"\n")
            done.wait(1)
    finally:
        runner.close()


if __name__ == "__main__":
    client_service()
