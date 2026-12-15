#!/bin/sh
set -eu
umask 077
export CGO_ENABLED=0 GOTOOLCHAIN=go1.27.5
out=${1:?Specify a private output directory}
mkdir -p "$out"
out=$(cd "$out" && pwd)
for platform in linux windows darwin; do
 for cpu in amd64 arm64; do
  suffix=""
  if [ "$platform" = windows ]; then suffix=.exe; fi
  export GOOS="$platform" GOARCH="$cpu"
  dir="$out/$platform-$cpu"
  mkdir -p "$dir"
  go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" -o "$dir/tunvexa$suffix" ./cmd/tunvexa
  sh tools/core/build.sh "$dir/tunvexa-core$suffix"
  wc -c "$dir/tunvexa$suffix" "$dir/tunvexa-core$suffix"
  bytes=$(cat "$dir/tunvexa$suffix" "$dir/tunvexa-core$suffix" | wc -c)
  if [ "$bytes" -gt 50000000 ]; then
   echo "Base executables exceed the 50 MB limit." >&2
   exit 1
  fi
 done
done
