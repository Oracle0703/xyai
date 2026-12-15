#!/usr/bin/python3 -I
"""One local, schema-compatible sub2api binary release. Never runs the candidate as root."""
import argparse
from dataclasses import asdict, dataclass
import hashlib
import http.client
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tempfile
import time

if sys.platform == "linux":
    import fcntl
    import pwd


STATE = Path("/var/lib/xyai-astra-release")
UNIT = "sub2api.service"
TIMEOUT = 60


def check(condition, message):
    if not condition:
        raise RuntimeError(message)


def systemctl(*args):
    return subprocess.run(
        ["/bin/systemctl", *args, UNIT], check=True, text=True,
        stdout=subprocess.PIPE, timeout=120, stdin=subprocess.DEVNULL,
        env={"LC_ALL": "C", "PATH": "/usr/sbin:/usr/bin:/sbin:/bin"},
    ).stdout


@dataclass(frozen=True)
class Service:
    path: Path
    uid: int
    gid: int
    pid: int
    active: bool


def service():
    raw = systemctl("show", "--all", "-p", "User,Group,MainPID,ActiveState,ExecStart")
    info = dict(line.split("=", 1) for line in raw.splitlines() if "=" in line)
    check(info["User"] == "sub2api" and info.get("Group") in ("", "sub2api"),
          "仅支持 sub2api 服务账号及其默认组")
    user = pwd.getpwnam("sub2api")
    check(user.pw_uid > 0 and user.pw_gid > 0, "服务账号或组不能是 root")
    command = info["ExecStart"]
    match = re.match(r"^\{\s*path=(/[a-zA-Z0-9_.+/-]+/server)\s*;", command)
    check(match and command.count("path=") == 1, "无法识别唯一的 ExecStart 路径")
    path = Path(match.group(1))
    check(path.resolve(strict=True) == path, "服务文件或上级目录含符号链接")
    return Service(path, user.pw_uid, user.pw_gid, int(info["MainPID"]), info["ActiveState"] == "active")


def digest(path, output=None):
    # Hash the exact bytes being copied, including during rollback.
    check(stat.S_ISREG(path.lstat().st_mode), "文件必须是普通文件 " + str(path))
    fd = os.open(path, os.O_RDONLY | getattr(os, "O_NOFOLLOW", 0) | getattr(os, "O_NONBLOCK", 0))
    with os.fdopen(fd, "rb") as source:
        check(stat.S_ISREG(os.fstat(fd).st_mode), "备份源发生变化")
        return hash_stream(source, output)


def hash_stream(source, output=None):
    h = hashlib.sha256()
    for chunk in iter(lambda: source.read(1024 * 1024), b""):
        h.update(chunk)
        if output is not None:
            output.write(chunk)
    return h.hexdigest()


def running_hash(unit, allow_replaced=False):
    check(unit.active and unit.pid > 1, "服务未运行")
    proc = Path("/proc") / str(unit.pid)
    exe = proc / "exe"
    name = os.readlink(exe)
    # A restart failure might leave the old process on the unlinked inode.
    replaced = allow_replaced and name == str(unit.path) + " (deleted)"
    check(proc.stat().st_uid == unit.uid and
          (replaced or (name == str(unit.path) and exe.samefile(unit.path))),
          "MainPID 的用户或程序与 ExecStart 不符")
    with exe.open("rb") as source:
        return hash_stream(source)


def healthy(port):
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
    try:
        conn.request("GET", "/health")
        reply = conn.getresponse()
        return reply.status == 200 and json.loads(reply.read(4096)).get("status") == "ok"
    except (OSError, http.client.HTTPException, ValueError, AttributeError):
        return False
    finally:
        conn.close()


@dataclass(frozen=True)
class Release:
    path: str
    uid: int
    gid: int
    old: str
    new: str
    port: int

    def matches(self, unit):
        return (self.path, self.uid, self.gid) == (str(unit.path), unit.uid, unit.gid)


def sync_dir(path):
    fd = os.open(path, os.O_DIRECTORY | os.O_RDONLY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def backup(unit, record):
    # Publish backup and manifest together. Never rotate a known-good backup.
    saved = STATE / "saved"
    if not saved.exists():
        staging = Path(tempfile.mkdtemp(dir=STATE))
        try:
            with (staging / "server").open("xb") as out:
                check(digest(unit.path, out) == record.old, "备份时运行文件发生变化")
                out.flush()
                os.fsync(out.fileno())
            with (staging / "release.json").open("x", encoding="utf-8") as out:
                json.dump(asdict(record), out, sort_keys=True)
                out.flush()
                os.fsync(out.fileno())
            sync_dir(staging)
            staging.rename(saved)
            sync_dir(STATE)
        finally:
            if staging.exists():
                shutil.rmtree(staging)
    check(load(unit) == record, "已有不同的发布记录，拒绝覆盖")


def load(unit):
    saved = STATE / "saved"
    record = Release(**json.loads((saved / "release.json").read_text(encoding="utf-8")))
    check(record.matches(unit) and type(record.port) is int and 1 <= record.port <= 65535
          and re.fullmatch("[0-9a-f]{64}", record.new) and record.new != record.old,
          "备份记录无效或服务目标已变")
    check(digest(saved / "server") == record.old, "备份校验失败")
    return record


def assign_owner(fd, unit):
    os.fchown(fd, unit.uid, unit.gid)
    os.fchmod(fd, 0o750)


def replace(unit, source, expected, current):
    target = unit.path
    fd, name = tempfile.mkstemp(prefix=".astra-", dir=target.parent)
    stage = Path(name)
    try:
        with os.fdopen(fd, "wb") as out:
            check(digest(source, out) == expected, "待安装文件哈希不符")
            out.flush()
            assign_owner(out.fileno(), unit)
            os.fsync(out.fileno())
        check(digest(stage) == expected and digest(target) == current, "替换期间文件已变化")
        os.replace(stage, target)
        sync_dir(target.parent)
    finally:
        stage.unlink(missing_ok=True)


def ready(record, expected):
    unit = service()
    check(record.matches(unit), "服务目标发生变化")
    if not unit.active or not healthy(record.port):
        return False
    try:
        return running_hash(unit) == expected
    except (OSError, RuntimeError):
        return False


def restart(record, expected, recovery=False):
    if recovery:
        systemctl("reset-failed")
    systemctl("restart")
    deadline = time.monotonic() + TIMEOUT
    while not ready(record, expected):
        check(time.monotonic() < deadline, "运行文件或本机健康检查未通过")
        time.sleep(1)


def rollback():
    unit = service()
    record = load(unit)
    current = digest(unit.path)
    check(current in (record.new, record.old), "当前文件不属于本次发布，拒绝覆盖")
    if unit.active and unit.pid > 1:
        try:
            check(running_hash(unit, allow_replaced=True) in (record.new, record.old),
                  "运行中的版本不属于本次发布")
        except (FileNotFoundError, ProcessLookupError):
            pass  # The failed process already exited.
    if current == record.new:
        replace(unit, STATE / "saved/server", record.old, record.new)
    elif ready(record, record.old):
        print("已运行原版本", record.old)
        return
    restart(record, record.old, recovery=True)
    print("已恢复原版本", record.old)


def deploy(candidate, port, expected):
    unit = service()
    check(1 <= port <= 65535 and candidate == unit.path.with_name("server.next"),
          "仅支持有效端口及 ExecStart 同目录下的 server.next")
    check(digest(candidate) == expected, "候选 SHA-256 不符")
    old = running_hash(unit)
    check(old != expected and healthy(port), "候选与当前程序相同，或原服务不健康")
    record = Release(str(unit.path), unit.uid, unit.gid, old, expected, port)
    backup(unit, record)
    check(service() == unit and running_hash(unit) == old, "备份时服务已变化")
    try:
        replace(unit, candidate, expected, old)
        restart(record, expected)
    except (Exception, KeyboardInterrupt) as failure:
        try:
            rollback()
        except (Exception, KeyboardInterrupt) as recovery:
            raise RuntimeError(f"发布失败 ({failure})，自动回退未确认 ({recovery})，请检查服务") from recovery
        raise RuntimeError(f"发布失败，已确认恢复原版本 ({failure})") from failure
    print("已发布并核对本机健康及程序哈希", expected)


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    commands = parser.add_subparsers(dest="action", required=True)
    install = commands.add_parser("deploy", allow_abbrev=False)
    install.add_argument("--candidate", required=True, type=Path)
    install.add_argument("--port", required=True, type=int)
    install.add_argument("--sha256", required=True, type=str.lower)
    commands.add_parser("rollback")
    commands.add_parser("status")
    args = parser.parse_args()
    check(sys.platform == "linux" and os.geteuid() == 0, "仅支持 Linux root")
    os.umask(0o077)
    if args.action == "deploy":
        STATE.mkdir(mode=0o700, exist_ok=True)
    elif args.action == "status" and not STATE.exists():
        unit = service()
        print(unit, "disk", digest(unit.path), "running", running_hash(unit) if unit.active else None)
        return
    state = STATE.lstat()
    check(stat.S_ISDIR(state.st_mode) and state.st_uid == 0 and stat.S_IMODE(state.st_mode) == 0o700,
          "备份目录必须归 root 所有且权限为 0700")
    lock = os.open(STATE, os.O_DIRECTORY | os.O_RDONLY)
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        if args.action == "deploy":
            deploy(args.candidate, args.port, args.sha256)
        elif args.action == "rollback":
            rollback()
        else:
            unit = service()
            print(unit, "disk", digest(unit.path))
            if (STATE / "saved").exists():
                record = load(unit)
                print(record, "healthy", healthy(record.port))
            if unit.active:
                print("running", running_hash(unit))
    finally:
        os.close(lock)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, RuntimeError, subprocess.SubprocessError) as err:
        sys.exit(f"操作未完成：{err}")
