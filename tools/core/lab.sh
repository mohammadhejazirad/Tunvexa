#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOTOOLCHAIN=go1.27.5
if [ "${TVX_STOCK_PEER:-0}" != 1 ]; then
  exec python3 lab-peer.py "${1:?Provide an absolute output path}"
fi
go build -mod=readonly -trimpath -buildvcs=false -tags with_quic,with_utls \
  -ldflags "-s -w -X github.com/sagernet/sing-box/constant.Version=1.14.9" \
  -o "${1:?Provide an absolute output path}" github.com/sagernet/sing-box/cmd/sing-box
