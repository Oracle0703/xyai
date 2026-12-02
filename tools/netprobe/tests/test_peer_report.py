import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from peer_report import compare


class PeerReportTests(unittest.TestCase):
    def test_unknown_loss_and_clock_and_no_source_changes(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            server, peer, out = root/"118",root/"client",root/"out"
            server.mkdir()
            peer.mkdir()
            rows=[]
            for direction in ("c2s","s2c"):
                rows.append(dict(kind="irtt",mode="B",direction=direction,ok=True,start="2026-12-01T10:00:30+08:00",
                                 ts="2026-12-01T10:01:30+08:00",lost_packets=2,unknown_loss=3,
                                 sent=600 if direction=="c2s" else None,loss_pct=None,max_loss_run=1,
                                 lost_seqnos=[20,23],unknown_seqnos=[597,598,599]))
            rows += [dict(kind="health",ts="2026-12-01T10:01:12+08:00",ok=True,ttfb_ms=22.1,total_ms=23),
                     dict(kind="irtt",ts="2026-12-01T10:12:00+08:00",ok=False,error="session_failed")]
            path=peer/"probes-20261201.jsonl"
            path.write_text("\n".join(json.dumps(r) for r in rows))
            event=server/"events.jsonl"
            event.write_text(json.dumps(dict(start="2026-12-01T10:01:00+08:00",end="2026-12-01T10:02:00+08:00",
                                             direction="s2c",tags=["retransmission"],target="192.0.2.1")))
            before=(path.read_bytes(),event.read_bytes())
            result=compare(server,peer,"20261201",out)
            self.assertEqual(result["clock"]["state"],"unknown_offset")
            self.assertEqual(result["unresolved_packets_with_session_id"],3)
            self.assertIsNone(result["udp"]["s2c"]["loss_pct_complete_sessions"])
            self.assertEqual(result["peer_rows"][0]["unknown_seqnos"],[597,598,599])
            self.assertEqual(result["failed_udp_sessions"],1)
            self.assertEqual(result["health"]["p95_ttfb_ms"],22.1)
            minute=next(w for w in result["windows"] if "10:01:00" in w["minute"])
            self.assertEqual(len(minute["peer_rows"]),3)
            self.assertEqual(len(minute["server_events"]),1)
            self.assertNotIn("192.0.2.1",json.dumps(result))
            self.assertEqual((path.read_bytes(),event.read_bytes()),before)
            self.assertTrue((out/"20261201-peer.md").is_file())
            with self.assertRaises(ValueError):
                compare(server,peer,"20261201",server/"report")

    def test_clock_offset_can_shift_observation_across_local_midnight(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            server=root/"118"
            server.mkdir()
            path=root/"peer.jsonl"
            path.write_text(json.dumps(dict(kind="health",ts="2026-12-01T23:59:59+08:00",ok=True,ttfb_ms=2,total_ms=2)))
            data=compare(server,path,"20261202",root/"output",2000,200)
            self.assertEqual(data["clock"]["state"],"offset_and_error_supplied")
            self.assertEqual(data["health"]["ok"],1)
            self.assertFalse(data["server_events_available"])
            self.assertEqual(data["windows"][0]["minute"][:16],"2026-12-02T00:00")
