from pathlib import Path
from unittest import TestCase, mock
import sys
import tempfile

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import probes
import responder


class ResponderTests(TestCase):
    def setUp(self):
        self.ep = {"bind": "192.0.2.2", "port": 2112, "allow_source": "8.8.8.8/32"}

    def test_single_public_source_and_specific_port(self):
        ep = responder.endpoint(self.ep)
        args = responder.rule(ep)
        self.assertEqual(["!", "-s", "8.8.8.8/32"], args[4:7])
        self.assertIn("192.0.2.2/32", args)
        self.assertEqual("DROP", args[-1])
        for key, value in [("bind","0.0.0.0"), ("allow_source","10.0.0.1/32"),
                           ("allow_source","8.8.8.0/24"), ("allow_source","ff02::1"), ("port",80)]:
            with self.subTest(key=key, value=value), self.assertRaises(ValueError):
                responder.endpoint(dict(ep, **{key:value}))

    def test_arm_fails_without_claiming_foreign_rule(self):
        with tempfile.TemporaryDirectory() as temp:
            state = Path(temp) / "firewall.json"
            with mock.patch.object(responder,"STATE",state), mock.patch("socket.socket"), \
                    mock.patch.object(responder,"iptables",return_value=True) as ipt:
                with self.assertRaises(RuntimeError):
                    responder.arm(self.ep)
                self.assertFalse(state.exists())
                ipt.assert_called_once_with("-C", self.ep)

    def test_disarm_uses_exact_saved_rule(self):
        with mock.patch.object(responder,"STATE") as state, mock.patch.object(responder,"read_private",return_value=self.ep), \
                mock.patch.object(responder,"iptables",return_value=True) as ipt:
            responder.disarm()
            self.assertEqual(ipt.call_args_list,[mock.call("-C",self.ep), mock.call("-D",self.ep)])
            state.unlink.assert_called_once()


class PrivateArgsTests(TestCase):
    def test_client_argv_mentions_only_key_path(self):
        fake_path = "/etc/xyai-netprobe-client/irtt.key"
        with mock.patch("pathlib.Path.is_file",return_value=True), mock.patch("pathlib.Path.stat") as st, \
                mock.patch("pathlib.Path.read_text",side_effect=AssertionError("Python should never read HMAC")):
            st.return_value.st_mode = 0o100600
            binary = str(Path("/opt/xyai-netprobe/irtt-private").absolute())
            args = probes.udp_args({"mode":"B","peer":"192.0.2.2","port":2112,"key_file":fake_path,
                                   "private_binary":binary}, "client", False)
            self.assertEqual(args[:3], [binary, "client", str(Path(fake_path))])
            self.assertFalse(any("--hmac" in a for a in args))
