package sspanel

import (
	"encoding/json"
	"errors"

	"github.com/slinxlink/node/internal/sync/common"
)

var errUnavailable = errors.New("节点不可用")

type listRequest struct {
	Data any `json:"data"`
}

type trafficItem struct {
	UserID   int   `json:"user_id"`
	Upload   int64 `json:"u"`
	Download int64 `json:"d"`
}

type aliveItem struct {
	UserID int    `json:"user_id"`
	IP     string `json:"ip"`
}

type userItem struct {
	ID     common.Int `json:"id"`
	UUID   string     `json:"uuid"`
	Passwd string     `json:"passwd"`
}

type infoResponse struct {
	Ret  common.Int      `json:"ret"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type nodeInfo struct {
	Sort         common.Int      `json:"sort"`
	CustomConfig json.RawMessage `json:"custom_config"`
}

type customConfig struct {
	Port          common.Int  `json:"offset_port_node"`
	Host          string      `json:"host"`
	Network       string      `json:"network"`
	Security      string      `json:"security"`
	Path          string      `json:"path"`
	Flow          string      `json:"flow"`
	Encryption    string      `json:"encryption"`
	Congestion    string      `json:"congestion_control"`
	EnableVless   common.Bool `json:"enable_vless"`
	EnableReality common.Bool `json:"enable_reality"`

	Header struct {
		Type string `json:"type"`
	} `json:"header"`

	Reality struct {
		PrivateKey  string   `json:"private_key"`
		ServerNames []string `json:"server_names"`
		ShortIDs    []string `json:"short_ids"`
	} `json:"reality-opts"`

	Hysteria2 *struct {
		FinalMask struct {
			UDP []struct {
				Type     string `json:"type"`
				Settings struct {
					Password string `json:"password"`
				} `json:"settings"`
			} `json:"udp"`
		} `json:"finalmask"`
	} `json:"hysteria2"`
}
