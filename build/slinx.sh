#!/usr/bin/env bash
# 构建前端，再在 Debian 11 容器里编译面板到 dist/（需要 Node 和 Docker）
# 用法: ./build/slinx.sh [版本号]
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

VERSION=${1:-$(git describe --tags --match 'v*' 2>/dev/null || echo dev)}

echo ">>> 构建前端"
(
    cd web
    [[ -d node_modules ]] || npm ci
    npm run build
)

echo ">>> 准备编译环境"
docker build -t slinx-builder build

mkdir -p dist "$HOME/go/pkg/mod" "$HOME/.cache/go-build"

for arch in amd64 arm64; do
    cc=x86_64-linux-gnu-gcc
    [[ $arch == arm64 ]] && cc=aarch64-linux-gnu-gcc
    out=dist/slinx_linux_$arch

    echo ">>> 编译 slinx $VERSION $arch"
    docker run --rm \
        -v "$ROOT:/app" \
        -v "$HOME/go/pkg/mod:/root/go/pkg/mod" \
        -v "$HOME/.cache/go-build:/root/.cache/go-build" \
        -e GOOS=linux -e GOARCH=$arch -e CGO_ENABLED=1 -e CC=$cc \
        slinx-builder sh -c "rm -f $out && go build -buildvcs=false -ldflags='-s -w -X main.Version=$VERSION' -o $out . && upx $out"
done
