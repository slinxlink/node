package v2board

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/slinxlink/node/internal/sync/common"
)

var client = &http.Client{Timeout: 30 * time.Second}

func Config(r common.Request) (common.Node, error) {
	if !slices.Contains([]string{"vless", "vmess", "trojan", "hysteria", "tuic", "anytls"}, r.Protocol) {
		return common.Node{}, errors.New("节点协议不能为空")
	}
	cfg, err := fetchNodeConfig(r)
	if err != nil {
		return common.Node{}, err
	}
	return toNode(r, cfg)
}

func fetchNodeConfig(r common.Request) (nodeConfig, error) {
	var cfg nodeConfig

	query := url.Values{}
	query.Set("token", r.Key)
	query.Set("node_id", strconv.Itoa(r.NodeID))
	query.Set("node_type", r.Protocol)

	req, err := http.NewRequest(http.MethodGet, r.Host+"/api/v1/server/UniProxy/config?"+query.Encode(), nil)
	if err != nil {
		return cfg, errors.New("面板地址不正确")
	}

	res, err := client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return cfg, fmt.Errorf("连不上面板: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var e errorResponse
		json.NewDecoder(res.Body).Decode(&e)
		return cfg, fmt.Errorf("面板返回 %d %s", res.StatusCode, e.Message)
	}

	if err := json.NewDecoder(res.Body).Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("解析面板配置失败: %w", err)
	}
	return cfg, nil
}

func toNode(r common.Request, cfg nodeConfig) (common.Node, error) {
	var network networkSettings
	var tls tlsSettings
	json.Unmarshal(cfg.NetworkSettings, &network)
	json.Unmarshal(cfg.TLSSettings, &tls)

	protocol := r.Protocol
	if protocol == "hysteria" && int(cfg.Version) != 2 {
		return common.Node{}, errors.New("节点的协议 Hysteria 1 本程序暂不支持")
	}
	if network.Header.Type == "http" {
		return common.Node{}, errors.New("节点的 HTTP 伪装本程序暂不支持")
	}
	if cfg.Encryption != "" && cfg.Encryption != "none" {
		return common.Node{}, errors.New("节点的 VLESS 加密本程序暂不支持")
	}

	n := common.Node{
		Protocol:          protocol,
		Port:              int(cfg.ServerPort),
		Network:           cfg.Network,
		Path:              network.Path,
		WsHost:            network.Headers.Host,
		ServerName:        tls.ServerName,
		CertDomain:        cfg.Host,
		Flow:              cfg.Flow,
		ObfsType:          cfg.Obfs,
		ObfsPassword:      cfg.ObfsPassword,
		Congestion:        cfg.Congestion,
		RealityServer:     tls.Dest,
		RealityServerPort: int(tls.ServerPort),
		ShortID:           tls.ShortID,
		PrivateKey:        tls.PrivateKey,
		PublicKey:         tls.PublicKey,
	}

	push, pull := int(cfg.BaseConfig.PushInterval), int(cfg.BaseConfig.PullInterval)
	n.Interval = max(push, pull)
	if push > 0 && pull > 0 {
		n.Interval = min(push, pull)
	}

	switch int(cfg.TLS) {
	case 1:
		n.Security = "tls"
	case 2:
		n.Security = "reality"
	}
	if n.ServerName == "" {
		n.ServerName = cfg.ServerName
	}
	if n.CertDomain == "" {
		n.CertDomain = network.Headers.Host
	}

	return n, nil
}
