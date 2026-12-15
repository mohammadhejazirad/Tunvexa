#!/bin/sh
# Exercise the packaged user service only inside the disconnected test VM.
set -eu
grep -qw tvxlab=apk /proc/cmdline
test "$(id -u)" -ne 0
export HOME=/home/lab XDG_RUNTIME_DIR=/run/lab
mkdir -p "$HOME/.config/rc/runlevels/default" "$HOME/.config/rc/runlevels/boot" "$HOME/.config/rc/runlevels/shutdown"
openrc --user boot
rc-update --user add tunvexad default
openrc --user default

wait_idle() {
    i=0
    while [ "$i" -lt 100 ]; do
        current=$(pidof tunvexa || true)
        if [ -n "$current" ] && [ "$current" != "$1" ] &&
            [ "$(readlink "/proc/$current/exe")" = /usr/lib/tunvexa/tunvexa ] &&
            tunvexa service status --json | grep -q '"running":true'; then
            grep -q '^NoNewPrivs:[[:space:]]*1$' /proc/"$current"/status
            grep -q '^CapEff:[[:space:]]*0000000000000000$' /proc/"$current"/status
            grep -q "^Uid:[[:space:]]*$(id -u)[[:space:]]" /proc/"$current"/status
            grep -Eq '^Max core file size +0 +0 +bytes' /proc/"$current"/limits
            tunvexa status --json | grep -q '"state":"Disconnected"'
            return
        fi
        i=$((i+1))
        sleep .1
    done
    echo "Missing or unverified OpenRC user service"
    exit 1
}
wait_idle 0
echo "PASS OpenRC user runlevel, UID, caps, core limit and local IPC"
rc-service --user tunvexad status
kill -KILL "$current"
wait_idle "$current"
echo "PASS OpenRC restarted the daemon after SIGKILL"
rc-service --user tunvexad restart
wait_idle "$current"
rc-service --user tunvexad stop
test ! -e "$HOME/.local/share/tunvexa/foreground.sock"
rc-update --user del tunvexad default
test ! -e "$HOME/.config/rc/runlevels/default/tunvexad"
echo "PASS OpenRC manual restart, stop and disable"
