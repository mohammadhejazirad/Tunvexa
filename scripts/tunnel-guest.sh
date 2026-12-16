# Sourced only by recovery-guest.sh in the isolated systemd guest.
grep -qw tvxlab=systemd /proc/cmdline
test "$(readlink /proc/$holder/ns/net)" != "$TVX_OUTSIDE"
test -z "$(/usr/bin/ip route show default)"
echo TVX_SYSTEMD_TUN_START
/usr/bin/ip addr add 198.18.1.10/32 dev lo
/usr/bin/ip -6 addr add 2001:db8:1::10/128 dev lo nodad
cp /root/peer-key /run/peer-key
cp /root/unlock /home/lab/unlock
chown 1001:1001 /run/peer-key
chown 1000:1000 /home/lab/unlock
chmod 600 /run/peer-key /home/lab/unlock
/usr/bin/setpriv --reuid=1001 --regid=1001 --clear-groups --no-new-privs /lab/lab-server-systemd run -c stdin </root/peer.json >/dev/null 2>&1 &
remote=$!
/usr/bin/setpriv --reuid=1001 --regid=1001 --clear-groups --no-new-privs /lab/network.test -test.run='^TestServiceOrigin$' &
origin=$!
app=/home/lab/.local/lib/tunvexa/tunvexa
as_user() {
    ns /usr/bin/setpriv --reuid=1000 --regid=1000 --groups="$controlgid" --no-new-privs "$@"
}
as_user /lab/tunvexa install --user --yes >/dev/null
cli() {
    as_user "$app" --json --data-dir "$vault" --passphrase-file /home/lab/unlock "$@"
}
other_account() {
    TVX_PEER_ACCESS="$1" TVX_PEER_PORT="$upstream" ns /usr/bin/setpriv --reuid=1001 --regid=1001 --clear-groups --no-new-privs \
        /lab/network.test -test.run='^TestServicePeerOwner$'
}
safe() {
    test ! -e "$state/network.json"
    snapshot >/run/actual
    cmp /run/before /run/actual
    test -z "$(ns /usr/bin/ip link show dev tvx0 2>/dev/null || true)"
}
await_state() {
    j=0
    while [ "$j" -lt 125 ]; do
        result=$(cli status || true)
        if echo "$result" | grep -q "\"state\":\"$1\""; then return; fi
        if echo "$result" | grep -q '"state":"Failed"'; then break; fi
        j=$((j+1))
        sleep .08
    done
    if [ -e /run/terminal-result ]; then grep 'terminal_linux_test.go:' /run/terminal-result || true; fi
    echo "TVX_SYSTEMD_MISSING_$1"
    echo "$result"
    exit 1
}
policy() {
    printf '{"Version":2,"UID":1000,"SSH":"%s","Policy":{"Endpoint":"192.0.2.2:%s","Carrier":"tcp","MTU":%s,"Include":%s,"Confirmation":%s},"Activation":{"Protocol":"%s","SNI":"peer.test","IPv4":"198.18.1.10:18443","IPv6":"[2001:db8:1::10]:18443"}}' \
        "$SSH_CONNECTION" "$upstream" "$1" "$routes" "$2" "$proto" >/etc/tunvexa-network/policy.json
}
review() {
    cli connect "$id" --mode tunnel --daemon --dry-run
}
start_tunnel() {
    cli connect "$id" --mode tunnel --daemon --plan "$plan" --yes --auto-reconnect
}
launch() {
    result=$(start_tunnel) || { echo "$result"; exit 1; }
    echo "$result" | grep -q '"state":"Validating"'
}
worker_pid() {
    for pid in $(cat /proc/"$daemon"/task/*/children); do
        if [ "$(readlink /proc/"$pid"/exe)" = "$app-core" ]; then echo "$pid"; fi
    done
}
lose_primary_login() {
    echo TVX_SYSTEMD_SSH_LOSS
    old=$SSH_CONNECTION
    # Even a live second authenticated stream cannot replace the primary.
    kill -9 "$primary"
    code=0
    wait "$primary" || code=$?
    test "$code" = 137
    await_state Failed
    test -z "$(worker_pid)"
    safe
    if review >/dev/null; then exit 1; fi
    echo secondary-survived >&4
    exec 4>&-
    wait "$secondary"
    grep -qx secondary-survived /run/terminal-login
    primary_login replacement
    test "$SSH_CONNECTION" != "$old"
    if review >/dev/null; then exit 1; fi
    safe
    # Provision the new SSH tuple from the out-of-band guest console.
    policy 1400 0
    report=$(review)
    next=$(echo "$report" | sed -n 's/.*"plan_id":"\([0-9a-f]*\)".*/\1/p')
    test "${#next}" = 64
    test "$next" != "$plan"
    code=0
    start_tunnel >/dev/null || code=$?
    test "$code" = 7
    safe
    plan=$next
    echo "PASS lost primary SSH, automatic rollback, replacement login and stale plan refusal"
}
lose_both_processes() {
    echo TVX_SYSTEMD_DUAL_LOSS
    plan=$(review | sed -n 's/.*"plan_id":"\([0-9a-f]*\)".*/\1/p')
    launch
    await_state Verifying
    heartbeat dual-loss
    (echo dual-relogin; sleep 4) | login >/run/dual-login &
    await_state Connected
    grep -qx dual-relogin /run/dual-login
    as_user /lab/network.test -test.run='^TestServiceTransfer$'
    helper=$(systemctl show --value -p MainPID 'tunvexa-network@*.service' | awk '$1>1 {print $1}')
    test "$helper" -gt 1
    victim=$(worker_pid)
    test "$victim" -gt 1
    # Freeze the daemon before killing the helper. Neither may clean up.
    kill -STOP "$daemon"
    j=0
    until grep -q '^State:[[:space:]]*T' /proc/"$daemon"/status; do
        j=$((j+1))
        test "$j" -lt 50
        sleep .05
    done
    kill -9 "$helper" "$daemon"
    code=0
    wait "$daemon" || code=$?
    test "$code" = 137
    j=0
    while test -e /proc/"$victim" || ns /usr/bin/ip link show dev tvx0 >/dev/null 2>&1; do
        j=$((j+1))
        test "$j" -lt 100
        sleep .05
    done
    test -s "$state/network.json"
    ns /usr/sbin/nft list tables | grep -q tvx_
    other_account blocked
    heartbeat retained-dual
    test "$(echo after-dual-loss | login)" = after-dual-loss
    recover | grep -q 'Recovered the service-owned network lease'
    safe
    recover | grep -q 'No network recovery journal'
    safe
    other_account open
    heartbeat recovered-dual
    echo "PASS daemon and guard SIGKILL, worker exit, retained protection, SSH and idempotent recovery"
}
# Include waited-for tool processes in the helper cost. The three
# executables have fixed names without whitespace in /proc/PID/stat.
ticks() { awk '{print $14+$15+$16+$17}' /proc/"$1"/stat; }
seconds() { awk '{print $1}' /proc/uptime; }
measure() {
    rss=$(awk '/^VmRSS:/ {print $2*1024}' /proc/"$2"/status)
    test "$rss" -gt 0
    now=$(ticks "$2")
    awk -v kind="$1" -v profile="$proto" -v begin="$started" -v end="$ended" -v size="$rss" -v delta="$((now-$3))" -v hz="$hz" '
        BEGIN {
            if (end-begin < 10 || delta < 0 || hz <= 0) exit 1
            printf "PASS measured tunnel %s %s seconds=%.2f rss=%d cpu=%.3f%%\n",profile,kind,end-begin,size,100*delta/hz/(end-begin)
        }'
}
measure_renewal() {
    helper=$(systemctl show --value -p MainPID 'tunvexa-network@*.service' | awk '$1>1 {print $1}')
    test "$helper" -gt 1
    test "$(readlink /proc/"$helper"/exe)" = /usr/libexec/tunvexa-helper
    hz=$(/usr/bin/getconf CLK_TCK)
    sample=$(cli status | sed -n 's/.*"verified_at":"\([^"]*\)".*/\1/p')
    test -n "$sample"
    started=$(seconds)
    first=$(ticks "$daemon")
    second=$(ticks "$helper")
    third=$(ticks "$new")
    sleep 11
    ended=$(seconds)
    measure daemon "$daemon" "$first"
    measure helper "$helper" "$second"
    measure worker "$new" "$third"
    test "$(worker_pid)" = "$new"
    renewed=$(cli status | sed -n 's/.*"verified_at":"\([^"]*\)".*/\1/p')
    test -n "$renewed"
    test "$sample" != "$renewed"
    cli status | grep -q '"state":"Connected"'
}
extra_tunnels() {
    # Reuse the unprivileged user daemon and the first SSH connection.
    # Each new lease requires an independent review and another login.
    while read -r label port carrier activation; do
        echo "TVX_SYSTEMD_EXTRA_$label"
        cli profiles edit "$id" --stdin --yes </root/"$label" >/dev/null
        printf '{"Version":2,"UID":1000,"SSH":"%s","Policy":{"Endpoint":"192.0.2.2:%s","Carrier":"%s","MTU":1400,"Include":null,"Confirmation":0},"Activation":%s}' \
            "$SSH_CONNECTION" "$port" "$carrier" "$activation" >/etc/tunvexa-network/policy.json
        report=$(review) || { echo "$report"; exit 1; }
        echo "$report" | grep -Fq "carrier $carrier."
        plan=$(echo "$report" | sed -n 's/.*"plan_id":"\([0-9a-f]*\)".*/\1/p')
        test "${#plan}" = 64
        safe
        launch
        await_state Verifying
        heartbeat "active-$label"
        (echo "second-$label"; sleep 3) | login >"/run/second-$label" &
        await_state Connected
        grep -qx "second-$label" "/run/second-$label"
        as_user /lab/network.test -test.run='^TestServiceTransfer$'
        pid=$(worker_pid)
        test "$pid" -gt 1
        kill -9 "$pid"
        await_state Reconnecting
        heartbeat "retry-$label"
        await_state Connected
        new=$(worker_pid)
        test "$new" -gt 1 && test "$new" != "$pid"
        as_user /lab/network.test -test.run='^TestServiceTransfer$'
        cli disconnect | grep -q '"state":"Disconnecting"'
        await_state Disconnected
        safe
        heartbeat "restored-$label"
        echo "PASS approved tunnel $label"
    done </root/cases
}
for proto in vless vmess; do
    echo "TVX_SYSTEMD_PREPARE_$proto"
    vault=/home/lab/"$proto"
    routes=null
    upstream=14443
    if [ "$proto" = vmess ]; then
        upstream=14444
        vault=$HOME/.local/share/tunvexa
        # The installed unit is byte-identical. Isolate the guest user manager
        # itself so all its children use the same network as the watchdog.
        mkdir -p /run/systemd/system/user@1000.service.d
        printf '[Service]\nNetworkNamespacePath=/proc/%s/ns/net\nSupplementaryGroups=tunvexa-control\n' "$holder" >/run/systemd/system/user@1000.service.d/lab.conf
        systemctl daemon-reload
        systemctl restart user@1000.service
        routes='["198.18.1.0/24","2001:db8:1::/64"]'
    fi
    kill -0 "$origin"
    kill -0 "$remote"
    cli profiles import --stdin </root/"$proto" >/dev/null
    id=$(cli profiles list | sed -n 's/.*"id":"\([a-zA-Z0-9]*\)".*/\1/p')
    test -n "$id"
    if [ "$proto" = vmess ]; then
        echo TVX_SYSTEMD_TUN_UNIT
        as_user "$app" service start --user --yes --json
        daemon=$(as_user systemctl --user show -p MainPID --value tunvexad.service)
        test "$daemon" -gt 1
        test "$(readlink /proc/"$daemon"/ns/net)" = "$(readlink /proc/"$holder"/ns/net)"
        grep -q '^CapEff:[[:space:]]*0000000000000000$' /proc/"$daemon"/status
        grep -q 'tunvexad.service' /proc/"$daemon"/cgroup
    else
        /usr/bin/nsenter -t "$holder" -n /usr/bin/setpriv --reuid=1000 --regid=1000 --groups="$controlgid" --no-new-privs \
            "$app" daemon run --data-dir "$vault" &
        daemon=$!
    fi
    await_state Disconnected
    policy 1400 0
    if [ "$proto" = vless ]; then
        # The shipped recovery-only unit must reject even a v2 policy.
        if review >/dev/null; then exit 1; fi
        safe
        printf 'ExecStart=\nExecStart=/usr/libexec/tunvexa-helper --approved-tunnel\n' >>/run/systemd/system/tunvexa-network@.service.d/lab.conf
        systemctl daemon-reload
    fi
    echo TVX_SYSTEMD_REVIEW
    report=$(review) || { echo "$report"; exit 1; }
    if echo "$report" | grep -Eq '192\.0\.2\.|198\.18\.|peer\.test|2001:db8'; then exit 1; fi
    plan=$(echo "$report" | sed -n 's/.*"plan_id":"\([0-9a-f]*\)".*/\1/p')
    test "${#plan}" = 64
    safe
    policy 1380 0
    code=0
    start_tunnel >/dev/null || code=$?
    test "$code" = 7
    safe
    policy 1400 0
    printf 'nameserver 198.18.0.54\n' >/etc/resolv.conf
    code=0
    start_tunnel >/dev/null || code=$?
    test "$code" = 7
    printf 'nameserver 198.18.0.53\n' >/etc/resolv.conf
    safe
    if [ "$proto" = vless ]; then
        cli profiles edit "$id" --stdin --yes </root/rotated >/dev/null
        code=0
        start_tunnel >/dev/null || code=$?
        test "$code" = 7
        safe
        cli profiles edit "$id" --stdin --yes </root/vless >/dev/null
        echo "PASS rejected credential rotation after review without network changes"
        policy 1400 3000000000
        plan=$(review | sed -n 's/.*"plan_id":"\([0-9a-f]*\)".*/\1/p')
        launch
        await_state Verifying
        heartbeat no-second-login
        await_state Failed
        safe
        echo "PASS withheld fresh login, short confirmation timeout and automatic rollback"
        policy 1400 0
        plan=$(review | sed -n 's/.*"plan_id":"\([0-9a-f]*\)".*/\1/p')
    fi
    other_account open
    echo "TVX_SYSTEMD_LAUNCH_$proto"
    launch
    await_state Verifying
    heartbeat "active-$proto"
    sleep .25
    cli status | grep -q '"state":"Verifying"'
    # Hold a fresh authenticated login open for the service observation.
    (echo "second-$proto"; sleep 4) | login >"/run/second-$proto" &
    await_state Connected
    grep -qx "second-$proto" "/run/second-$proto"
    cli status | grep -q '"tunnel_interface":"tvx0"'
    other_account blocked
    verified=$(cli status | sed -n 's/.*"verified_at":"\([^"]*\)".*/\1/p')
    test -n "$verified"
    as_user /lab/network.test -test.run='^TestServiceTransfer$'
    sleep 1.2
    counters=$(cli status)
    echo "$counters" | grep -Fq "\"verified_at\":\"$verified\""
    for direction in upload download; do
        bytes=$(echo "$counters" | sed -n "s/.*\"${direction}_bytes\":\([0-9]*\).*/\1/p")
        test "$bytes" -ge 65536
    done
    code=0
    as_user "$app" --data-dir "$vault" exec -- /bin/true || code=$?
    test "$code" = 5
    pid=$(worker_pid)
    test "$pid" -gt 1
    kill -9 "$pid"
    await_state Reconnecting
    heartbeat "retry-$proto"
    await_state Connected
    new=$(worker_pid)
    test "$new" -gt 1 && test "$new" != "$pid"
    as_user /lab/network.test -test.run='^TestServiceTransfer$'
    heartbeat "after-$proto"
    measure_renewal
    echo "PASS managed $proto TLS, fresh SSH, dual-stack HTTPS and UDP before and after worker SIGKILL"
    if [ "$proto" = vless ]; then
        cli disconnect | grep -q '"state":"Disconnecting"'
        await_state Disconnected
        safe
        echo TVX_SYSTEMD_PTY
        plan=$(review | sed -n 's/.*"plan_id":"\([0-9a-f]*\)".*/\1/p')
        test "${#plan}" = 64
        as_user /lab/network.test -test.run='^TestServiceTerminal$' >/run/terminal-result 2>&1 &
        terminal=$!
        await_state Verifying
        heartbeat terminal-primary
        mkfifo /run/secondary-stream
        login </run/secondary-stream >/run/terminal-login &
        secondary=$!
        exec 4>/run/secondary-stream
        echo terminal-second >&4
        await_state Connected
        grep -qx terminal-second /run/terminal-login
        if ! wait "$terminal"; then
            grep 'terminal_linux_test.go:' /run/terminal-result || true
            exit 1
        fi
        grep -qx PASS /run/terminal-result
        cli status | grep -q '"state":"Connected"'
        as_user /lab/network.test -test.run='^TestServiceTransfer$'
        echo "PASS installed terminal review, cancel, activation and tunnel transfer after UI SIGKILL"
        lose_primary_login
        launch
        await_state Verifying
        heartbeat guard-loss
        (echo guard-relogin; sleep 4) | login >/run/extra &
        await_state Connected
        helper=$(systemctl show --value -p MainPID 'tunvexa-network@*.service' | awk '$1>1 {print $1}')
        test "$helper" -gt 1
        kill -9 "$helper"
        await_state Failed
        test -s "$state/network.json"
        ns /usr/sbin/nft list tables | grep -q tvx_
        test -z "$(worker_pid)"
        heartbeat retained
        recover | grep -q 'Recovered the service-owned network lease'
        safe
        echo "PASS watchdog SIGKILL, worker reaped, protection retained, authorized CLI recovery"
        other_account open
        echo "PASS owner-only peer access full"
        extra_tunnels
        cli profiles edit "$id" --stdin --yes </root/vless >/dev/null
        policy 1400 0
        lose_both_processes
    else
        kill -9 "$daemon"
        j=0
        while [ -e "$state/network.json" ] && [ "$j" -lt 80 ]; do sleep .1; j=$((j+1)); done
        safe
        j=0
        while [ "$j" -lt 110 ]; do
            current=$(as_user systemctl --user show -p MainPID --value tunvexad.service)
            if [ "$current" -gt 1 ] && [ "$current" != "$daemon" ] &&
                cli status | grep -q '"daemon":true.*"state":"Disconnected"'; then break; fi
            sleep .1
            j=$((j+1))
        done
        test "$j" -lt 110
        safe
        other_account open
        echo "PASS owner-only peer access split"
        heartbeat restarted-idle
        as_user "$app" service stop --user --yes --json
        rm /run/systemd/system/user@1000.service.d/lab.conf
        systemctl daemon-reload
        systemctl restart user@1000.service
        echo "PASS installed user unit supervised split tunnel and restarted idle after SIGKILL"
    fi
    heartbeat "reverted-$proto"
done
kill "$remote" "$origin"
as_user /lab/tunvexa uninstall --user --yes >/dev/null
echo "PASS managed tunnel rollback on explicit stop and daemon SIGKILL"
