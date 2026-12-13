#!/usr/bin/env bash
# 用覆盖面板全部配置项的模板校验核心
# 用法: ./build/check.sh <sing-box 路径>
set -euo pipefail

BIN=$1
ROOT=$(cd "$(dirname "$0")" && pwd)
DIR=$(mktemp -d)
trap 'rm -rf "$DIR"' EXIT

# 证书和密钥现场生成，不进仓库
"$BIN" generate tls-keypair example.com > "$DIR/pair.pem"
sed -n '/BEGIN PRIVATE KEY/,/END PRIVATE KEY/p' "$DIR/pair.pem" > "$DIR/key.pem"
sed -n '/BEGIN CERTIFICATE/,/END CERTIFICATE/p' "$DIR/pair.pem" > "$DIR/cert.pem"
ECH_KEY=$("$BIN" generate ech-keypair example.com | sed -n '/BEGIN ECH KEYS/,/END ECH KEYS/p' | awk '{ printf "%s\"%s\"", sep, $0; sep = "," }')
REALITY_KEY=$("$BIN" generate reality-keypair | awk '/PrivateKey/ { print $2 }')
WG_KEY=$("$BIN" generate wg-keypair | awk '/PrivateKey/ { print $2 }')
WG_PEER=$("$BIN" generate wg-keypair | awk '/PublicKey/ { print $2 }')

sed -e "s|__DIR__|$DIR|g" \
    -e "s|\"__ECH_KEY__\"|$ECH_KEY|" \
    -e "s|__REALITY_KEY__|$REALITY_KEY|" \
    -e "s|__WG_KEY__|$WG_KEY|" \
    -e "s|__WG_PEER__|$WG_PEER|" \
    "$ROOT/template.json" > "$DIR/config.json"

"$BIN" check --disable-color -c "$DIR/config.json"
echo ">>> 校验通过"
