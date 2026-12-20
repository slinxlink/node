package common

import (
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/slinxlink/node/internal/database"
)

type Node struct {
	Protocol string
	Port     int

	Network string
	Path    string
	WsHost  string

	Security    string
	ServerName  string
	CertDomain  string
	Fingerprint string
	Flow        string

	ObfsType     string
	ObfsPassword string
	Congestion   string
	Masquerade   string
	Interval     int

	RealityServer     string
	RealityServerPort int
	ShortID           string
	PrivateKey        string
	PublicKey         string
}

func Missing(name string) error {
	return fmt.Errorf("缺少必要参数 %s", name)
}

func buildInbound(n Node) (database.Inbound, error) {
	ib := database.Inbound{
		Enable:   true,
		Protocol: n.Protocol,
		Port:     n.Port,

		Transport: "raw",
		WsPath:    "/",

		UDPTimeout:        60,
		MasqueradeType:    "default",
		MasqueradeCode:    200,
		ObfsMinPacketSize: 512,
		ObfsMaxPacketSize: 1200,

		TuicCongestionControl: "bbr",
		TuicAuthTimeout:       3,
		TuicHeartbeat:         10,
		TuicUDPRelayMode:      "native",

		HopPort:     "10000-11000",
		HopInterval: "5-10",

		AnyTLSIdleSessionCheckInterval: 30,
		AnyTLSIdleSessionTimeout:       30,
		AnyTLSMinIdleSession:           1,

		TLSType:       "none",
		ALPN:          "h2,http/1.1",
		TLSMinVersion: "1.2",
		TLSMaxVersion: "1.3",
		UTLS:          "chrome",

		RealityServerPort: 443,
	}

	// ── 1. 协议和端口 ────────────────────────────────────────────────────
	if !slices.Contains([]string{"vless", "vmess", "trojan", "hysteria", "tuic", "anytls"}, n.Protocol) {
		return ib, fmt.Errorf("节点的协议 %s 本程序暂不支持", n.Protocol)
	}
	if n.Port <= 0 || n.Port > 65535 {
		return ib, Missing("端口")
	}

	// ── 2. 传输方式 ──────────────────────────────────────────────────────
	if n.Protocol == "vless" || n.Protocol == "vmess" || n.Protocol == "trojan" {
		switch n.Network {
		case "", "tcp", "raw":
		case "ws":
			if n.Path == "" {
				return ib, Missing("path")
			}
			ib.Transport = "websocket"
			ib.WsPath = n.Path
			ib.WsHost = n.WsHost
		default:
			return ib, fmt.Errorf("节点的传输方式 %s 本程序暂不支持", n.Network)
		}
	}

	// ── 3. 安全方式 ──────────────────────────────────────────────────────
	security := n.Security
	switch n.Protocol {
	case "hysteria", "tuic":
		security = "tls"
	case "trojan", "anytls":
		if security != "reality" {
			security = "tls"
		}
	}
	if security == "" {
		security = "none"
	}

	ib.TLSType = security
	if n.Fingerprint != "" {
		ib.UTLS = n.Fingerprint
	}

	switch security {
	case "none":
	case "tls":
		ib.ServerName = n.ServerName
	case "reality":
		if n.ServerName == "" {
			return ib, Missing("server_name")
		}
		if n.PrivateKey == "" {
			return ib, Missing("private_key")
		}
		if n.ShortID == "" {
			return ib, Missing("short_id")
		}

		publicKey := n.PublicKey
		if publicKey == "" {
			key, err := publicKeyOf(n.PrivateKey)
			if err != nil {
				return ib, err
			}
			publicKey = key
		}

		shortIDs, _ := json.Marshal([]string{n.ShortID})
		ib.RealityServerName = n.ServerName
		ib.RealityServer = n.ServerName
		if n.RealityServer != "" {
			ib.RealityServer = n.RealityServer
		}
		if n.RealityServerPort > 0 {
			ib.RealityServerPort = n.RealityServerPort
		}
		ib.RealityShortIDs = string(shortIDs)
		ib.RealityPrivateKey = n.PrivateKey
		ib.RealityPublicKey = publicKey
	default:
		return ib, fmt.Errorf("节点的安全方式 %s 本程序暂不支持", security)
	}

	// ── 4. 各协议单独的项 ────────────────────────────────────────────────
	switch n.Protocol {
	case "vless":
		ib.Flow = n.Flow
	case "hysteria":
		ib.ALPN = "h3"
		if n.Masquerade != "" {
			ib.MasqueradeEnabled = true
			ib.MasqueradeType = "proxy"
			ib.MasqueradeURL = n.Masquerade
			ib.RewriteHost = true
		}

		if n.ObfsType != "" {
			if n.ObfsType != "salamander" && n.ObfsType != "gecko" {
				return ib, fmt.Errorf("节点的混淆方式 %s 本程序暂不支持", n.ObfsType)
			}
			if n.ObfsPassword == "" {
				return ib, Missing("obfs_password")
			}
			ib.ObfsType = n.ObfsType
			ib.ObfsPassword = n.ObfsPassword
		}
	case "tuic":
		ib.ALPN = "h3"
		if n.Congestion != "" {
			ib.TuicCongestionControl = n.Congestion
		}
	}

	return ib, nil
}

func publicKeyOf(privateKey string) (string, error) {
	invalid := errors.New("节点的 Reality 私钥格式错误")

	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(privateKey, "="))
	if err != nil {
		return "", invalid
	}
	key, err := ecdh.X25519().NewPrivateKey(raw)
	if err != nil {
		return "", invalid
	}

	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}
