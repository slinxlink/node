package slinx

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/slinxlink/node/internal/sync/common"
)

type nodeConfig struct {
	Protocol     string `json:"protocol"`
	Port         int    `json:"port"`
	Network      string `json:"network"`
	Host         string `json:"host"`
	Path         string `json:"path"`
	ObfsPassword string `json:"obfs_password"`
	Security     string `json:"security"`
	SNI          string `json:"sni"`
	Fingerprint  string `json:"fingerprint"`
	ShortID      string `json:"short_id"`
	PrivateKey   string `json:"private_key"`
	PublicKey    string `json:"public_key"`
}

const masqueradeURL = "https://www.bing.com"

func Config(r common.Request) (common.Node, error) {
	cfg, err := fetchNodeConfig(r.Host, r.NodeID, r.Key)
	if err != nil {
		return common.Node{}, err
	}
	return toNode(cfg), nil
}

func fetchNodeConfig(host string, nodeID int, key string) (nodeConfig, error) {
	var cfg nodeConfig

	req, err := http.NewRequest(http.MethodGet, host+"/api/node", nil)
	if err != nil {
		return cfg, fmt.Errorf("面板地址不正确: %w", err)
	}
	req.Header.Set("Node-Id", fmt.Sprintf("%d", nodeID))
	req.Header.Set("Node-Key", key)

	res, err := do(req)
	if err != nil {
		return cfg, fmt.Errorf("连不上面板: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var e struct {
			Message string `json:"message"`
		}
		json.NewDecoder(res.Body).Decode(&e)
		return cfg, fmt.Errorf("面板返回 %d %s", res.StatusCode, e.Message)
	}

	if err := json.NewDecoder(res.Body).Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("解析面板配置失败: %w", err)
	}
	return cfg, nil
}

func toNode(cfg nodeConfig) common.Node {
	n := common.Node{
		Protocol:     cfg.Protocol,
		Port:         cfg.Port,
		Network:      cfg.Network,
		Path:         cfg.Path,
		WsHost:       cfg.Host,
		Security:     cfg.Security,
		ServerName:   cfg.SNI,
		Fingerprint:  cfg.Fingerprint,
		ShortID:      cfg.ShortID,
		PrivateKey:   cfg.PrivateKey,
		PublicKey:    cfg.PublicKey,
		ObfsPassword: cfg.ObfsPassword,
		Masquerade:   masqueradeURL,
	}

	if cfg.ObfsPassword != "" {
		n.ObfsType = "salamander"
	}
	if cfg.Protocol == "vless" && cfg.Security == "reality" {
		n.Flow = "xtls-rprx-vision"
	}

	return n
}
