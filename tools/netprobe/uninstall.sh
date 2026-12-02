#!/bin/sh
set -eu
role=${1:-server}
case "$role" in server|client|all) ;; *) echo "usage: $0 server|client|all" >&2; exit 2 ;; esac
remove_server() {
    systemctl disable --now xyai-netprobe-responder.service 2>/dev/null || true
    systemctl disable --now xyai-netprobe.service 2>/dev/null || true
    rm -f -- /etc/systemd/system/xyai-netprobe-responder.service /etc/systemd/system/xyai-netprobe.service
    rm -rf -- /opt/xyai-netprobe
}
remove_client() {
    systemctl disable --now xyai-netprobe-client.service 2>/dev/null || true
    rm -f -- /etc/systemd/system/xyai-netprobe-client.service
    rm -rf -- /opt/xyai-netprobe-client
}
case "$role" in server) remove_server ;; client) remove_client ;; all) remove_server; remove_client ;; esac
systemctl daemon-reload
echo "removed $role code and units; configuration, keys and data were preserved"
