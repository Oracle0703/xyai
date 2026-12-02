"""Manage the single IPv4 source filter owned by the irtt UDP responder."""
import argparse
import ipaddress
import json
import os
from pathlib import Path
import socket
import stat
import subprocess
import sys


CONFIG = Path("/etc/xyai-netprobe/responder.json")
STATE = Path("/run/xyai-netprobe-responder/firewall.json")
IPTABLES = "/usr/sbin/iptables"
BINARY = "/opt/xyai-netprobe/irtt-private"


def endpoint(config):
    bind = ipaddress.IPv4Address(config["bind"])
    source = ipaddress.IPv4Network(config["allow_source"], strict=True)
    port = config["port"]
    if bind.is_unspecified or bind.is_multicast or bind.is_reserved:
        raise ValueError("a specific local unicast IPv4 address is required")
    if source.prefixlen != 32 or not source.network_address.is_global or source.network_address.is_multicast:
        raise ValueError("allow_source must be one public IPv4 /32")
    if type(port) != int or not 1024 <= port <= 65535:
        raise ValueError("the responder requires an unprivileged UDP port")
    return dict(bind=str(bind), port=port, allow_source=str(source))


def rule(ep):
    return ["-p", "udp", "-d", ep["bind"]+"/32", "!", "-s", ep["allow_source"],
            "--dport", str(ep["port"]), "-m", "comment", "--comment", "xyai-netprobe-irtt",
            "-j", "DROP"]


def iptables(action, ep):
    prefix = ["-I", "INPUT", "1"] if action == "-I" else [action, "INPUT"]
    proc = subprocess.run([IPTABLES, "-w", "5"] + prefix + rule(ep), stdout=subprocess.DEVNULL)
    if proc.returncode == 1 and action == "-C":
        return False
    if proc.returncode:
        raise RuntimeError("IPv4 source filter command failed")
    return True


def read_private(path):
    file_stat = path.stat()
    if path.is_symlink() or file_stat.st_uid != 0 or not stat.S_ISREG(file_stat.st_mode) or file_stat.st_mode & 0o022:
        raise ValueError("expected root-controlled regular configuration file")
    return json.loads(path.read_text(encoding="utf8"))


def disarm():
    if not STATE.exists():
        return
    old = endpoint(read_private(STATE))
    if iptables("-C", old):
        iptables("-D", old)
    STATE.unlink()


def arm(ep):
    # Verify the port is free before applying a filter that could affect an existing listener.
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as test:
        test.bind((ep["bind"], ep["port"]))
    disarm()
    if iptables("-C", ep):
        raise RuntimeError("matching rule already exists without an ownership record")
    STATE.parent.mkdir(mode=0o700, exist_ok=True)
    st = STATE.parent.lstat()
    if not stat.S_ISDIR(st.st_mode) or st.st_uid != 0 or st.st_mode & 0o077:
        raise ValueError("unsafe runtime directory")
    # Persist the tuple first so ExecStopPost can roll back even after a failed start.
    tmp = STATE.with_suffix(".tmp")
    with tmp.open("w", encoding="utf8") as f:
        json.dump(ep, f)
    os.replace(str(tmp), str(STATE))
    iptables("-I", ep)
    if not iptables("-C", ep):
        raise RuntimeError("failed to verify the responder rule")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("arm", "serve", "disarm"))
    args = parser.parse_args()
    os.umask(0o077)
    if args.action == "disarm":
        disarm()
        return
    config = read_private(CONFIG)
    ep = endpoint(config)
    key_file = config["key_file"]
    if not isinstance(key_file, str) or not Path(key_file).is_absolute():
        raise ValueError("key_file must be absolute")
    if args.action == "arm":
        arm(ep)
        return
    if read_private(STATE) != ep:
        raise RuntimeError("firewall ownership record does not match the configured endpoint")
    addr = "%s:%d" % (ep["bind"], ep["port"])
    os.execv(BINARY, [BINARY, "server", key_file, "-4", "-b", addr, "-d", "60s",
                      "-i", "100ms", "-l", "96", "--no-dscp"])


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, KeyError) as err:
        sys.exit(str(err))
