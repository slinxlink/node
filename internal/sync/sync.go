package sync

import (
	"errors"
	"strings"
	"time"

	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/sync/common"
	"github.com/slinxlink/node/internal/sync/slinx"
	"github.com/slinxlink/node/internal/sync/sspanel"
	"github.com/slinxlink/node/internal/sync/v2board"
	"github.com/slinxlink/node/internal/sync/xboard"
)

var stopChans = map[uint]chan struct{}{}

func Start() {
	var boards []database.Board
	database.DB.Where("enable = ?", true).Find(&boards)

	for _, b := range boards {
		start(b)
	}
}

func Stop() {
	for _, ch := range stopChans {
		close(ch)
	}
	stopChans = map[uint]chan struct{}{}
}

func Restart() {
	Stop()
	Start()
}

func Connect(r common.Request) (database.Board, database.Inbound, error) {
	var board database.Board
	var ib database.Inbound

	if err := r.Check(); err != nil {
		return board, ib, err
	}
	n, err := config(r)
	if err != nil {
		return board, ib, err
	}
	return common.Save(r, n)
}

func Refresh(board database.Board) error {
	var ib database.Inbound
	if database.DB.First(&ib, board.Inbound).Error != nil {
		return errors.New("关联入站不存在")
	}

	r := common.Request{
		Type:     board.Type,
		Host:     strings.TrimRight(board.Host, "/"),
		NodeID:   board.NodeID,
		Key:      board.Key,
		Protocol: ib.Protocol,
	}
	n, err := config(r)
	if err != nil {
		return err
	}
	return common.Rebuild(board, ib, r, n)
}

func config(r common.Request) (common.Node, error) {
	switch r.Type {
	case "SLINX":
		return slinx.Config(r)
	case "Xboard":
		return xboard.Config(r)
	case "V2Board":
		return v2board.Config(r)
	case "SSPanel":
		return sspanel.Config(r)
	}
	return common.Node{}, errors.New("面板类型错误")
}

func start(b database.Board) {
	ch := make(chan struct{})
	stopChans[b.ID] = ch

	go func() {
		sync(b)
		ticker := time.NewTicker(time.Duration(b.SyncInterval) * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				sync(b)
			case <-ch:
				return
			}
		}
	}()
}

func sync(b database.Board) {
	switch b.Type {
	case "SLINX":
		slinx.Sync(b)
	case "Xboard":
		xboard.Sync(b)
	case "V2Board":
		v2board.Sync(b)
	case "SSPanel":
		sspanel.Sync(b)
	}
}
