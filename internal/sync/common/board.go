package common

import (
	"errors"
	"fmt"
	"strings"

	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/util"
	"gorm.io/gorm"
)

var ErrSave = errors.New("保存失败")

type Request struct {
	Type     string
	Host     string
	NodeID   int
	Key      string
	Protocol string
}

func (r *Request) Check() error {
	r.Host = strings.TrimRight(strings.TrimSpace(r.Host), "/")
	if r.Host == "" {
		return errors.New("面板地址不能为空")
	}
	if r.NodeID <= 0 {
		return errors.New("节点 ID 不能为 0")
	}
	r.Key = strings.TrimSpace(r.Key)
	if r.Key == "" {
		return errors.New("通讯密钥不能为空")
	}
	if exists(*r) {
		return errors.New("这个节点已经对接过了")
	}
	return nil
}

func exists(r Request) bool {
	var boards []database.Board
	database.DB.Where(database.Board{Host: r.Host, NodeID: r.NodeID}).Find(&boards)

	for _, b := range boards {
		if r.Type == "V2Board" && b.Type == "V2Board" {
			var ib database.Inbound
			if database.DB.First(&ib, b.Inbound).Error == nil && ib.Protocol != r.Protocol {
				continue
			}
		}
		return true
	}
	return false
}

func prepare(r Request, n Node, excludeID ...uint) (database.Inbound, error) {
	// ── 1. 生成入站 ──────────────────────────────────────────────────────
	ib, err := buildInbound(n)
	if err != nil {
		return ib, err
	}
	ib.Name = fmt.Sprintf("%s #%d", r.Type, r.NodeID)

	// ── 2. 检查端口和证书 ────────────────────────────────────────────────
	if msg := util.ValidatePort(ib.Port, database.UsedPorts(excludeID...)); msg != "" {
		return ib, fmt.Errorf("端口 %d：%s", ib.Port, msg)
	}
	if ib.TLSType == "tls" {
		domain := ib.ServerName
		if domain == "" {
			domain = n.CertDomain
		}
		certID, err := findCert(domain)
		if err != nil {
			return ib, err
		}
		ib.Certs = fmt.Sprintf("[%d]", certID)
	}
	return ib, nil
}

func syncInterval(n Node) int {
	if n.Interval > 0 {
		return max(n.Interval, 30)
	}
	return 60
}

func Save(r Request, n Node) (database.Board, database.Inbound, error) {
	var board database.Board

	ib, err := prepare(r, n)
	if err != nil {
		return board, ib, err
	}

	board = database.Board{
		Enable:       true,
		Name:         strings.TrimPrefix(strings.TrimPrefix(r.Host, "https://"), "http://"),
		Host:         r.Host,
		NodeID:       r.NodeID,
		Key:          r.Key,
		Type:         r.Type,
		SyncInterval: syncInterval(n),
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&ib).Error; err != nil {
			return err
		}
		board.Inbound = int(ib.ID)
		return tx.Create(&board).Error
	})
	if err != nil {
		return board, ib, fmt.Errorf("%w: %v", ErrSave, err)
	}

	util.Info("[board] 一键对接: %s 节点 %d，入站 %s:%d", board.Name, board.NodeID, ib.Protocol, ib.Port)
	return board, ib, nil
}

func Rebuild(board database.Board, old database.Inbound, r Request, n Node) error {
	ib, err := prepare(r, n, old.ID)
	if err != nil {
		return err
	}
	ib.ID = old.ID
	ib.Enable = old.Enable
	ib.Upload = old.Upload
	ib.Download = old.Download
	ib.CreatedAt = old.CreatedAt

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&ib).Error; err != nil {
			return err
		}
		return tx.Model(&board).Update("sync_interval", syncInterval(n)).Error
	})
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSave, err)
	}

	util.Info("[board] 重新拉取配置: %s 节点 %d，入站 %s:%d", board.Name, board.NodeID, ib.Protocol, ib.Port)
	return nil
}

func findCert(domain string) (uint, error) {
	if domain == "" {
		return 0, Missing("server_name")
	}
	var cert database.Cert
	if database.DB.Where(database.Cert{Domain: domain}).First(&cert).Error != nil {
		return 0, fmt.Errorf("证书库里没有域名 %s 的证书", domain)
	}
	if cert.CertPath == "" || cert.KeyPath == "" {
		return 0, fmt.Errorf("域名 %s 的证书还未签发", domain)
	}
	return cert.ID, nil
}
