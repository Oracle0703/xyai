#!/bin/sh
set -u
uname -sr
date -Is
python3 --version
ip -V
ss -V
for cmd in irtt mtr tcpdump ping tc ethtool chronyc timedatectl; do command -v "$cmd" || echo "unavailable $cmd"; done
ip -br addr
ip -d link show dev looped-network
ip -4 rule
ip -6 rule
ip route show table all
ip -6 route show table all
ss -HtinpeO state established '( dport = :443 or sport = :52997 )'
sysctl net.ipv4.tcp_congestion_control net.ipv4.tcp_slow_start_after_idle net.ipv4.tcp_rmem net.ipv4.tcp_wmem net.ipv4.tcp_mtu_probing net.ipv4.tcp_notsent_lowat net.core.default_qdisc net.core.somaxconn
df -h /var/lib
nft list ruleset
iptables -S
timedatectl show -p NTP -p NTPSynchronized
systemctl show sub2api postgresql@15-main redis-server nginx netdata -p Id -p MainPID -p ExecMainStartTimestamp -p NRestarts
