#!/bin/sh
# Fetch only the reviewed release. appimage.py checks pins and signatures again.
set -eu
umask 077
dir=${1:?Supply a new private input directory}
mkdir -m 700 "$dir"
cd "$dir"
base=https://github.com/AppImage/type2-runtime/releases/download/20251108
fetch() {
    curl --proto '=https' --proto-redir '=https' --fail --location --silent --show-error \
        --retry 3 --max-time 90 --max-filesize 1048576 --output "$2" "$1"
}
for file in runtime-x86_64 runtime-x86_64.sig runtime-aarch64 runtime-aarch64.sig signing-pubkey.asc; do
    fetch "$base/$file" "$file"
done
fetch https://raw.githubusercontent.com/AppImage/type2-runtime/dd6cebedcbddde9c82f89b011e8e1d40b6e43868/LICENSE repo-LICENSE
sha256sum --check <<'SUMS'
de8262d60b5f82bcff11b77598aedef86d2c375fc246d6a675f6cac68b6dfda7  runtime-x86_64.sig
512946512baf245b3304e974ca4f4c19bcdbee3a73dc6e3bfae642b92f7e2c6f  runtime-aarch64.sig
SUMS
