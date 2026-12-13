#!/usr/bin/env bash
# 从上游拉取指定版本的 sing-box，编译面板用的核心到 dist/
# 用法: ./build/core.sh 1.14.9
set -euo pipefail

VERSION=${1:?用法: ./build/core.sh <sing-box 版本号>}
TAGS=with_v2ray_api,with_gvisor,with_quic,with_dhcp,with_wireguard,with_utls,with_clash_api

ROOT=$(cd "$(dirname "$0")/.." && pwd)
DIST=$ROOT/dist
SRC=$(mktemp -d)
trap 'rm -rf "$SRC"' EXIT

git clone --depth 1 --branch "v$VERSION" https://github.com/SagerNet/sing-box.git "$SRC"
mkdir -p "$DIST"
cd "$SRC"

# 上游自己的链接参数，各版本不一样
LDFLAGS="-X github.com/sagernet/sing-box/constant.Version=$VERSION -s -w"
if [[ -f release/LDFLAGS ]]; then
    LDFLAGS="$LDFLAGS $(cat release/LDFLAGS)"
fi

for arch in amd64 arm64; do
    out=$DIST/sing-box_linux_$arch
    echo ">>> 编译 sing-box $VERSION $arch"
    GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -trimpath -tags "$TAGS" -ldflags "$LDFLAGS" -o "$out" ./cmd/sing-box
    gzip -f "$out"
done
