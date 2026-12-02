"""Filesystem and packet-header boundaries, without live probes."""

import json
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from evidence import EvidenceManager, _capture_plans


class EvidenceTests(unittest.TestCase):
    now = 1800000000

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.config = {"evidence": {"capture_mode": "off", "min_free_gib": 0}}
        self.manager = EvidenceManager(self.root, self.config)

    def segment(self, at, size=10):
        path = self.manager.ring / ("%d-client4.pcap" % at)
        path.write_bytes(b"x" * size)
        path.with_suffix(".stats.json").write_text(json.dumps({"start": at, "end": at + 60}))
        return path

    def test_header_limits_and_upstream_scope(self):
        plans = _capture_plans({"upstream_local_addresses": ["192.0.2.4", "2001:db8::4"]})
        self.assertEqual([("client4", 54), ("upstream4", 54), ("upstream6", 74)],
                         [(name, n) for name, _, n, _ in plans])
        self.assertIn("host 192.0.2.4", plans[1][3])
        self.assertIn("host 2001:db8::4", plans[2][3])
        self.assertIn("ip6[6] = 6", plans[2][3])
        self.assertEqual(len(_capture_plans({})), 1)

    def test_incident_pins_pre_and_post_on_restart(self):
        unseen = self.segment(self.now - 500)
        pre = self.segment(self.now - 299)
        relative = self.manager.trigger("event/unsafe", self.now)
        directory = self.root / relative
        self.assertTrue((directory / pre.name).is_file())
        self.assertFalse((directory / unseen.name).exists())
        self.assertTrue(os.path.samefile(directory / pre.name, pre))
        post = self.segment(self.now + 100)
        late = self.segment(self.now + 200)
        self.manager = EvidenceManager(self.root, self.config)
        self.manager.tick(self.now + 300, False)
        self.assertTrue((directory / post.name).is_file())
        self.assertFalse((directory / late.name).exists())
        self.assertEqual(json.loads((directory / "manifest.json").read_text())["state"], "closed")

    def test_data_retention_only_owns_known_names(self):
        old = self.root / "metrics-20260101-09.jsonl.gz"
        fresh = self.root / "probes-20261201.jsonl"
        unmanaged = self.root / "foreign.jsonl.gz"
        for p, age in [(old, 4), (fresh, 1), (unmanaged, 5)]:
            p.touch()
            os.utime(str(p), (self.now - 86400 * age,) * 2)
        self.manager.tick(self.now, False)
        self.assertFalse(old.exists())
        self.assertTrue(fresh.exists())
        self.assertTrue(unmanaged.exists())

    def test_quota_eviction_protects_pending(self):
        first = self.root / self.manager.trigger("old", self.now - 10000)
        self.manager.tick(self.now - 9500, False)
        (first / "mtr-client.txt").write_bytes(b"a" * 20000)
        self.manager._recount()
        self.manager.quota = 15000
        latest = self.root / self.manager.trigger("new", self.now)
        self.assertFalse(first.exists())
        self.assertTrue(latest.is_dir())
        self.segment(self.now - 10, size=14000)
        self.manager.tick(self.now, False)
        self.assertTrue(self.manager.pending[latest]["quota_limited"])
        self.assertFalse(list(latest.glob("*.pcap")))

    def test_extend_reuses_pending_incident(self):
        relative = self.manager.trigger("repeat", self.now)
        manifest = self.root / relative / "manifest.json"
        self.assertEqual(self.manager.extend(relative, self.now + 60), relative)
        self.assertGreaterEqual(json.loads(manifest.read_text())["until"], self.now + 180)
        self.manager.tick(self.now + 1000, False)
        self.assertIsNone(self.manager.extend(relative, self.now + 1000))

    def test_disk_floor_stops_capture_and_expires_nothing(self):
        self.manager.mode = "ring"
        self.manager.floor = 10
        with mock.patch("evidence.shutil.disk_usage", return_value=mock.Mock(free=9)), \
             mock.patch("evidence.subprocess.Popen") as launcher:
            old_segment = self.segment(self.now - 1100)
            self.assertTrue(self.manager.tick(self.now, True)["low_disk"])
            self.assertIsNone(self.manager.trigger("pressure", self.now))
            launcher.assert_not_called()
            self.assertTrue(old_segment.exists())

    def test_unauthorized_trace_target_skipped(self):
        with mock.patch("evidence.subprocess.Popen") as launcher:
            self.manager.trigger("no-probe", self.now, {"client": "192.0.2.5"})
            launcher.assert_not_called()


if __name__ == "__main__":
    unittest.main()
