#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOTOOLCHAIN=go1.27.5 GOWORK=off
go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" \
    -o "${1:?Provide an absolute output path}" github.com/xtls/xray-core/main
go mod verify
