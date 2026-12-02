#!/bin/sh
# Stage one or both probe roles without enabling or restarting services.
set -eu
umask 077
role=${1:-server}
config=${2:-}
case "$role" in server|client|all) ;; *) echo "usage: $0 server|client|all [config.json]" >&2; exit 2 ;; esac
root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
server_dir=/opt/xyai-netprobe
client_dir=/opt/xyai-netprobe-client
binary=${IRTT_PRIVATE_BINARY:-}
if [ -z "$binary" ] && [ -x "$root/irtt-private/irtt-private-linux-amd64" ]; then binary=$root/irtt-private/irtt-private-linux-amd64; fi
if [ -z "$binary" ] && command -v go >/dev/null 2>&1 && [ -f "$root/irtt-private/go.mod" ]; then
    tmp=$(mktemp); trap 'rm -f "$tmp"' EXIT HUP INT TERM
    (cd "$root/irtt-private" && CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o "$tmp" .)
    binary=$tmp
fi

write_hashes() {
    dir=$1; tmp="$dir/SHA256SUMS.new"; : > "$tmp"
    find "$dir" -maxdepth 1 -type f ! -name 'SHA256SUMS' ! -name 'SYSTEMD-SHA256SUMS' ! -name 'BUILD' ! -name '*.new' -printf '%f\n' | sort | while read -r name; do
        (cd "$dir" && sha256sum "$name") >> "$tmp"
    done
    install -m 0600 "$tmp" "$dir/SHA256SUMS"; rm -f -- "$tmp"
}

write_systemd_hashes() {
    dir=$1; shift; tmp="$dir/SYSTEMD-SHA256SUMS.new"; : > "$tmp"
    for unit in "$@"; do sha256sum "$unit" >> "$tmp"; done
    install -m 0600 "$tmp" "$dir/SYSTEMD-SHA256SUMS"; rm -f -- "$tmp"
}

install_server() {
    [ -n "$binary" ] && [ -f "$binary" ] || { echo "irtt-private binary is required for server" >&2; exit 1; }
    # The distribution package may enable an unrestricted default responder.
    systemctl disable --now irtt.service 2>/dev/null || true
    install -d -m 0700 "$server_dir" /etc/xyai-netprobe /var/lib/xyai-netprobe/data
    for module in classify.py collector.py evidence.py hoststats.py main.py peer_report.py probes.py report.py responder.py; do install -m 0600 "$root/$module" "$server_dir/$module"; done
    install -m 0755 "$binary" "$server_dir/irtt-private"
    [ -f "$root/BUILD" ] && install -m 0600 "$root/BUILD" "$server_dir/BUILD"
    install -m 0644 "$root/xyai-netprobe.service" /etc/systemd/system/xyai-netprobe.service
    install -m 0644 "$root/xyai-netprobe-responder.service" /etc/systemd/system/xyai-netprobe-responder.service
    if [ -n "$config" ]; then python3 -m json.tool "$config" >/dev/null; [ -f /etc/xyai-netprobe/config.json ] || install -m 0600 "$config" /etc/xyai-netprobe/config.json; fi
    [ ! -f /etc/xyai-netprobe/responder.json ] || chmod 600 /etc/xyai-netprobe/responder.json
    write_hashes "$server_dir"
    write_systemd_hashes "$server_dir" /etc/systemd/system/xyai-netprobe.service /etc/systemd/system/xyai-netprobe-responder.service
}

install_client() {
    [ -n "$binary" ] && [ -f "$binary" ] || { echo "irtt-private binary is required for client" >&2; exit 1; }
    install -d -m 0755 "$client_dir" /etc/xyai-netprobe-client /var/lib/xyai-netprobe-client
    getent passwd xyai-netprobe-client >/dev/null 2>&1 || useradd --system --user-group --no-create-home --shell /usr/sbin/nologin xyai-netprobe-client
    install -o root -g xyai-netprobe-client -m 0440 "$root/probes.py" "$client_dir/probes.py"
    install -m 0755 "$binary" "$client_dir/irtt-private"
    [ -f "$root/BUILD" ] && install -m 0600 "$root/BUILD" "$client_dir/BUILD"
    install -m 0644 "$root/xyai-netprobe-client.service" /etc/systemd/system/xyai-netprobe-client.service
    if [ -n "$config" ]; then python3 -m json.tool "$config" >/dev/null; [ -f /etc/xyai-netprobe-client/config.json ] || install -o root -g xyai-netprobe-client -m 0440 "$config" /etc/xyai-netprobe-client/config.json; fi
    if [ -f /etc/xyai-netprobe-client/config.json ]; then
        CONFIG_PATH=/etc/xyai-netprobe-client/config.json CLIENT_BINARY="$client_dir/irtt-private" python3 - <<'PY'
import json, os, tempfile
path = os.environ["CONFIG_PATH"]
original = os.stat(path)
with open(path, encoding="utf8") as source:
    config = json.load(source)
irtt = config.get("probes", {}).get("irtt", {})
if irtt.get("private_binary") in (None, "/opt/xyai-netprobe/irtt-private"):
    irtt["private_binary"] = os.environ["CLIENT_BINARY"]
    fd, tmp = tempfile.mkstemp(prefix="config.", dir=os.path.dirname(path), text=True)
    with os.fdopen(fd, "w", encoding="utf8") as target:
        json.dump(config, target, indent=2)
        target.write("\n")
    os.chmod(tmp, 0o440)
    os.chown(tmp, original.st_uid, original.st_gid)
    os.replace(tmp, path)
PY
    fi
    if [ -f /etc/xyai-netprobe-client/irtt.key ]; then chown root:xyai-netprobe-client /etc/xyai-netprobe-client/irtt.key; chmod 0440 /etc/xyai-netprobe-client/irtt.key; fi
    write_hashes "$client_dir"
    write_systemd_hashes "$client_dir" /etc/systemd/system/xyai-netprobe-client.service
}

case "$role" in server) install_server ;; client) install_client ;; all) install_server; install_client ;; esac
systemctl daemon-reload
echo "staged $role; services were not enabled or restarted"
