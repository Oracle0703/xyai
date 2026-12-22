"""Passive socket sampler for the 118 Sub2API systemd service (Python 3.8+)."""
import concurrent.futures
import ipaddress
import math
import re
import socket
import time
from collections import defaultdict

from hoststats import HostStats, command


FIELDS = ("cwnd ssthresh minrtt mss pmtu lost sacked reord_seen dsack_dups "
          "busy rwnd_limited sndbuf_limited notsent backoff rcv_rtt rcv_space "
          "rcv_ooopack data_segs_in data_segs_out bytes_sent bytes_received "
          "bytes_retrans unacked rto").split()
COUNTERS = ("bytes_sent bytes_received bytes_retrans retrans_segs busy rwnd_limited "
            "sndbuf_limited rcv_ooopack data_segs_in data_segs_out reord_seen dsack_dups").split()
# iproute2 (misc/ss.c) prints these counters only while they are non-zero.
# "retrans" is the pair that carries retrans_segs.
ZERO_OMITTED = ("bytes_sent bytes_received bytes_retrans data_segs_in data_segs_out busy "
                "rwnd_limited sndbuf_limited reord_seen dsack_dups rcv_ooopack retrans").split()


def canonical(value):
    ip = ipaddress.ip_address(value.split("%", 1)[0])
    return str(getattr(ip, "ipv4_mapped", None) or ip)


def prefix(value):
    ip = ipaddress.ip_address(canonical(value))
    return str(ipaddress.ip_network((ip, 24 if ip.version == 4 else 48), strict=False))


def endpoint(value):
    addr, port = value.rsplit(":", 1)
    return canonical(addr.strip("[]")), int(port)


def number(text):
    match = re.match(r"^(\d+(?:\.\d+)?)", text or "")
    return float(match[1]) if match else None


def rate(text):
    match = re.fullmatch(r"(\d+(?:\.\d+)?)([KMGT]?)bps", text or "", re.I)
    return float(match[1]) * 1000 ** (" KMGT".index(match[2].upper() or " ")) if match else None


def service_pids(main, errors):
    """MainPID plus its same-program children.

    Since sub2api 0.2.31 the systemd MainPID is a supervisor that only holds the
    listener; workers, its direct children, own every connection, and two of them
    overlap during a hot reload.  Plugin processes run under another name and are
    left out.  MainPID always matches the query, so ps exits 0 without children.
    """
    if not main:
        return set()
    rows = [line.split(None, 1) for line in
            command(["ps", "-o", "pid=,comm=", "-p", str(main), "--ppid", str(main)], errors).splitlines()]
    names = {int(row[0]): row[1].strip() for row in rows if len(row) == 2 and row[0].isdigit()}
    return {main} | {pid for pid, name in names.items() if name == names.get(main)}


def parse_ss(line, pids, printed=()):
    if isinstance(pids, int):
        pids = {pids}
    if not pids or not any(int(pid) in pids for pid in re.findall(r"\bpid=(\d+),", line)):
        return None
    parts = line.split(None, 4)
    if len(parts) != 5:
        return None
    try:
        src, sport = endpoint(parts[2])
        dst, dport = endpoint(parts[3])
        recv_q, send_q = int(parts[0]), int(parts[1])
    except ValueError:
        return None
    info = dict(re.findall(r"(?:^|\s)([a-zA-Z0-9_]+):([^\s]+)", parts[4]))
    cookie = info.get("sk") or info.get("ino")
    if not cookie:  # Four-tuples alone are reused across connection lifetimes.
        return None
    data = {name: number(info.get(name)) for name in FIELDS}
    # iproute2 omits a counter while it is zero, so an omitted value is an
    # observed zero once the counter is known to be supported: bytes_retrans
    # is printed next to bytes_sent, the two limit timers are printed inside
    # the busy block, and ``printed`` names counters this host's ss has
    # already shown.  Zeros keep clean sockets in the ratio denominators and
    # let the first non-zero sample produce a delta.  A counter that was never
    # printed stays None (iproute2 5.x has no rcv_ooopack).
    known = set(printed)
    if data["bytes_sent"] is not None:
        known.add("bytes_retrans")
    if data["busy"] is not None:
        known.update(("rwnd_limited", "sndbuf_limited"))
    for name in known.intersection(FIELDS):
        if data[name] is None:
            data[name] = 0.0
    rtts = info.get("rtt", "").split("/")
    retrans = info.get("retrans", "").split("/")
    algo = re.search(r"\b(\w+) wscale:", line)
    data.update(src=src, sport=sport, dst=dst, dport=dport, cookie=cookie,
                send_q=send_q, recv_q=recv_q, rtt=number(rtts[0]),
                rttvar=number(rtts[1]) if len(rtts) == 2 else None,
                retrans_segs=number(retrans[1]) if len(retrans) == 2 else (0.0 if "retrans" in known else None),
                algo=algo[1] if algo else None, app_limited="app_limited" in line.split())
    for key in ["delivery_rate", "pacing_rate"]:
        match = re.search(r"\b" + key + r" (\S+)", line)
        data[key] = rate(match[1]) if match else None
    return data


def difference(current, previous):
    if current is None or previous is None or current < previous:
        return None
    return current - previous


def measured_sum(values):
    values = [x for x in values if x is not None]
    return sum(values) if values else None


def dist(values):
    ordered = sorted(x for x in values if x is not None)
    return {label: ordered[math.ceil(len(ordered) * q) - 1] if ordered else None
            for label, q in (("p50", .50), ("p90", .90), ("max", 1))}


def ratio(num, den):
    return num / den if num is not None and den else None


def aggregate(rows):
    result = {k: measured_sum(d[k] for _, d in rows) for k in COUNTERS}
    # Numerator and denominator must come from the same sockets.
    for label, a, b in (("retrans", "bytes_retrans", "bytes_sent"),
                        ("reorder", "rcv_ooopack", "data_segs_in"),
                        ("peer_limited", "rwnd_limited", "busy"),
                        ("buffer_limited", "sndbuf_limited", "busy")):
        pairs = [(d[a], d[b]) for _, d in rows if d[a] is not None and d[b] is not None]
        result[label + "_num"] = measured_sum(v for v, _ in pairs)
        result[label + "_den"] = measured_sum(v for _, v in pairs)
        result[label + "_ratio"] = ratio(result[label + "_num"], result[label + "_den"])
    active = [s for s, d in rows if (d["bytes_sent"] or 0) + (d["bytes_received"] or 0) > 0]
    result.update(connections=len(rows), active=len(active), rtt_ms=dist(s["rtt"] for s in active),
                  rtt_inflation=dist(ratio(s["rtt"], s["minrtt"]) for s in active),
                  delivery_bps=dist(s["delivery_rate"] for s, d in rows if (d["bytes_sent"] or 0) > 0),
                  backoff_connections=sum(1 for s, _ in rows if (s["unacked"] or 0) > 0 and (s["backoff"] or 0) > 0),
                  send_q_max=max((s["send_q"] for s, _ in rows), default=None))
    return result


def resolve(domains):
    names = defaultdict(list)
    failed = []
    for domain in domains:
        try:
            for ip in sorted({canonical(row[4][0]) for row in socket.getaddrinfo(domain, 443, type=socket.SOCK_STREAM)}):
                names[ip].append(domain)
        except OSError:
            failed.append(domain)
    return names, failed


class PassiveCollector:
    def __init__(self, config):
        self.config = config
        self.host = HostStats(config)
        self.previous = {}
        self.printed = set()
        self.last = None
        self.names = {}
        self.dns_failed = []
        self.dns = concurrent.futures.ThreadPoolExecutor(max_workers=1)
        self.refresh_at = 0
        self.pending = None

    def sample(self):
        ts, mono = time.time(), time.monotonic()
        domains = self.config.get("upstream_domains", ["chatgpt.com", "api.openai.com"])
        if self.pending and self.pending.done():
            self.names, self.dns_failed = self.pending.result()
            self.pending = None
        if mono >= self.refresh_at and not self.pending:
            self.pending = self.dns.submit(resolve, domains)
            self.refresh_at = mono + 900
        errors = {}
        pid = command(["systemctl", "show", "sub2api.service", "-p", "MainPID", "--value"], errors).strip()
        pids = service_pids(int(pid) if pid.isdigit() else None, errors)
        raw = command(["ss", "-HtinpeO", "state", "established", "( dport = :443 or sport = :52997 )"], errors)
        # Every socket shares one kernel and one ss, so a counter printed for
        # any of them is supported for all of them.
        self.printed.update(name for name in ZERO_OMITTED
                            if name not in self.printed and re.search(r"\s" + name + ":", raw))
        groups, prefixes, families = defaultdict(list), defaultdict(list), defaultdict(list)
        sources, targets, curr, kept = defaultdict(set), {}, {}, []
        for line in raw.splitlines():
            s = parse_ss(line, pids, self.printed)
            if not s:
                continue
            client = s["sport"] == 52997
            names = self.names.get(s["dst"], [])
            group = "client" if client else ("+".join(sorted(names)) if names else "other_upstream")
            key = (pid, s["cookie"], s["src"], s["sport"], s["dst"], s["dport"])
            old = self.previous.get(key, {})
            change = {k: difference(s[k], old.get(k)) for k in COUNTERS}
            curr[key] = s
            row = (s, change)
            groups[group].append(row)
            family = "v4" if ":" not in s["dst"] else "v6"
            families[group + "/" + family].append(row)
            if client:
                net = prefix(s["dst"])
                prefixes[net].append(row)
                targets.setdefault(net, s["dst"])
            else:
                sources[s["dst"]].add(s["src"])
                targets.setdefault(group, s["dst"])
            kept.append(line)
        self.previous = curr
        interval = None if self.last is None else mono - self.last
        self.last = mono
        return {"ts": ts, "interval": interval, "pid": int(pid) if pid.isdigit() else None,
                "groups": {k: aggregate(v) for k, v in groups.items()},
                "prefixes": {k: aggregate(v) for k, v in prefixes.items()},
                "families": {k: aggregate(v) for k, v in families.items()},
                "business_sources": {k: sorted(v) for k, v in sources.items()},
                "target_peers": targets, "raw_ss": kept, "errors": errors,
                "dns_pending": self.pending is not None, "dns_failed": self.dns_failed,
                "host": self.host.sample(mono, interval)}

    def close(self):
        self.dns.shutdown(wait=False)
