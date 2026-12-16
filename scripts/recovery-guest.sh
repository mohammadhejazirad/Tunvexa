#!/bin/sh
# Run exclusively inside the detached systemd VM, with an extra network
# namespace for the helper and a separate SSH client in the guest.
set -eu
grep -qw tvxlab=systemd /proc/cmdline
test "$(id -u)" = 0
test "$(cat /proc/1/comm)" = systemd
test "$(ls /sys/class/net)" = lo
state=/var/lib/tunvexa-network
test -d "$state"
test ! -e "$state/network.json"
mkdir -p /dev/net
test -c /dev/net/tun || mknod /dev/net/tun c 10 200
chmod 666 /dev/net/tun
for module in /mods/*.ko; do insmod "$module"; done
export TVX_OUTSIDE="$(readlink /proc/self/ns/net)" TVX_LAB_DIR="$state"
/usr/bin/unshare --net sleep 315 &
holder=$!
trap 'kill "$holder" 2>/dev/null || true' EXIT
i=0
while [ "$(readlink /proc/$holder/ns/net)" = "$TVX_OUTSIDE" ]; do
    i=$((i+1))
    test "$i" -le 50
    sleep .05
done
ns() { /usr/bin/nsenter -t "$holder" -n "$@"; }
service() {
    ns /usr/bin/setpriv --reuid="$netuid" --regid="$netgid" --clear-groups --no-new-privs \
        --ambient-caps=-all,+net_admin --inh-caps=-all,+net_admin --bounding-set=-all,+net_admin "$@"
}
recover() {
    /usr/bin/setpriv --reuid=1000 --regid=1000 --groups="$controlgid" --no-new-privs /lab/tunvexa recover --yes --json
}
/usr/bin/ip link add management type veth peer name tvxlab
/usr/bin/ip link set tvxlab netns "$holder"
/usr/bin/ip addr add 192.0.2.2/24 dev management
/usr/bin/ip link set management up
ns /usr/bin/ip link set lo up
ns /usr/bin/ip addr add 192.0.2.1/24 dev tvxlab
ns /usr/bin/ip link set tvxlab up
ns /usr/bin/ip route add default via 192.0.2.2
# Wait for IPv6 duplicate address detection. Its new link-local route
# would legitimately invalidate a previously reviewed dual-stack plan.
i=0
until ns /usr/bin/ip -6 route show table local dev tvxlab | grep -q 'local fe80:'; do
    i=$((i+1))
    test "$i" -le 100
    sleep .05
done
ns /usr/sbin/nft add table inet unrelated
printf 'nameserver 198.18.0.53\n' >/etc/resolv.conf
mkdir -p /run/systemd/system/tunvexa-network@.service.d
printf '[Service]\nNetworkNamespacePath=/proc/%s/ns/net\n' "$holder" >/run/systemd/system/tunvexa-network@.service.d/lab.conf
systemctl daemon-reload
ssh-keygen -q -t ed25519 -N '' -f /run/lab-key
cp /run/lab-key.pub "$state/identity.pub"
chmod 644 "$state/identity.pub"
ns /usr/bin/setpriv --reuid="$netuid" --regid="$netgid" --clear-groups --no-new-privs /lab/network.test -test.run='^TestNamespaceSSH$' &
i=0
while [ ! -s "$state/known_hosts" ]; do
    i=$((i+1))
    test "$i" -le 60
    sleep .05
done
login() {
    # Always invoked in the background or in a pipeline. The caller needs
    # the real SSH PID to close the original stream during a live lease.
    exec ssh -F /dev/null -T -i /run/lab-key -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=yes \
        -o UserKnownHostsFile="$state/known_hosts" -o ConnectTimeout=4 -p 43210 lab@192.0.2.1 verify
}
mkfifo /run/stream
exec 3<>/run/stream
heartbeat() {
    echo "$1" >&3
    i=0
    until grep -qx "$1" /run/echo; do
        i=$((i+1))
        test "$i" -le 60
        sleep .05
    done
}
primary_login() {
    login </run/stream >/run/echo &
    primary=$!
    heartbeat "$1"
    test "$(cat /proc/"$primary"/comm)" = ssh
    port=$(ns /usr/bin/ss -Htn state established | awk '/192.0.2.1:43210/ {print $4}' | cut -d: -f2)
    test "$port" -ge 1
    export SSH_CONNECTION="192.0.2.2 $port 192.0.2.1 43210"
}
primary_login ready
export TVX_TRIAL=checkpoint-5
snapshot() {
    ns /usr/bin/ip -j -4 rule
    ns /usr/bin/ip -j -6 rule
    ns /usr/bin/ip -j -4 route show table all
    ns /usr/bin/ip -j -6 route show table all
    ns /usr/sbin/nft -j list ruleset
    cat /etc/resolv.conf
}
snapshot >/run/before
code=0
service /lab/network.test -test.run='^TestNamespaceGuard$' || code=$?
test "$code" = 137
test -s "$state/network.json"
ns /usr/bin/ip -j -4 rule | grep -q 50721
ns /usr/bin/ip -j -6 rule | grep -q 50721
ns /usr/sbin/nft list tables | grep -q tvx_
heartbeat interrupted
recover | grep -q 'Recovered the service-owned network lease'
test ! -e "$state/network.json"
snapshot >/run/after
cmp /run/before /run/after
heartbeat restored
test "$(echo reconnected | login)" = reconnected
recover | grep -q 'No network recovery journal'
. /lab/tunnel-guest.sh
rm /run/systemd/system/tunvexa-network@.service.d/lab.conf
rmdir /run/systemd/system/tunvexa-network@.service.d
systemctl daemon-reload
echo "PASS CLI recovery after SIGKILL, systemd socket, unchanged main routes and firewall, existing and fresh SSH"
