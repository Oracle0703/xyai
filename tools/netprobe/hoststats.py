"""Host counters with periodic snapshots. Counters are deltas only when comparable."""
import re
import shutil
import subprocess
from pathlib import Path


def command(argv, errors, timeout=3):
    try:
        cp = subprocess.run(argv, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                            timeout=timeout, encoding="utf-8", errors="replace")
        if cp.returncode == 0:
            return cp.stdout
        errors[" ".join(argv)] = cp.stderr.strip()[:256] or "exit %d" % cp.returncode
    except (OSError, subprocess.TimeoutExpired) as exc:
        errors[" ".join(argv)] = str(exc)[:256]
    return ""


def read(path, errors):
    try:
        return Path(path).read_text().strip()
    except OSError as exc:
        errors[str(path)] = str(exc)
        return ""


def net_counters(raw):
    rows = raw.splitlines()
    out = {}
    for h, v in zip(rows[::2], rows[1::2]):
        names, vals = h.split(), v.split()
        if names and vals and names[0] == vals[0] and len(names) == len(vals):
            out.update({names[0].rstrip(":") + "." + k: int(n) for k, n in zip(names[1:], vals[1:])})
    return out


def qdisc(raw):
    # mq root already contains the child counters; count the root once.
    root = re.search(r"^qdisc [^\n]* root[^\n]*\n\s*Sent [^\n]*\(dropped (\d+), overlimits (\d+)[^\n]*\n\s*backlog (\d+)b (\d+)p", raw, re.M)
    return dict(zip(("drops", "overlimits", "backlog_bytes", "backlog_packets"), map(int, root.groups()))) if root else {}


def deltas(now, prev):
    return {key: val - prev[key] if key in prev and val >= prev[key] else None for key, val in now.items()}


class HostStats:
    def __init__(self, config):
        self.ifaces = config.get("interfaces", ["eth0", "eth1", "looped-network"])
        self.last, self.previous, self.previous_qdisc = {}, {}, {}

    def due(self, name, mono, interval):
        if name not in self.last or mono - self.last[name] >= interval:
            self.last[name] = mono
            return True
        return False

    def sample(self, mono, interval):
        errors, counts, interfaces = {}, {}, {}
        for path in ("/proc/net/snmp", "/proc/net/netstat"):
            counts.update(net_counters(read(path, errors)))
        raw_dev = read("/proc/net/dev", errors)
        for line in raw_dev.splitlines():
            dev, sep, values = line.partition(":")
            dev = dev.strip()
            if not sep or dev not in self.ifaces:
                continue
            items = list(map(int, values.split()))
            for name, i in (("rx_bytes", 0), ("rx_errors", 2), ("rx_drops", 3),
                            ("tx_bytes", 8), ("tx_errors", 10), ("tx_drops", 11)):
                counts[dev + "." + name] = items[i]
        softnet = read("/proc/net/softnet_stat", errors)
        if softnet:
            counts["softnet.dropped"] = sum(int(x.split()[1], 16) for x in softnet.splitlines())
        diff = deltas(counts, self.previous)
        self.previous = counts
        for dev in self.ifaces:
            def mbps(direction):
                amount = diff.get(dev + "." + direction + "_bytes")
                return amount * 8 / interval / 1e6 if interval and amount is not None else None
            interfaces[dev] = dict(rx_mbps=mbps("rx"), tx_mbps=mbps("tx"))
        out = {"counters": counts, "delta": diff, "ifaces": interfaces, "errors": errors,
               "softnet_stat": softnet, "proc_stat": read("/proc/stat", errors),
               "loadavg": read("/proc/loadavg", errors), "proc_net_dev": raw_dev}
        if self.due("qdisc", mono, 30):
            out["qdisc"] = {}
            for dev in self.ifaces:
                raw = command(["tc", "-s", "qdisc", "show", "dev", dev], errors)
                vals = qdisc(raw)
                out["qdisc"][dev] = {"raw": raw, "values": vals, "delta": deltas(
                    {k: v for k, v in vals.items() if k in ("drops", "overlimits")}, self.previous_qdisc.get(dev, {}))}
                self.previous_qdisc[dev] = vals
            out["conntrack"] = {k: read("/proc/sys/net/netfilter/nf_conntrack_" + k, errors)
                                for k in ("count", "max")}
        if self.due("clock", mono, 300):
            out["clock"] = command(["chronyc", "tracking"] if shutil.which("chronyc") else
                                   ["timedatectl", "show", "-p", "NTPSynchronized", "-p", "NTP"], errors).strip()
        if self.due("snapshot", mono, 3600):
            cmds = [["ip", "-d", "link"], ["ip", "-br", "addr"], ["ip", "rule"], ["ip", "-6", "rule"],
                    ["ip", "route", "show", "table", "all"], ["ip", "-6", "route", "show", "table", "all"]]
            cmds += [["ethtool", "-S", dev] for dev in self.ifaces]
            out["snapshot"] = {" ".join(cmd): command(cmd, errors) for cmd in cmds}
            keys = ["ipv4/tcp_" + k for k in ("congestion_control", "slow_start_after_idle", "rmem", "wmem",
                                               "mtu_probing", "notsent_lowat")] + ["core/default_qdisc", "core/somaxconn"]
            out["snapshot"]["sysctl"] = {k: read("/proc/sys/net/" + k, errors) for k in keys}
        return out
