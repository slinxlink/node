#!/bin/bash

set -e

CUR_DIR=$(pwd)

RED='\033[0;31m'
PINK='\033[38;2;240;128;128m'
PLAIN='\033[0m'

step() {
    echo ""
    echo -e "${PINK}>>> $1${PLAIN}"
    echo -e "${PINK}————————————————————————————————————————${PLAIN}"
}

# 检查 root
if [[ $EUID -ne 0 ]]; then
    echo -e "${RED}请以 root 用户运行此脚本${PLAIN}"
    exit 1
fi

# 检测系统环境
if [[ ! -d /run/systemd/system ]]; then
    echo -e "${RED}需要使用 systemd 的系统${PLAIN}"
    exit 1
fi
GLIBC=$(getconf GNU_LIBC_VERSION 2>/dev/null | awk '{print $2}')
if [[ -z "$GLIBC" || "$(printf '%s\n' 2.31 "$GLIBC" | sort -V | head -1)" != "2.31" ]]; then
    echo -e "${RED}系统 glibc 版本过低（当前: ${GLIBC:-未知}，需要 2.31 及以上）${PLAIN}"
    echo -e "${RED}支持 Debian 11、Ubuntu 20.04、RHEL 系 9、Fedora 32 及以上版本${PLAIN}"
    exit 1
fi
[[ -f /etc/os-release ]] && . /etc/os-release

# 检测包管理器
if command -v apt &>/dev/null; then
    PKG="apt"
elif command -v dnf &>/dev/null; then
    PKG="dnf"
elif command -v yum &>/dev/null; then
    PKG="yum"
else
    echo -e "${RED}不支持的包管理器${PLAIN}"
    exit 1
fi

case $PKG in
    apt)
        CHRONY_SERVICE="chrony"
        DEPS=("curl:curl" "wget:wget" "chronyd:chrony" "mtr:mtr-tiny" "gunzip:gzip" "nft:nftables" "pkill:procps")
        ;;
    *)
        CHRONY_SERVICE="chronyd"
        DEPS=("curl:curl" "wget:wget" "chronyd:chrony" "mtr:mtr" "gunzip:gzip" "nft:nftables" "pkill:procps-ng")
        ;;
esac

# 已停止维护的系统，软件源迁到了归档站
use_archive() {
    case $ID in
        debian)
            step "切换 Debian 软件源到归档站"
            for file in /etc/apt/sources.list /etc/apt/sources.list.d/*.list; do
                [[ -f $file ]] || continue
                cp -n "$file" "$file.bak"
                sed -i -E \
                    -e 's#https?://(deb|security|ftp[a-z.]*)\.debian\.org/debian-security#http://archive.debian.org/debian-security#g' \
                    -e 's#https?://[a-z0-9.-]*debian\.org/debian/?( )#http://archive.debian.org/debian\1#g' \
                    -e '/bullseye(-updates|-backports)/d' \
                    "$file"
            done
            echo 'Acquire::Check-Valid-Until "false";' > /etc/apt/apt.conf.d/99slinx-archive
            ;;
        fedora)
            step "切换 Fedora 软件源到归档站"
            local archive="https://archives.fedoraproject.org/pub/archive/fedora/linux"
            for file in /etc/yum.repos.d/fedora.repo /etc/yum.repos.d/fedora-updates.repo; do
                [[ -f $file ]] || continue
                cp -n "$file" "$file.bak"
                sed -i -E \
                    -e 's|^metalink=|#metalink=|' \
                    -e "s|^#?baseurl=.*/pub/fedora/linux/releases/.*|baseurl=$archive/releases/\$releasever/Everything/\$basearch/os/|" \
                    -e "s|^#?baseurl=.*/pub/fedora/linux/updates/.*|baseurl=$archive/updates/\$releasever/Everything/\$basearch/|" \
                    "$file"
            done
            $PKG clean all
            ;;
    esac
}

step "更新软件源"
case $PKG in
    apt)
        export DEBIAN_FRONTEND=noninteractive
        if [[ $ID == "debian" && $VERSION_CODENAME == "bullseye" ]]; then
            use_archive
        fi
        apt update -y || echo -e "${RED}更新软件源失败，继续安装${PLAIN}"
        ;;
    *)
        if ! $PKG makecache -y; then
            use_archive
            $PKG makecache -y || echo -e "${RED}更新软件源失败，继续安装${PLAIN}"
        fi
        ;;
esac

has_cmd() {
    command -v "$1" &>/dev/null || [[ -x /usr/sbin/$1 || -x /sbin/$1 ]]
}

step "安装依赖"
INSTALL=()
for dep in "${DEPS[@]}"; do
    has_cmd "${dep%%:*}" || INSTALL+=("${dep##*:}")
done
if [[ ${#INSTALL[@]} -gt 0 ]]; then
    echo -e "${PINK}需要安装: ${INSTALL[*]}${PLAIN}"
    $PKG install -y "${INSTALL[@]}" || echo -e "${RED}部分依赖安装失败，检查中${PLAIN}"
fi

MISSING=""
for dep in "${DEPS[@]}"; do
    has_cmd "${dep%%:*}" || MISSING="$MISSING ${dep##*:}"
done
if [[ -n "$MISSING" ]]; then
    echo -e "${RED}缺少依赖:${MISSING}${PLAIN}"
    exit 1
fi

step "设置系统时间同步"
timedatectl set-timezone Asia/Shanghai
systemctl enable $CHRONY_SERVICE
systemctl restart $CHRONY_SERVICE

step "检测 CPU 架构"
ARCH=$(uname -m)
if [[ $ARCH == "x86_64" ]]; then
    SLINX_ARCH="amd64"
elif [[ $ARCH == "aarch64" ]]; then
    SLINX_ARCH="arm64"
else
    echo -e "${RED}不支持的 CPU 架构: $ARCH${PLAIN}"
    exit 1
fi

step "检测最新版本"
RELEASE=$(curl -s "https://api.github.com/repos/slinxlink/node/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
if [[ -z "$RELEASE" ]]; then
    echo -e "${RED}获取版本号失败${PLAIN}"
    exit 1
fi
echo -e "${PINK}最新版本: ${RELEASE}${PLAIN}"

step "检测最新 sing-box 核心版本"
CORE_VERSION=$(curl -s "https://api.github.com/repos/slinxlink/node/git/matching-refs/tags/sing-box-" | grep -o '"refs/tags/sing-box-[0-9.]*"' | grep -o '[0-9][0-9.]*' | sort -V | tail -1)
if [[ -z "$CORE_VERSION" ]]; then
    echo -e "${RED}获取 sing-box 版本号失败${PLAIN}"
    exit 1
fi
echo -e "${PINK}sing-box 版本: ${CORE_VERSION}${PLAIN}"

step "创建目录"
SLINX_DIR="/etc/slinx"
BIN_DIR="$SLINX_DIR/bin"
DATA_DIR="$SLINX_DIR/data"
CERT_DIR="$SLINX_DIR/cert"
mkdir -p $BIN_DIR $DATA_DIR $CERT_DIR

step "下载 slinx"
systemctl stop slinx.service 2>/dev/null || true
SLINX_URL="https://github.com/slinxlink/node/releases/download/${RELEASE}/slinx_linux_${SLINX_ARCH}"
curl -fLo $SLINX_DIR/slinx $SLINX_URL
chmod +x $SLINX_DIR/slinx

step "下载 sing-box"
SINGBOX_URL="https://github.com/slinxlink/node/releases/download/sing-box-${CORE_VERSION}/sing-box_linux_${SLINX_ARCH}.gz"
curl -fLo /tmp/sing-box.gz $SINGBOX_URL
gunzip /tmp/sing-box.gz
mv /tmp/sing-box $BIN_DIR/sing-box
chmod +x $BIN_DIR/sing-box

step "创建 systemd 服务"
cat <<EOF > /etc/systemd/system/slinx.service
[Unit]
Description=SLINX Service
After=network.target nss-lookup.target
Wants=network.target

[Service]
User=root
Group=root
Type=simple
LimitNOFILE=999999
WorkingDirectory=$SLINX_DIR
ExecStart=$SLINX_DIR/slinx
Restart=on-failure
RestartSec=5
StartLimitInterval=100s
StartLimitBurst=3

[Install]
WantedBy=multi-user.target
EOF

step "启动服务"
systemctl daemon-reload
systemctl enable slinx.service
systemctl start slinx.service

step "注册管理命令"
cat <<EOF > /usr/local/bin/slinx
#!/bin/bash
/etc/slinx/slinx cli
EOF
chmod +x /usr/local/bin/slinx

echo ""
echo -e "${PINK}>>> 安装完成${PLAIN}"
echo -e "${PINK}————————————————————————————————————————${PLAIN}"
echo -e "${PINK}管理脚本命令: slinx${PLAIN}"
echo ""
sleep 2
slinx
