import csv
import gzip
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from classify import classify_window, mechanisms, scope
from collector import COUNTERS, PassiveCollector, aggregate, difference, parse_ss, prefix, service_pids
from hoststats import qdisc
from report import parse_datetime, write_daily

# Structure from the Dec 1 read-only 118 snapshot; all endpoints are TEST-NET.
REAL = ('0 70 [::ffff:192.0.2.10]:52997 [::ffff:198.51.100.100]:53767 '
        'users:(("server",pid=1234,fd=323)) timer:(on,236ms,0) uid:997 ino:2192115848 '
        'sk:5e0cad <-> sack bbr wscale:10,7 rto:244 rtt:43.86/14.519 mss:1424 '
        'pmtu:8500 rcvmss:561 advmss:8448 cwnd:27 bytes_sent:7858294 bytes_retrans:220168 '
        'bytes_acked:7638126 bytes_received:533289 segs_out:6499 segs_in:2775 '
        'data_segs_out:6270 data_segs_in:2680 pacing_rate 11561656bps delivery_rate '
        '2890488bps delivered:6243 app_limited busy:128448ms retrans:0/287 dsack_dups:259 '
        'reordering:300 reord_seen:3 rcv_rtt:324708 rcv_space:61329 minrtt:28.686')


class SocketTests(unittest.TestCase):
    def test_real_line(self):
        s = parse_ss(REAL, 1234)
        self.assertEqual(s["dst"], "198.51.100.100")
        self.assertEqual(s["delivery_rate"], 2890488)
        self.assertEqual(s["rttvar"], 14.519)
        self.assertEqual(s["retrans_segs"], 287)
        self.assertEqual(s["algo"], "bbr")
        self.assertTrue(s["app_limited"])
        self.assertIsNone(s["rcv_ooopack"])
        self.assertIsNone(s["backoff"])
        self.assertEqual(parse_ss(REAL.replace("app_limited", "backoff:2"), 1234)["backoff"], 2)
        self.assertFalse(parse_ss(REAL.replace("app_limited", ""), 1234)["app_limited"])
        self.assertIsNone(parse_ss(REAL, 123))
        self.assertEqual(prefix("::ffff:198.51.100.100"), "198.51.100.0/24")
        self.assertEqual(prefix("2001:db8:1234:ab::10"), "2001:db8:1234::/48")

    def test_first_sample_disappearance_and_rollback(self):
        self.assertIsNone(difference(700, None))
        self.assertIsNone(difference(3, 700))
        self.assertIsNone(difference(None, 700))
        self.assertEqual(difference(707, 700), 7)
        row = parse_ss(REAL, 1234)
        self.assertIsNone(aggregate([(row, {k: None for k in COUNTERS})])["retrans_ratio"])
        self.assertEqual(aggregate([])["connections"], 0)

    def test_ss_omitted_zero_retrans_is_a_known_zero(self):
        line = REAL.replace("bytes_retrans:220168 ", "")
        parsed = parse_ss(line, 1234)
        self.assertEqual(parsed["bytes_retrans"], 0)
        first = {k: None for k in COUNTERS}
        second = dict(first)
        first.update(bytes_sent=1000, bytes_retrans=0)
        second.update(bytes_sent=2000, bytes_retrans=200)
        result = aggregate([(parsed, first), (parsed, second)])
        self.assertEqual(result["retrans_num"], 200)
        self.assertEqual(result["retrans_den"], 3000)
        self.assertEqual(result["retrans_ratio"], 200 / 3000)

    def test_ss_omitted_limit_timers_are_known_zeros(self):
        def busy(ms, limited=""):
            return parse_ss(REAL.replace("busy:128448ms", "busy:%dms%s" % (ms, limited)), 1234)
        def delta(before, after):
            return after, {k: difference(after[k], before[k]) for k in COUNTERS}
        self.assertEqual((busy(1000)["rwnd_limited"], busy(1000)["sndbuf_limited"]), (0, 0))
        # One limited socket among twenty busy ones, limited for the first time.
        rows = [delta(busy(1000), busy(61000, " rwnd_limited:20000ms(32.8%)"))] + [delta(busy(1000), busy(61000))] * 19
        group = aggregate(rows)
        self.assertEqual(group["peer_limited_num"], 20000)
        self.assertEqual(group["peer_limited_den"], 20 * 60000)
        self.assertNotIn("peer_window_limited", mechanisms({"peer_limited_ratio": group["peer_limited_ratio"]})[0])

    def test_unprinted_counter_stays_unknown_until_ss_shows_it(self):
        idle = REAL.replace("busy:128448ms ", "").replace("retrans:0/287 ", "")
        unknown = parse_ss(idle, 1234)
        self.assertEqual([unknown[k] for k in ("busy", "rwnd_limited", "retrans_segs", "rcv_ooopack")], [None] * 4)
        shown = parse_ss(idle, 1234, {"busy", "retrans", "rcv_ooopack"})
        self.assertEqual([shown[k] for k in ("busy", "retrans_segs", "rcv_ooopack")], [0, 0, 0])
        self.assertIsNone(shown["backoff"])

    def test_collector_learns_which_counters_ss_prints(self):
        quiet = REAL.replace("retrans:0/287 ", "").replace("sk:5e0cad", "sk:5e0cae")
        outputs = iter(["1234\n", "   1234 server\n", REAL + "\n" + quiet + "\n"])
        with mock.patch("collector.command", side_effect=lambda *args, **kwargs: next(outputs)):
            collector = PassiveCollector({"upstream_domains": []})
            collector.host = mock.Mock(**{"sample.return_value": {}})
            sample = collector.sample()
            collector.close()
        self.assertEqual(sample["groups"]["client"]["connections"], 2)
        self.assertIn("retrans", collector.printed)
        self.assertNotIn("rcv_ooopack", collector.printed)
        second = next(s for s in collector.previous.values() if s["cookie"] == "5e0cae")
        self.assertEqual(second["retrans_segs"], 0)
        self.assertIsNone(second["rcv_ooopack"])

    def test_worker_sockets_are_sampled_under_a_supervisor(self):
        # MainPID 1000 is the supervisor, 1234/1300 are workers overlapping in a
        # hot reload, 1400 is a plugin, 1500 is an unrelated process.
        lines = [REAL.replace("pid=1234", "pid=%d" % pid).replace("sk:5e0cad", "sk:%x" % pid)
                 for pid in (1234, 1300, 1400, 1500)]
        outputs = iter(["1000\n", "   1000 server\n   1234 server\n   1300 server\n   1400 my plugin\n",
                        "\n".join(lines) + "\n"])
        with mock.patch("collector.command", side_effect=lambda *args, **kwargs: next(outputs)):
            collector = PassiveCollector({"upstream_domains": []})
            collector.host = mock.Mock(**{"sample.return_value": {}})
            sample = collector.sample()
            collector.close()
        self.assertEqual(sample["pid"], 1000)
        self.assertEqual(sample["groups"]["client"]["connections"], 2)
        self.assertEqual({s["cookie"] for s in collector.previous.values()}, {"4d2", "514"})

    def test_service_pids_without_main_or_ps_output(self):
        self.assertEqual(service_pids(None, {}), set())
        with mock.patch("collector.command", return_value=""):
            self.assertEqual(service_pids(1234, {}), {1234})

    def test_deltas_are_paired(self):
        s = parse_ss(REAL, 1234)
        a = {k:None for k in COUNTERS}
        b = dict(a)
        a.update(bytes_sent=100, bytes_retrans=10)
        b.update(bytes_sent=900)
        g = aggregate([(s,a),(s,b)])
        self.assertEqual(g["bytes_sent"],1000)
        self.assertEqual(g["retrans_ratio"],.1)
        self.assertEqual(g["active"],2)

    def test_qdisc_counts_root_once(self):
        raw = ("qdisc mq 0: root\n Sent 30 bytes 10 pkt (dropped 3, overlimits 5 requeues 0)\n"
               " backlog 0b 0p requeues 0\nqdisc fq_codel 0: parent :2\n")
        self.assertEqual(qdisc(raw),dict(drops=3,overlimits=5,backlog_bytes=0,backlog_packets=0))

    def test_scope(self):
        self.assertEqual(scope({"a"}, set("abcde")), "single_prefix")
        self.assertEqual(scope({"a","b","c"}, set("abcdefghij")), "multiple_prefixes")
        self.assertEqual(scope({"a"}, set("abc")), "undetermined")


class DiagnosticTests(unittest.TestCase):
    def test_report_accepts_postgres_short_timezone(self):
        self.assertEqual(parse_datetime("2026-01-02 12:00:05.123456+08").utcoffset().total_seconds(), 8 * 3600)

    def test_report_pads_trimmed_fraction_for_python38(self):
        self.assertEqual(parse_datetime("2026-01-02 12:00:05.12+08").microsecond, 120000)
        # Python 3.8 accepts only this exact shape: six digits and +HH:MM.
        for text, strict in (("2026-01-02 12:00:05.12+08", "2026-01-02 12:00:05.120000+08:00"),
                             ("2026-01-02T12:00:05.1234567Z", "2026-01-02T12:00:05.123456+00:00"),
                             ("2026-01-02 12:00:05.5", "2026-01-02 12:00:05.500000"),
                             ("2026-01-02 12:00:05+08", "2026-01-02 12:00:05+08:00")):
            with self.subTest(text=text), mock.patch("report.datetime") as strict_parser:
                parse_datetime(text)
                strict_parser.fromisoformat.assert_called_once_with(strict)

    def test_path_mtu_is_compared_with_the_tunnel_interface(self):
        samples = [dict(ts=i * 5, interval=5, prefixes={}, groups={}, host={}) for i in range(1, 13)]
        def tagged(config, **measured):
            probe = dict(kind="pmtu", ts=30, ok=True, exact=True, target="192.0.2.1", **measured)
            return any("possible_mtu_below_reference" in e["tags"] for e in classify_window(samples, [probe], config))
        self.assertTrue(tagged({}, max_confirmed_ip_bytes=1400, interface_mtu=1500))
        self.assertFalse(tagged({}, max_confirmed_ip_bytes=1500, interface_mtu=1500))
        self.assertFalse(tagged({}, max_confirmed_ip_bytes=1400))
        self.assertFalse(tagged({"tunnel_mtu": 1400}, max_confirmed_ip_bytes=1400, interface_mtu=1500))

    def test_hit_and_exclusion(self):
        loss = dict(retrans_num=65536, retrans_den=1e6)
        cases = [
            ("possible_bandwidth_saturation", dict(loss, util_sustained=True, rtt_sustained=True), dict(loss)),
            ("possible_path_congestion", dict(loss, min_active=3,rtt_sustained=True), dict(loss,min_active=1,rtt_sustained=True)),
            ("possible_random_loss", dict(loss,rtt_stable=True,burst_measured=True,max_loss_run=1), dict(loss,rtt_stable=True)),
            ("possible_burst_loss", dict(max_loss_run=3),dict(max_loss_run=2)),
            ("reordering_observed", dict(reorder_ratio=.006),dict(reorder_ratio=.004)),
            ("possible_mtu_below_reference", dict(pmtu_below_reference=True),dict(pmtu_below_reference=False)),
            ("local_discard", dict(local_drops=2),dict(local_drops=0)),
            ("peer_window_limited", dict(peer_limited_ratio=.32),dict(peer_limited_ratio=.27)),
            ("possible_setup_loss", dict(connect_slow=True,syn_retrans_host=2),dict(connect_slow=True,syn_retrans_host=0)),
            ("inspect_upstream_service", dict(slow_request=True,healthy_network_coverage=True),
             dict(slow_request=True,healthy_network_coverage=False))]
        for name, hit, miss in cases:
            with self.subTest(name=name):
                self.assertIn(name, mechanisms(hit)[0])
                self.assertNotIn(name, mechanisms(miss)[0])

    def test_shared_public_capacity(self):
        samples = [dict(ts=i,interval=5,prefixes={},groups={"client":{"active":2,"rtt_inflation":{"p50":1.7},
                        "retrans_num":50000,"retrans_den":2000000}},host={"ifaces":{"eth0":{"rx_mbps":1100,"tx_mbps":650}}})
                   for i in range(5,61,5)]
        rows = classify_window(samples, [], {"public_combined_mbps":2000})
        self.assertTrue(any("high_shared_utilization" in e["tags"] and e["direction"]=="shared" for e in rows))
        rows = classify_window(samples, [], {"public_combined_mbps":None})
        self.assertFalse(any("high_shared_utilization" in e["tags"] for e in rows))

    def test_sustained_allows_eleven_five_second_intervals(self):
        samples = [dict(ts=i * 5, interval=5, prefixes={},
                        groups={"client": {"active": 2,
                                            "rtt_inflation": {"p50": 1.7},
                                            "retrans_num": 50000,
                                            "retrans_den": 2000000}},
                        host={"ifaces": {"eth0": {"rx_mbps": 1100,
                                                   "tx_mbps": 650}}})
                   for i in range(11)]
        rows = classify_window(samples, [], {"public_combined_mbps": 2000})
        self.assertTrue(any("high_shared_utilization" in e["tags"] and e["direction"] == "shared" for e in rows))

    def test_receiver_direction_without_evidence_is_not_emitted(self):
        samples = [dict(ts=i * 5, interval=5, prefixes={},
                        groups={"client": {"active": 2,
                                            "rtt_inflation": {"p50": 1.7}}},
                        host={"ifaces": {"eth0": {"rx_mbps": 1800,
                                                   "tx_mbps": 100}}})
                   for i in range(12)]
        rows = classify_window(samples, [], {"public_combined_mbps": 2000})
        self.assertTrue(any(e["direction"] == "shared" for e in rows))
        self.assertFalse(any(e["direction"] in ("c2s", "u2s") for e in rows))

    def test_receiver_reorder_evidence_allows_c2s_event(self):
        samples = [dict(ts=i * 5, interval=5, prefixes={},
                        groups={"client": {"active": 2,
                                            "reorder_num": 20,
                                            "reorder_den": 1000}},
                        host={})
                   for i in range(12)]
        rows = classify_window(samples, [], {})
        self.assertTrue(any(e["direction"] == "c2s" and
                            "reordering_observed" in e["tags"] for e in rows))

    def test_report_redacts_ip_and_matches_prefix(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            day, stamp = "20260102", 1767283210  # Jan 02 00:00:10 Asia/Shanghai
            from datetime import datetime
            from report import ZONE
            stamp = datetime(2026,1,2,12,tzinfo=ZONE).timestamp()
            with gzip.open(root / ("metrics-"+day+"-12.jsonl.gz"),"wt",encoding="utf-8") as out:
                out.write(json.dumps(dict(ts=stamp,groups={"client":dict(bytes_sent=100)},host={},
                                         raw_ss=[REAL],target_peers={"198.51.100.0/24":"198.51.100.100"}))+"\n")
            event = dict(start=stamp-5,end=stamp,direction="s2c",prefixes=["198.51.100.0/24"],
                         tags=["retransmission"],target="198.51.100.100")
            (root / "events.jsonl").write_text(json.dumps(event)+"\n")
            csvfile = root / "usage.csv"
            csvfile.write_text("created_at,duration_ms,ip_address,request_id\n2026-01-02T12:00:05+08:00,15000,198.51.100.100,Q-1\n")
            out = write_daily(root,day,csvfile)
            self.assertEqual(out["facts"]["observed_bytes"]["s2c"],100)
            self.assertEqual(len(out["slow_request_matches"][0]["events"]),1)
            self.assertNotIn("198.51.100.100", json.dumps(out))
