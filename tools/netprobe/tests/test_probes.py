import sys
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import probes


def session(losses):
    packets = []
    for seq, lost in enumerate(losses):
        seen = lost == "false"
        packets.append(dict(seqno=seq, lost=lost, delay={"rtt": 10000000+seq*1000000} if seen else {},
                            ipdv={"send": 2000000, "receive": -5000000} if seen else {}))
    return {"round_trips": packets, "stats": {"packets_sent": len(packets)}}


class IRTTTests(unittest.TestCase):
    def test_directions_and_loss_runs(self):
        data = session(["false", "true_up", "true_up", "true_down", "false"])
        for mode, sending, returning in (("A","s2c","c2s"),("B","c2s","s2c")):
            with self.subTest(mode=mode):
                send, reply = probes.decoded_irtt(data, mode)
                self.assertEqual((sending, 5, 2, 2, 40, 2), tuple(send[k] for k in
                                 ("direction","sent","lost_packets","max_loss_run","loss_pct","jitter_p95_ms")))
                self.assertEqual((returning, 3, 1, 1, 5), tuple(reply[k] for k in
                                 ("direction","sent","lost_packets","max_loss_run","jitter_p95_ms")))
                self.assertAlmostEqual(reply["loss_pct"], 100/3)
                self.assertEqual(14, send["rtt_p95_ms"])

    def test_tail_loss_unknown_direction(self):
        for item in probes.decoded_irtt(session(["false","true","true"]), "A"):
            self.assertEqual(2, item["unknown_loss"])
            self.assertEqual(0, item["max_loss_run"])
            self.assertIsNone(item["loss_pct"])

    def test_invalid_format_rejected(self):
        with self.assertRaises(ValueError):
            probes.decoded_irtt(session(["wrong"]), "B")

    def test_bad_key_does_not_start_probe(self):
        with self.assertRaises((ValueError, OSError)):
            probes.udp_args(dict(mode="A",peer="192.0.2.1",key_file="nonexistent-file"), "118", False)

    def test_return_run_counts_replies_server_sent(self):
        data = session(["true_down", "true_up", "true_down", "false"])
        self.assertEqual(2, probes.decoded_irtt(data, "A")[1]["max_loss_run"])


class DiagnosticTests(unittest.TestCase):
    def test_size_limited_path(self):
        result = probes.search_pmtu(1450, lambda size: "success" if size <= 1350 else "too_big")
        self.assertEqual(1350, result["max_confirmed_ip_bytes"])
        self.assertTrue(result["exact"])

    def test_icmp_silence_is_inconclusive(self):
        result = probes.search_pmtu(1450, lambda size: "success" if size <= 84 else "unknown")
        self.assertEqual(84, result["max_confirmed_ip_bytes"])
        self.assertFalse(result["exact"])
        result = probes.search_pmtu(1450, lambda size: "unknown")
        self.assertIsNone(result["max_confirmed_ip_bytes"])

    def test_tls_requires_business_local_address_for_same_peer(self):
        target, actual = "192.0.2.1", "192.0.2.10"
        ctx = mock.MagicMock()
        with mock.patch("socket.socket") as ctor:
            conn = ctor.return_value.__enter__.return_value
            conn.getsockname.return_value = (actual, 10000)
            for sources, verified in (({}, None), ({target: ["192.0.2.11"]}, False), ({target:[actual]}, True)):
                output = probes.tls_probe("chatgpt.com", target, sources, ctx)
                self.assertTrue(output["ok"])
                self.assertIs(output["route_valid"], verified)
            conn.sendall.assert_not_called()
            self.assertEqual(ctx.wrap_socket.call_args[1]["server_hostname"], "chatgpt.com")
