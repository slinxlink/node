package sub

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/slinxlink/node/internal/database"
)

func vless(uuid string, host string, inbound database.Inbound) string {
	port := strconv.Itoa(inbound.Port)

	params := url.Values{}
	params.Set("encryption", "none")

	switch inbound.Transport {
	case "websocket":
		params.Set("type", "ws")
		if inbound.WsPath != "" {
			params.Set("path", inbound.WsPath)
		}
		if inbound.WsHost != "" {
			params.Set("host", inbound.WsHost)
		}
	default:
		params.Set("type", "tcp")
	}

	switch inbound.TLSType {
	case "tls":
		params.Set("security", "tls")
		if inbound.ServerName != "" {
			params.Set("sni", inbound.ServerName)
		}
		if inbound.UTLS != "" {
			params.Set("fp", inbound.UTLS)
		}
		if inbound.ALPN != "" {
			params.Set("alpn", inbound.ALPN)
		}
		if inbound.Insecure {
			params.Set("insecure", "1")
		}
		if inbound.ECHEnabled && inbound.ECHConfig != "" {
			params.Set("ech", extractECHConfig(inbound.ECHConfig))
		}
	case "reality":
		params.Set("security", "reality")
		params.Set("sni", inbound.RealityServerName)
		var shortIDs []string
		if err := json.Unmarshal([]byte(inbound.RealityShortIDs), &shortIDs); err == nil && len(shortIDs) > 0 {
			params.Set("sid", shortIDs[0])
		}
		params.Set("pbk", inbound.RealityPublicKey)
		if inbound.UTLS != "" {
			params.Set("fp", inbound.UTLS)
		}
		if inbound.ALPN != "" {
			params.Set("alpn", inbound.ALPN)
		}
		if inbound.Flow != "" {
			params.Set("flow", inbound.Flow)
		}
	default:
		params.Set("security", "none")
	}

	name := url.PathEscape(inbound.Name)

	return "vless://" + uuid + "@" + host + ":" + port + "?" + params.Encode() + "#" + name
}

func vlessClash(uuid string, host string, inbound database.Inbound) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "  - name: %s\n", inbound.Name)
	fmt.Fprintf(&sb, "    type: vless\n")
	fmt.Fprintf(&sb, "    server: %s\n", host)
	fmt.Fprintf(&sb, "    port: %d\n", inbound.Port)
	fmt.Fprintf(&sb, "    uuid: %s\n", uuid)

	// transport
	switch inbound.Transport {
	case "websocket":
		fmt.Fprintf(&sb, "    network: ws\n")
		if inbound.WsPath != "" || inbound.WsHost != "" {
			fmt.Fprintf(&sb, "    ws-opts:\n")
			if inbound.WsPath != "" {
				fmt.Fprintf(&sb, "      path: %s\n", inbound.WsPath)
			}
			if inbound.WsHost != "" {
				fmt.Fprintf(&sb, "      headers:\n")
				fmt.Fprintf(&sb, "        Host: %s\n", inbound.WsHost)
			}
		}
	default:
		fmt.Fprintf(&sb, "    network: tcp\n")
	}

	// tls
	switch inbound.TLSType {
	case "tls":
		fmt.Fprintf(&sb, "    tls: true\n")
		if inbound.ServerName != "" {
			fmt.Fprintf(&sb, "    servername: %s\n", inbound.ServerName)
		}
		if inbound.UTLS != "" {
			fmt.Fprintf(&sb, "    client-fingerprint: %s\n", inbound.UTLS)
		}
		if inbound.Insecure {
			fmt.Fprintf(&sb, "    skip-cert-verify: true\n")
		}
	case "reality":
		fmt.Fprintf(&sb, "    tls: true\n")
		fmt.Fprintf(&sb, "    servername: %s\n", inbound.RealityServerName)
		if inbound.UTLS != "" {
			fmt.Fprintf(&sb, "    client-fingerprint: %s\n", inbound.UTLS)
		}
		if inbound.Flow != "" {
			fmt.Fprintf(&sb, "    flow: %s\n", inbound.Flow)
		}
		var shortIDs []string
		if err := json.Unmarshal([]byte(inbound.RealityShortIDs), &shortIDs); err == nil && len(shortIDs) > 0 {
			fmt.Fprintf(&sb, "    reality-opts:\n")
			fmt.Fprintf(&sb, "      public-key: %s\n", inbound.RealityPublicKey)
			fmt.Fprintf(&sb, "      short-id: %s\n", shortIDs[0])
		}
	}

	return sb.String()
}

func vlessSingBox(uuid string, host string, inbound database.Inbound) string {
	out := map[string]any{
		"type":        "vless",
		"tag":         "proxy",
		"server":      host,
		"server_port": inbound.Port,
		"uuid":        uuid,
		"network":     "tcp",
	}

	if inbound.Flow != "" {
		out["flow"] = inbound.Flow
	}

	if inbound.Transport == "websocket" {
		t := map[string]any{"type": "ws"}
		if inbound.WsPath != "" {
			t["path"] = inbound.WsPath
		}
		if inbound.WsHost != "" {
			t["headers"] = map[string]string{"Host": inbound.WsHost}
		}
		out["transport"] = t
	}

	switch inbound.TLSType {
	case "tls":
		tls := map[string]any{"enabled": true}
		if inbound.ServerName != "" {
			tls["server_name"] = inbound.ServerName
		}
		if inbound.UTLS != "" {
			tls["utls"] = map[string]any{"enabled": true, "fingerprint": inbound.UTLS}
		}
		if inbound.Insecure {
			tls["insecure"] = true
		}
		if inbound.ALPN != "" {
			tls["alpn"] = strings.Split(inbound.ALPN, ",")
		}
		if inbound.CipherSuites != "" {
			tls["cipher_suites"] = strings.Split(inbound.CipherSuites, ",")
		}
		if inbound.TLSMinVersion != "" {
			tls["min_version"] = inbound.TLSMinVersion
		}
		if inbound.TLSMaxVersion != "" {
			tls["max_version"] = inbound.TLSMaxVersion
		}
		if inbound.ECHEnabled && inbound.ECHConfig != "" {
			tls["ech"] = map[string]any{
				"enabled": true,
				"config":  strings.Split(inbound.ECHConfig, "\n"),
			}
		}
		out["tls"] = tls
	case "reality":
		var shortIDs []string
		json.Unmarshal([]byte(inbound.RealityShortIDs), &shortIDs)
		shortID := ""
		if len(shortIDs) > 0 {
			shortID = shortIDs[0]
		}
		out["tls"] = map[string]any{
			"enabled":     true,
			"server_name": inbound.RealityServerName,
			"utls": map[string]any{
				"enabled":     true,
				"fingerprint": inbound.UTLS,
			},
			"reality": map[string]any{
				"enabled":    true,
				"public_key": inbound.RealityPublicKey,
				"short_id":   shortID,
			},
		}
	}

	data, _ := json.MarshalIndent(out, "        ", "    ")
	return string(data)
}

// 参数按 Surge 手册 policies/vless:只支持 TCP、WebSocket,REALITY 只能配 TCP,Vision 要求 TCP 加 TLS 或 REALITY
func vlessSurge(uuid string, host string, inbound database.Inbound) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "%s = vless, %s, %d, username=%s", inbound.Name, host, inbound.Port, uuid)

	raw := inbound.Transport != "websocket"

	if !raw {
		sb.WriteString(", ws=true")
		if inbound.WsPath != "" {
			fmt.Fprintf(&sb, ", ws-path=%s", inbound.WsPath)
		}
		if inbound.WsHost != "" {
			fmt.Fprintf(&sb, ", ws-headers=Host:%s", inbound.WsHost)
		}
	}

	switch inbound.TLSType {
	case "tls":
		sb.WriteString(", tls=true")
		if inbound.ServerName != "" {
			fmt.Fprintf(&sb, ", sni=%s", inbound.ServerName)
		}
		// WebSocket 只能走 http/1.1,带上节点的 h2 会连不上,交给 Surge 默认
		if inbound.ALPN != "" && raw {
			fmt.Fprintf(&sb, ", alpn=\"%s\"", inbound.ALPN)
		}
		if inbound.Insecure {
			sb.WriteString(", skip-cert-verify=true")
		}
		sb.WriteString(surgeECH(inbound))
	case "reality":
		if !raw {
			return ""
		}
		fmt.Fprintf(&sb, ", sni=%s, reality-public-key=%s", inbound.RealityServerName, inbound.RealityPublicKey)
		var shortIDs []string
		if err := json.Unmarshal([]byte(inbound.RealityShortIDs), &shortIDs); err == nil && len(shortIDs) > 0 && shortIDs[0] != "" {
			fmt.Fprintf(&sb, ", reality-short-id=%s", shortIDs[0])
		}
	}

	secure := inbound.TLSType == "tls" || inbound.TLSType == "reality"

	if raw && secure {
		if strings.HasPrefix(inbound.Flow, "xtls-rprx-vision") {
			fmt.Fprintf(&sb, ", flow=%s", inbound.Flow)
		}
	}

	if secure {
		sb.WriteString(surgeFingerprint(inbound.UTLS))
	}

	sb.WriteString("\n")
	return sb.String()
}

// 按手册的对应关系换算;firefox、random 等 Surge 不模仿,不写,走默认 auto
func surgeFingerprint(utls string) string {
	switch utls {
	case "chrome", "edge", "android", "360", "qq":
		return ", client-fingerprint=chromium-155"
	case "safari", "ios":
		return ", client-fingerprint=apple-26"
	default:
		return ""
	}
}
