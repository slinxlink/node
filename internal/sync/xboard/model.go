package xboard

import (
	"encoding/json"

	"github.com/slinxlink/node/internal/sync/common"
)

type nodeConfig struct {
	ServerPort      common.Int      `json:"server_port"`
	Network         string          `json:"network"`
	NetworkSettings json.RawMessage `json:"networkSettings"`
	TLS             common.Int      `json:"tls"`
	TLSSettings     json.RawMessage `json:"tls_settings"`
	ServerName      string          `json:"server_name"`
	Host            string          `json:"host"`
	Flow            string          `json:"flow"`
	Version         common.Int      `json:"version"`
	Obfs            string          `json:"obfs"`
	ObfsPassword    string          `json:"obfs-password"`
	Congestion      string          `json:"congestion_control"`
	Protocol        string          `json:"protocol"`
	Decryption      string          `json:"decryption"`

	BaseConfig struct {
		PushInterval common.Int `json:"push_interval"`
		PullInterval common.Int `json:"pull_interval"`
	} `json:"base_config"`
}

type networkSettings struct {
	Path    string `json:"path"`
	Headers struct {
		Host string `json:"Host"`
	} `json:"headers"`
	Header struct {
		Type string `json:"type"`
	} `json:"header"`
}

type tlsSettings struct {
	ServerName string     `json:"server_name"`
	ServerPort common.Int `json:"server_port"`
	Dest       string     `json:"dest"`
	ShortID    string     `json:"short_id"`
	PrivateKey string     `json:"private_key"`
	PublicKey  string     `json:"public_key"`
}

type errorResponse struct {
	Message string `json:"message"`
}

type userResponse struct {
	Users []struct {
		ID   common.Int `json:"id"`
		UUID string     `json:"uuid"`
	} `json:"users"`
}

type statusRequest struct {
	CPU  float64 `json:"cpu"`
	Mem  usage   `json:"mem"`
	Swap usage   `json:"swap"`
	Disk usage   `json:"disk"`
}

type usage struct {
	Total uint64 `json:"total"`
	Used  uint64 `json:"used"`
}
