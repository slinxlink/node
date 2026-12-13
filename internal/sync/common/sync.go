package common

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/slinxlink/node/internal/core"
	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/util"
	"gorm.io/gorm"
)

type User struct {
	ID       int
	UUID     string
	Password string
}

type Usage struct {
	ID       int
	Upload   int64
	Download int64
	IP       []string
}

var (
	pendingMu sync.Mutex
	pending   = map[uint]map[int]*Usage{}
	applyMu   sync.Mutex
)

func Collect(b database.Board) []Usage {
	usage := take(b.ID)

	if core.Default.Status() != "stopped" {
		if err := core.CollectTraffic(); err != nil {
			util.Error("[board:%s] 获取流量失败: %v", b.Name, err)
		}
	}

	for uid, t := range core.TakeBoardTraffic(b.ID) {
		if t.Upload == 0 && t.Download == 0 {
			continue
		}

		entry(usage, uid).Upload += t.Upload
		entry(usage, uid).Download += t.Download

		database.DB.Model(&database.BoardUser{}).
			Where("board_id = ? AND user_id = ?", b.ID, uid).
			Updates(map[string]interface{}{
				"upload":   gorm.Expr("COALESCE(upload, 0) + ?", t.Upload),
				"download": gorm.Expr("COALESCE(download, 0) + ?", t.Download),
			})
	}

	if core.Default.Status() != "stopped" {
		online, err := core.GetOnlineUsers()
		if err != nil {
			util.Error("[board:%s] 获取在线用户失败: %v", b.Name, err)
		} else {
			database.DB.Model(&database.BoardUser{}).Where("board_id = ?", b.ID).Update("alive_ip", "[]")

			ips := map[int][]string{}
			for _, u := range online {
				if bid, uid := core.ParseBoardUser(u.Name); bid == b.ID && uid > 0 {
					ips[uid] = append(ips[uid], u.IP)
				}
			}

			for uid, list := range ips {
				entry(usage, uid).IP = list

				ipJSON, _ := json.Marshal(list)
				database.DB.Model(&database.BoardUser{}).
					Where("board_id = ? AND user_id = ?", b.ID, uid).
					Update("alive_ip", string(ipJSON))
			}
		}
	}

	report := []Usage{}
	for _, r := range usage {
		report = append(report, *r)
	}
	return report
}

func entry(usage map[int]*Usage, uid int) *Usage {
	if usage[uid] == nil {
		usage[uid] = &Usage{ID: uid, IP: []string{}}
	}
	return usage[uid]
}

func take(boardID uint) map[int]*Usage {
	pendingMu.Lock()
	defer pendingMu.Unlock()

	usage := pending[boardID]
	delete(pending, boardID)

	if usage == nil {
		usage = map[int]*Usage{}
	}
	return usage
}

func Keep(boardID uint, report []Usage) {
	pendingMu.Lock()
	defer pendingMu.Unlock()

	usage := pending[boardID]
	if usage == nil {
		usage = map[int]*Usage{}
	}
	for _, r := range report {
		if r.Upload > 0 || r.Download > 0 {
			entry(usage, r.ID).Upload += r.Upload
			entry(usage, r.ID).Download += r.Download
		}
	}

	if len(usage) > 0 {
		pending[boardID] = usage
	}
}

func Apply(b database.Board, users []User) {
	var existing []database.BoardUser
	database.DB.Where("board_id = ?", b.ID).Find(&existing)

	incoming := make(map[int]bool)
	for _, u := range users {
		incoming[u.ID] = true
	}
	changed := diff(existing, users)

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		for _, e := range existing {
			if !incoming[e.UserID] {
				if err := tx.Delete(&e).Error; err != nil {
					return err
				}
			}
		}

		for _, u := range users {
			var bu database.BoardUser
			err := tx.Where(database.BoardUser{BoardID: b.ID, UserID: u.ID}).
				Attrs(database.BoardUser{AliveIP: "[]"}).
				Assign(database.BoardUser{UUID: u.UUID, Passwd: u.Password, UpdatedAt: time.Now()}).
				FirstOrCreate(&bu).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		util.Error("[board:%s] 保存用户失败: %v", b.Name, err)
		return
	}

	if changed {
		util.Info("[board:%s] 用户列表有变化，重新生成配置", b.Name)

		applyMu.Lock()
		defer applyMu.Unlock()
		core.Default.Apply()
	}
}

func diff(existing []database.BoardUser, incoming []User) bool {
	if len(existing) != len(incoming) {
		return true
	}

	existMap := make(map[int]database.BoardUser)
	for _, u := range existing {
		existMap[u.UserID] = u
	}

	for _, u := range incoming {
		e, ok := existMap[u.ID]
		if !ok {
			return true
		}
		if u.UUID != "" && e.UUID != u.UUID {
			return true
		}
		if u.Password != "" && e.Passwd != u.Password {
			return true
		}
	}

	return false
}

func Done(b database.Board, users []User, report []Usage) {
	var ips int
	for _, r := range report {
		ips += len(r.IP)
	}
	util.Info("[board:%s] 拉取到 %d 个用户，上报 %d 个用户的流量和在线情况 %d 个在线IP", b.Name, len(users), len(report), ips)
}
