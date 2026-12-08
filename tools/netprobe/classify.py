"""Candidate mechanisms in short windows. Keep observations and attribution distinct."""
from datetime import datetime

from collector import measured_sum, ratio


DEFAULTS = {"retrans_warn": .005, "retrans_severe": .02, "min_retrans_bytes": 32768,
            "min_sent_bytes": 65536, "udp_loss_warn": .005, "udp_loss_severe": .02,
            "burst_packets": 3, "rtt_inflation": 1.5, "backoff_connections": 3,
            "reorder_ratio": .005, "connect_ms": 1000, "peer_limited": .30,
            "util_warn": .80, "util_severe": .90}


def epoch(ts):
    if isinstance(ts, (int, float)):
        return ts
    return datetime.fromisoformat(ts.replace("Z", "+00:00")).timestamp()


def total(rows, key):
    return measured_sum(row.get(key) for row in rows)


def mechanisms(f, limits=None):
    t = dict(DEFAULTS, **(limits or {}))
    tags = []
    ret = ratio(f.get("retrans_num"), f.get("retrans_den"))
    has_ret = ret is not None and ret >= t["retrans_warn"] and (f.get("retrans_num") or 0) >= t["min_retrans_bytes"] and (f.get("retrans_den") or 0) >= t["min_sent_bytes"]
    if has_ret:
        tags.append("retransmission")
    udp = f.get("udp_loss_ratio")
    has_loss = has_ret or (udp is not None and udp >= t["udp_loss_warn"])
    if udp is not None and udp >= t["udp_loss_warn"]:
        tags.append("udp_loss")
    if has_loss and f.get("rtt_sustained") and (f.get("min_active") or 0) >= 2:
        tags.append("possible_path_congestion")
    if has_loss and f.get("rtt_stable") and f.get("burst_measured") and (f.get("max_loss_run") or 0) < t["burst_packets"]:
        tags.append("possible_random_loss")
    if (f.get("max_loss_run") or 0) >= t["burst_packets"] or (f.get("backoff") or 0) >= t["backoff_connections"]:
        tags.append("possible_burst_loss")
    if ((f.get("reorder_ratio") or 0) >= t["reorder_ratio"] or
            (f.get("reord_seen_ratio") or 0) >= t["reorder_ratio"] and (f.get("dsack_dups") or 0) > 0):
        tags.append("reordering_observed")
    if (f.get("peer_limited_ratio") or 0) >= t["peer_limited"]:
        tags.append("peer_window_limited")
    if (f.get("local_drops") or 0) > 0:
        tags.append("local_discard")
    if f.get("pmtu_below_reference"):
        tags.append("possible_mtu_below_reference")
    if f.get("connect_slow"):
        tags.append("connect_delay")
        if (f.get("syn_retrans_host") or 0) > 0:
            tags.append("possible_setup_loss")
    if f.get("util_sustained"):
        tags.append("high_shared_utilization")
        if has_loss and f.get("rtt_sustained"):
            tags.append("possible_bandwidth_saturation")
    # Stage 1 has no per-request upstream wait timing. Only report a lead for an
    # externally matched slow request with valid probe and socket coverage.
    if f.get("slow_request") and f.get("healthy_network_coverage") and not tags:
        tags.append("inspect_upstream_service")
    severe = (has_ret and ret >= t["retrans_severe"] or udp is not None and udp >= t["udp_loss_severe"]
              or f.get("util_severe") or False)
    return tags, ("severe" if severe else "warning")


def scope(affected, active):
    if len(affected) == 1 and len(active) >= 5:
        return "single_prefix"
    if len(affected) >= 3 and len(affected) >= .30 * len(active):
        return "multiple_prefixes"
    return "undetermined"


def sustained(series, predicate):
    # Only contiguous observed intervals count. A missed interval cannot
    # stand in for a whole minute of measurements. The collector normally
    # samples every five seconds, so eleven good intervals cover the useful
    # 55-second portion of a minute. Requiring 59 seconds made ordinary
    # 11-sample minutes impossible to classify.
    minimum_span = 55.0
    covered = 0.
    for interval, val in series:
        if interval is None or not 0 < interval <= 40 or val is None or not predicate(val):
            covered = 0.
        else:
            covered += interval
    return covered >= minimum_span


def group_features(window, section, key, sender, threshold):
    records = [s.get(section, {}).get(key, {}) for s in window]
    series = [(s.get("interval"), g.get("rtt_inflation", {}).get("p50")) for s, g in zip(window, records)]
    f = dict(rtt_sustained=sustained(series, lambda x: x >= threshold["rtt_inflation"]),
             rtt_stable=sustained(series, lambda x: .95 <= x <= 1.15),
             min_active=min((g.get("active", 0) for g in records), default=0),
             rtt_ratio_last=series[-1][1] if series else None)
    if sender:
        for k in ("retrans_num", "retrans_den", "reord_seen", "dsack_dups", "data_segs_out"):
            f[k] = total(records, k)
        f["reord_seen_ratio"] = ratio(f["reord_seen"], f["data_segs_out"])
        f.update(backoff=max((g.get("backoff_connections", 0) for g in records), default=0),
                 peer_limited_ratio=ratio(total(records, "peer_limited_num"), total(records, "peer_limited_den")))
    else:
        f["reorder_ratio"] = ratio(total(records, "reorder_num"), total(records, "reorder_den"))
        f["receiver_evidence"] = f["reorder_ratio"] is not None
    return f


def classify_window(samples, probes, config):
    if not samples:
        return []
    window = sorted(samples, key=lambda s: s["ts"])
    start, end = window[0]["ts"] - min(40, window[0].get("interval") or 0), window[-1]["ts"]
    thresholds = dict(DEFAULTS, **config.get("thresholds", {}))
    recent = [(epoch(p["ts"]), p) for p in probes if p.get("ts")]
    active = {net for s in window for net, values in s.get("prefixes", {}).items() if values.get("active")}
    affected = {"c2s": set(), "s2c": set()}
    for net in active:
        for direction in affected:
            f = group_features(window, "prefixes", net, direction == "s2c", thresholds)
            if mechanisms(f, thresholds)[0] or (direction == "s2c" and f["rtt_sustained"]):
                affected[direction].add(net)
    events = []

    def add(direction, key, features, target=None, related=None):
        tags, severity = mechanisms(features, thresholds)
        if not tags:
            return
        nets = sorted(related or [])
        event = dict(start=start, end=end, direction=direction, group=key, tags=tags,
                     severity=severity, features=features, prefixes=nets, target=target)
        if direction in affected:
            event["scope"] = scope(nets, active)
        events.append(event)

    groups = {g for s in window for g in s.get("groups", {})} | {"client"}
    shared_features = None
    for group in sorted(groups):
        client = group == "client"
        for sender, direction in ((True, "s2c" if client else "s2u"), (False, "c2s" if client else "u2s")):
            f = group_features(window, "groups", group, sender, thresholds)
            if client:
                udp = [(ts, p) for ts, p in recent if end - 300 < ts <= end and p.get("kind") == "irtt"
                       and p.get("direction") == direction and p.get("ok") and p.get("lost_packets") is not None
                       and p.get("loss_pct") is not None]
                latest = [p for ts, p in udp if ts >= start]
                if latest:
                    # Five one-minute sessions constitute the design's five-minute window.
                    denom = total([p for _, p in udp], "sent")
                    if len(udp) >= 5 and max(t for t, _ in udp) - min(t for t, _ in udp) >= 230:
                        f["udp_loss_ratio"] = ratio(total([p for _, p in udp], "lost_packets"), denom)
                        f["receiver_evidence"] = f["udp_loss_ratio"] is not None
                    runs = [p["max_loss_run"] for p in latest if p.get("max_loss_run") is not None]
                    f.update(max_loss_run=max(runs, default=None), burst_measured=bool(runs))
            pub = config.get("public_interface", "eth0")
            cap = config.get("public_combined_mbps")
            if client and cap and cap > 0:
                util = []
                for s in window:
                    rates = s.get("host", {}).get("ifaces", {}).get(pub, {})
                    rx, tx = rates.get("rx_mbps"), rates.get("tx_mbps")
                    util.append((s.get("interval"), (rx + tx) / cap if rx is not None and tx is not None else None))
                shared_features = dict(shared_capacity_mbps=cap, utilization_last=util[-1][1],
                                       util_sustained=sustained(util, lambda x: x >= thresholds["util_warn"]),
                                       util_severe=sustained(util, lambda x: x >= thresholds["util_severe"]))
                # Interface utilization is shared by both client directions.
                # Keep it out of directional events so c2s cannot inherit a
                # server-side saturation label without receiver evidence.
                if sender:
                    f.update(shared_features)
            if not sender and not f.get("receiver_evidence"):
                # Older ss versions do not expose receive-side out-of-order
                # data. Keep c2s/u2s unknown without that or UDP evidence.
                continue
            tags_for_group, _ = mechanisms(f, thresholds)
            netset = affected.get(direction, set())
            worst = None
            if netset:
                # Keep a single representative inside the restricted local event only.
                def rank(net):
                    pf = group_features(window, "prefixes", net, sender, thresholds)
                    return (ratio(pf.get("retrans_num"), pf.get("retrans_den")) or 0,
                            pf.get("reorder_ratio") or 0, pf.get("rtt_ratio_last") or 0)
                worst = max(sorted(netset), key=rank)
                # Localized evidence is allowed to surface even when the group average is low.
                if not tags_for_group:
                    f = group_features(window, "prefixes", worst, sender, thresholds)
                    if f["rtt_sustained"] and not mechanisms(f, thresholds)[0]:
                        f["elevated_rtt_only"] = True
                        events.append(dict(start=start, end=end, direction=direction, group=group,
                                           tags=["elevated_rtt"], severity="warning", features=f, prefixes=sorted(netset),
                                           scope=scope(netset, active),
                                           target=next((s.get("target_peers", {}).get(worst) for s in reversed(window)
                                                        if worst in s.get("target_peers", {})), None)))
                        continue
            target = next((s["target_peers"][worst or group] for s in reversed(window)
                           if (worst or group) in s.get("target_peers", {})), None)
            add(direction, group, f, target, netset)
    if shared_features:
        add("shared", config.get("public_interface", "eth0"), shared_features)
    # System-wide counters cannot identify the direction or the affected connection.
    delta = [s.get("host", {}).get("delta", {}) for s in window]
    local = {k: total(delta, k) for k in ("softnet.dropped", "TcpExt.ListenOverflows", "TcpExt.ListenDrops",
              "TcpExt.TCPBacklogDrop", "TcpExt.TCPRcvQDrop")}
    for s in window:
        for dev, data in s.get("host", {}).get("qdisc", {}).items():
            name = dev + ".qdisc_drops"
            if data.get("delta", {}).get("drops") is not None:
                local[name] = (local.get(name) or 0) + data["delta"]["drops"]
    for name in {k for row in delta for k in row if k.endswith((".rx_drops", ".tx_drops"))}:
        local[name] = total(delta, name)
    add("host", "host", {"local_drops": max((v for v in local.values() if v is not None), default=None),
                         "individual_counters": local})
    for ts, p in recent:
        if not start <= ts <= end:
            continue
        if p.get("kind") == "tls" and p.get("route_valid") is True:
            if p.get("connect_ms") is not None and p["connect_ms"] >= thresholds["connect_ms"]:
                add("s2u", p.get("host"), {"connect_slow": True, "connect_ms": p["connect_ms"],
                    "family": p.get("family"), "syn_retrans_host": total(delta, "TcpExt.TCPSynRetrans")}, p.get("target"))
        if p.get("kind") == "pmtu" and p.get("exact") and p.get("ok") and p.get("max_confirmed_ip_bytes"):
            mtu = p["max_confirmed_ip_bytes"]
            # The path should carry what the tunnel interface advertises;
            # a configured tunnel_mtu replaces that reference.
            reference = config.get("tunnel_mtu") or p.get("interface_mtu")
            if reference and mtu < reference:
                add("s2u", "pmtu", {"pmtu_below_reference": True, "confirmed_ip_bytes": mtu,
                    "reference_tunnel_mtu": reference}, p.get("target"))
    return events
