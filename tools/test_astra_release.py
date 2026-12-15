"""Local fixtures only. No host service, process, or network access."""
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import Mock, patch

if __package__:
    from . import astra_release as release
else:
    import astra_release as release


class HostChecksTest(unittest.TestCase):
    def test_source_unit_only(self):
        output = ("User=sub2api\nGroup=sub2api\nMainPID=21\nActiveState=active\n"
                  "ExecStart={ path=/srv/app/bin/server ; argv[]=/srv/app/bin/server ; }")
        with patch.object(release, "systemctl", return_value=output) as ctl, \
                patch.object(release, "pwd", create=True) as pwd, \
                patch.object(Path, "resolve", autospec=True, side_effect=lambda p, **kw: p):
            pwd.getpwnam.return_value = Mock(pw_uid=101, pw_gid=101)
            self.assertEqual(Path("/srv/app/bin/server"), release.service().path)
            for invalid in ("User=root", "ExecStart={ path=/bin/sh ; }", "Group=root"):
                ctl.return_value = output + "\n" + invalid
                with self.assertRaises(RuntimeError):
                    release.service()

    def test_local_health_requires_both_http_and_json_success(self):
        with patch.object(release.http.client, "HTTPConnection") as client:
            reply = client.return_value.getresponse.return_value
            for code, data, expected in [(302, b'{"status":"ok"}', False), (200, b"html", False),
                                         (200, b'{"status":"ok"}', True)]:
                reply.status, reply.read.return_value = code, data
                self.assertEqual(expected, release.healthy(52997))
            client.assert_called_with("127.0.0.1", 52997, timeout=2)
            client.return_value.request.assert_called_with("GET", "/health")


class AstraReleaseTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.stub(release, "print", create=True)
        self.root = Path(directory.name)
        self.state = self.root / "private"
        self.state.mkdir()
        self.server = self.root / "server"
        self.candidate = self.root / "server.next"
        self.server.write_bytes(b"previous\x00")
        self.candidate.write_bytes(b"candidate\x00")
        self.old = release.digest(self.server)
        self.new = release.digest(self.candidate)
        self.running = self.old
        self.unhealthy = None
        self.calls = []
        self.stub(release, "STATE", new=self.state)
        self.stub(release, "TIMEOUT", new=0)
        self.stub(release, "sync_dir")
        self.stub(release, "assign_owner")
        self.stub(release, "service", side_effect=self.unit)
        self.stub(release, "systemctl", side_effect=self.command)
        self.stub(release, "healthy", side_effect=lambda port: port == 52997 and self.running != self.unhealthy)
        self.stub(release, "running_hash", side_effect=lambda unit, **kw: self.running)

    def stub(self, obj, name, **kwargs):
        context = patch.object(obj, name, **kwargs)
        self.addCleanup(context.stop)
        return context.start()

    def unit(self):
        return release.Service(self.server, 101, 101, 123 if self.running else 0, bool(self.running))

    def command(self, action):
        self.calls.append(action)
        if action == "restart":
            self.running = release.digest(self.server)

    def deploy(self):
        release.deploy(self.candidate, 52997, self.new)

    def test_manual_rollback_after_start_limit_is_repeatable(self):
        self.deploy()
        self.assertEqual(self.new, self.running)
        self.assertEqual(self.old, release.digest(self.state / "saved/server"))
        self.running = None
        release.rollback()
        release.rollback()
        self.assertEqual(self.old, self.running)
        self.assertEqual(["restart", "reset-failed", "restart"], self.calls)
        self.assertEqual(self.old, release.digest(self.state / "saved/server"))

    def test_unhealthy_candidate_restores_old_binary(self):
        self.unhealthy = self.new
        with self.assertRaisesRegex(RuntimeError, "已确认恢复"):
            self.deploy()
        self.assertEqual(["restart", "reset-failed", "restart"], self.calls)
        self.assertEqual(self.old, self.running)
        self.assertEqual(self.old, release.digest(self.server))

    def test_stale_pid_does_not_confirm_deployment(self):
        def stuck(action):
            self.calls.append(action)
        release.systemctl.side_effect = stuck
        with self.assertRaisesRegex(RuntimeError, "已确认恢复"):
            self.deploy()
        self.assertEqual(self.old, release.digest(self.server))
        self.assertEqual(["restart", "reset-failed", "restart"], self.calls)

    def test_restart_failure_resets_limit_before_recovery(self):
        def fail_first(action):
            if not self.calls:
                self.calls.append(action)
                self.running = None
                raise OSError("start-limit-hit")
            self.command(action)
        release.systemctl.side_effect = fail_first
        with self.assertRaisesRegex(RuntimeError, "已确认恢复"):
            self.deploy()
        self.assertEqual(["restart", "reset-failed", "restart"], self.calls)
        self.assertEqual(self.old, self.running)

    def test_failed_backup_and_hash_checks_never_replace_server(self):
        with self.assertRaises(RuntimeError):
            release.deploy(self.candidate, 52997, self.old)
        with self.assertRaises(RuntimeError):
            release.deploy(self.candidate, 52998, self.new)
        with patch.object(release, "running_hash", return_value=self.new), self.assertRaises(RuntimeError):
            self.deploy()
        with patch.object(release.os, "fsync", side_effect=OSError("no space")), self.assertRaises(OSError):
            self.deploy()
        self.assertEqual([], self.calls)
        self.assertEqual(self.old, release.digest(self.server))
        self.assertFalse((self.state / "saved").exists())

    def test_reject_different_deployment_without_rotating_backup(self):
        self.deploy()
        self.candidate.write_bytes(b"unrelated build")
        with self.assertRaises(RuntimeError):
            release.deploy(self.candidate, 52997, release.digest(self.candidate))
        self.running = "0" * 64
        with self.assertRaises(RuntimeError):
            release.rollback()
        self.running = self.new
        self.server.write_bytes(b"external upgrade")
        with self.assertRaises(RuntimeError):
            release.rollback()
        self.assertEqual(["restart"], self.calls)
        self.assertEqual(self.old, release.digest(self.state / "saved/server"))
        self.assertEqual(b"external upgrade", self.server.read_bytes())

    def test_bad_manifest_or_archive_cannot_be_restored(self):
        self.deploy()
        path = self.state / "saved/release.json"
        original = path.read_bytes()
        path.write_text(json.dumps(dict(json.loads(original), uid=0)), encoding="utf-8")
        with self.assertRaises(RuntimeError):
            release.rollback()
        path.write_bytes(original)
        (self.state / "saved/server").write_bytes(b"corrupt")
        with self.assertRaises(RuntimeError):
            release.rollback()
        self.assertEqual(["restart"], self.calls)
        self.assertEqual(self.new, release.digest(self.server))


if __name__ == "__main__":
    unittest.main()
