#!/bin/sh
# Linux only. Run inside a private mount and network namespace. No session
# display, runtime directory, home, clipboard or network is shared.
set -eu
umask 077
exec unshare --map-current-user --keep-caps --mount --propagation private --net sh -ec '
binary=$1
tools=$2
mount -t tmpfs -o mode=1777 tmpfs /tmp
mount -t overlay overlay -o "lowerdir=$tools:/usr/bin" /usr/bin
exec setpriv --ambient-caps=-all --inh-caps=-all --no-new-privs env -i \
    HOME=/tmp/user PATH=/usr/bin:/bin LANG=C.UTF-8 sh -es "$binary"
' lab "$(realpath "$1")" "$(realpath "$2")" <<'SCRIPT'
umask 077
mkdir "$HOME"
cd "$HOME"
export DISPLAY=:197 XAUTHORITY="$HOME/auth"
touch auth
xauth add "$DISPLAY" . "$(openssl rand -hex 16)"
Xvfb "$DISPLAY" -screen 0 640x480x24 -auth "$XAUTHORITY" -nolisten tcp >server.log 2>&1 &
server=$!
trap 'kill "$server" 2>/dev/null || true; wait "$server" || true' EXIT
for i in $(seq 1 50); do
  if [ -S /tmp/.X11-unix/X197 ]; then break; fi
  sleep .05
done
test -S /tmp/.X11-unix/X197
python3 - "$1" <<'PY'
import json, os, secrets, subprocess as sp, sys
from pathlib import Path

def run(*args, code=0, headless=False):
    env = os.environ.copy()
    if headless:
        del env["DISPLAY"]
    res = sp.run([sys.argv[1], "--non-interactive", "--data-dir", os.getcwd()+"/vault",
                  "--passphrase-file", os.getcwd()+"/pass", "--json", *args],
                 capture_output=True, env=env, timeout=8)
    assert res.returncode == code and not res.stderr and secret not in res.stdout, (args[0],res.returncode)
    payload=json.loads(res.stdout)
    assert payload["ok"] == (code==0)
    if code:
        assert b"edge.example" not in res.stdout
    return payload.get("data")

secret = secrets.token_hex(16).encode()
Path("pass").write_text(secrets.token_hex(24))
uri = b"trojan://" + secret + b"@edge.example:443?sni=edge.example&alpn=h2#Lab"
clip = ["xclip", "-selection", "clipboard"]
sp.run(clip, input=uri, check=True, stderr=sp.DEVNULL)
run("import","--clipboard")
profile = run("profiles","list")[0]["id"]
run("profiles","copy-address",profile)
assert sp.check_output([*clip,"-o"]) == b"edge.example:443"
run("profiles","copy-share",profile,"--yes")
assert secret in sp.check_output([*clip,"-o"])
run("profiles","copy-address",profile,headless=True,code=3)
sp.run(clip, input=b"a"*(1048576+1), check=True, stderr=sp.DEVNULL)
run("import","--clipboard",code=2)
print("PASS isolated X11 import, address, share, no-display and oversize rejection")
PY
SCRIPT
