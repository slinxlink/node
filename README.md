<div align="center">
  <img src="web/src/asset/image/logo.webp" width="50" />
  <h1>SLINX node</h1>
  <p>基于 sing-box 核心的节点管理面板</p>

  [![Release](https://img.shields.io/github/v/release/slinxlink/node)](https://github.com/slinxlink/node/releases)
  [![Build](https://github.com/slinxlink/node/actions/workflows/release.yml/badge.svg)](https://github.com/slinxlink/node/actions/workflows/release.yml)
  [![Go Version](https://img.shields.io/github/go-mod/go-version/slinxlink/node.svg)](https://github.com/slinxlink/node)
  [![Downloads](https://img.shields.io/github/downloads/slinxlink/node/total.svg)](https://github.com/slinxlink/node/releases/latest)
  [![License](https://img.shields.io/badge/license-MIT-blue.svg?longCache=true)](LICENSE)
  [![Go Reference](https://pkg.go.dev/badge/github.com/slinxlink/node.svg)](https://pkg.go.dev/github.com/slinxlink/node)
  [![Lint](https://github.com/slinxlink/node/actions/workflows/lint.yml/badge.svg)](https://github.com/slinxlink/node/actions/workflows/lint.yml)
</div>

> [!IMPORTANT]
> 本项目仅供个人使用。请勿将其用于非法目的，也请勿在生产环境中使用。

## 安装

```bash
bash <(curl -sL https://raw.githubusercontent.com/slinxlink/node/main/install.sh)
```

安装完成后使用 `slinx` 命令管理面板。

## 简介

SLINX node 是一个基于 sing-box 核心的节点管理面板，提供完善的证书管理、机场面板对接、一键节点生成，支持多种订阅格式

## 功能

- 🚀 核心引擎 - 基于 sing-box，资源占用低，转发性能强
- 🧩 协议支持 - 涵盖主流 TCP 与 UDP 协议，支持完整的参数配置
- 📦 订阅格式 - 一条链接通吃主流客户端，内置精细分流规则并定时更新
- 📜 证书管理 - 多种申请方式灵活选择，到期自动续签
- 🔗 面板对接 - 支持多种机场面板一键接入，用户与流量自动同步
- 👥 用户管理 - 流量配额、到期时间、周期重置，逐人掌控
- 📊 实时监控 - 系统负载、流量走向、在线状态，一屏尽览
- 🌐 端点配置 - 一键接入 WARP，换 IP 与分流随心配置
- 🔍 节点检测 - IP 质量、连通性检测、回程线路，一查便知
- 🔄 版本更新 - 面板一键升级，核心版本自由切换

## 关于本项目

SLINX node 专为普通自建节点用户设计，化繁为简，让搭建节点不再是门槛。

整个使用流程极其简单：登录终端 → 粘贴安装脚本 → 打开面板 → 点击一键生成 → 复制订阅链接，即可上手使用。

本项目不追求功能堆砌，只做普通用户真正需要的功能。

## 截图

![Dashboard](doc/dashboard.png)
![Detection](doc/detect.png)
![Inbound](doc/inbound.png)

## 支持的平台

**操作系统：**

- Debian 11 及以上
- Ubuntu 20.04 及以上
- RHEL 系 9 及以上（RHEL、Rocky Linux、AlmaLinux、CentOS Stream、Oracle Linux）
- Fedora 32 及以上

需使用 systemd，且 glibc ≥ 2.31。

**架构：** `amd64` · `arm64`

## 协议

当前支持：VLESS、VMess、Hysteria2、Trojan、TUIC、AnyTLS、WireGuard（出站）

计划支持：Shadowsocks、ShadowTLS

## 订阅

当前支持：通用订阅、Clash、Surge、sing-box JSON

凡支持分流的订阅格式，均内置完整规则集，包含流媒体、AI、通讯、游戏等分组，规则集每周自动更新

计划支持：规则集自定义

## 证书

申请方式：DNS 验证、HTTP 验证、手动上传

证书机构：Let's Encrypt、ZeroSSL

DNS 服务商：Cloudflare、阿里云

## 机场对接

当前支持：SLINX、[SSPanel](https://github.com/Anankke/SSPanel-UIM)、[Xboard](https://github.com/cedar2025/Xboard)、[V2Board](https://github.com/wyx2685/v2board)

支持一键对接，入站自动生成，用户与流量自动同步

## 多语言支持

当前支持：简体中文

v3 版本计划支持：繁体中文、English、Русский、فارسی

## 社区

[![Telegram](https://img.shields.io/badge/Telegram-@SLINXlink-26A5E4?logo=telegram&logoColor=white)](https://t.me/slinxlink)

## 鸣谢

- [sing-box](https://github.com/SagerNet/sing-box) — 核心代理引擎
- [3x-ui](https://github.com/MHSanaei/3x-ui) — UI 界面设计借鉴
- [lmc999](https://github.com/lmc999/RegionRestrictionCheck) — 解锁检测脚本，已进行 Go 语言化改造
- [Loyalsoldier](https://github.com/Loyalsoldier/clash-rules) — Clash 规则集
- [ACL4SSR](https://github.com/ACL4SSR/ACL4SSR) — Clash 规则集
- [Claude](https://claude.ai) — AI 编程助手，本项目大量代码由 Claude 协助完成
- [Qure](https://github.com/Koolson/Qure) — 订阅策略组图标

## 友情链接

- [LINUX DO](https://linux.do)

## License

[MIT](LICENSE)