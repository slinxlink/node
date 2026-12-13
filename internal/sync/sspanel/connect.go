package sspanel

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/slinxlink/node/internal/sync/common"
)

var client = &http.Client{Timeout: 30 * time.Second}

func Config(r common.Request) (common.Node, error) {
	info, err := fetchNodeInfo(r)
	if err != nil {
		return common.Node{}, err
	}
	return toNode(info)
}

func fetchNodeInfo(r common.Request) (nodeInfo, error) {
	var info nodeInfo

	query := url.Values{}
	query.Set("key", r.Key)

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/mod_mu/nodes/%d/info?%s", r.Host, r.NodeID, query.Encode()), nil)
	if err != nil {
		return info, errors.New("面板地址不正确")
	}

	res, err := client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return info, fmt.Errorf("连不上面板: %w", err)
	}
	defer res.Body.Close()

	var body infoResponse
	decodeErr := json.NewDecoder(res.Body).Decode(&body)

	if res.StatusCode != http.StatusOK || (decodeErr == nil && body.Ret != 1) {
		return info, fmt.Errorf("面板返回 %d %s", res.StatusCode, body.Msg)
	}
	if decodeErr != nil {
		return info, fmt.Errorf("解析面板配置失败: %w", decodeErr)
	}

	if err := json.Unmarshal(body.Data, &info); err != nil {
		return info, fmt.Errorf("解析面板配置失败: %w", err)
	}
	return info, nil
}

func toNode(info nodeInfo) (common.Node, error) {
	var n common.Node
	var custom customConfig
	json.Unmarshal(info.CustomConfig, &custom)

	switch int(info.Sort) {
	case 11:
		n.Protocol = "vmess"
		if custom.EnableVless {
			n.Protocol = "vless"
		}
	case 14:
		n.Protocol = "trojan"
	case 15:
		n.Protocol = "hysteria"
	case 2:
		n.Protocol = "tuic"
	case 0, 1:
		return n, errors.New("节点的协议 Shadowsocks 本程序暂不支持")
	default:
		return n, fmt.Errorf("节点类型 %d 本程序暂不支持", info.Sort)
	}

	if custom.Port == 0 {
		return n, common.Missing("offset_port_node")
	}
	if custom.Header.Type == "http" {
		return n, errors.New("节点的 HTTP 伪装本程序暂不支持")
	}
	if custom.Encryption != "" && custom.Encryption != "none" {
		return n, errors.New("节点的 VLESS 加密本程序暂不支持")
	}

	n.Port = int(custom.Port)
	n.Network = strings.ToLower(custom.Network)
	if n.Network == "websocket" {
		n.Network = "ws"
	}
	n.Path = custom.Path
	n.WsHost = custom.Host
	n.ServerName = custom.Host
	n.Flow = custom.Flow
	n.Congestion = custom.Congestion

	n.Security = custom.Security
	if n.Security == "xtls" {
		n.Security = "tls"
	}
	if custom.EnableReality {
		n.Security = "reality"
	}

	if n.Security == "reality" {
		names := custom.Reality.ServerNames
		if len(names) == 0 || names[0] == "" {
			return n, common.Missing("server_names")
		}
		if len(custom.Reality.ShortIDs) > 0 {
			n.ShortID = custom.Reality.ShortIDs[0]
		}
		if !slices.Contains(names, n.ServerName) {
			n.ServerName = names[0]
		}
		n.RealityServer = names[0]
		n.PrivateKey = custom.Reality.PrivateKey
	} else if (n.Security == "tls" || info.Sort != 11) && custom.Host == "" {
		return n, common.Missing("host")
	}

	if n.Protocol == "hysteria" {
		if custom.Hysteria2 == nil {
			return n, common.Missing("hysteria2")
		}
		for _, mask := range custom.Hysteria2.FinalMask.UDP {
			if mask.Type == "salamander" {
				n.ObfsType = mask.Type
				n.ObfsPassword = mask.Settings.Password
				break
			}
		}
	}

	return n, nil
}
