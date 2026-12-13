package xboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/sync/common"
	"github.com/slinxlink/node/internal/util"
)

func Sync(b database.Board) {
	report := common.Collect(b)

	// ── 1. 上报流量 ──────────────────────────────────────────────────────
	traffic := map[string][2]int64{}
	alive := map[string][]string{}
	for _, r := range report {
		if r.Upload > 0 || r.Download > 0 {
			traffic[strconv.Itoa(r.ID)] = [2]int64{r.Upload, r.Download}
		}
		if len(r.IP) > 0 {
			alive[strconv.Itoa(r.ID)] = r.IP
		}
	}

	if len(traffic) > 0 {
		if err := call(b, "push", traffic, nil); err != nil {
			util.Error("[board:%s] 上报流量失败: %v", b.Name, err)
			common.Keep(b.ID, report)
		}
	}

	// ── 2. 上报在线和节点状态 ────────────────────────────────────────────
	if len(alive) > 0 {
		if err := call(b, "alive", alive, nil); err != nil {
			util.Error("[board:%s] 上报在线失败: %v", b.Name, err)
		}
	}
	if err := call(b, "status", status(), nil); err != nil {
		util.Error("[board:%s] 上报状态失败: %v", b.Name, err)
	}

	// ── 3. 拉取用户 ──────────────────────────────────────────────────────
	users, err := fetchUsers(b)
	if err != nil {
		util.Error("[board:%s] 同步失败: %v", b.Name, err)
		return
	}

	common.Apply(b, users)
	common.Done(b, users, report)
}

func fetchUsers(b database.Board) ([]common.User, error) {
	var body userResponse
	if err := call(b, "user", nil, &body); err != nil {
		return nil, err
	}
	if body.Users == nil {
		return nil, errors.New("返回里没有用户列表")
	}

	users := []common.User{}
	for _, u := range body.Users {
		if u.ID > 0 && u.UUID != "" {
			users = append(users, common.User{ID: int(u.ID), UUID: u.UUID, Password: u.UUID})
		}
	}
	return users, nil
}

func status() statusRequest {
	var s statusRequest

	if percent, err := cpu.Percent(time.Second, false); err == nil && len(percent) > 0 {
		s.CPU = min(max(percent[0], 0), 100)
	}
	if v, err := mem.VirtualMemory(); err == nil {
		s.Mem = usage{Total: v.Total, Used: v.Used}
	}
	if v, err := mem.SwapMemory(); err == nil {
		s.Swap = usage{Total: v.Total, Used: v.Used}
	}
	if v, err := disk.Usage("/"); err == nil {
		s.Disk = usage{Total: v.Total, Used: v.Used}
	}
	return s
}

func call(b database.Board, action string, send any, receive any) error {
	query := url.Values{}
	query.Set("token", b.Key)
	query.Set("node_id", strconv.Itoa(b.NodeID))

	method := http.MethodGet
	var reader io.Reader
	if send != nil {
		data, err := json.Marshal(send)
		if err != nil {
			return err
		}
		method = http.MethodPost
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, strings.TrimRight(b.Host, "/")+"/api/v1/server/UniProxy/"+action+"?"+query.Encode(), reader)
	if err != nil {
		return errors.New("面板地址不正确")
	}
	if send != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		client.CloseIdleConnections()
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("请求失败: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var e errorResponse
		json.NewDecoder(res.Body).Decode(&e)
		return fmt.Errorf("HTTP %d %s", res.StatusCode, e.Message)
	}

	if receive != nil {
		if err := json.NewDecoder(res.Body).Decode(receive); err != nil {
			return fmt.Errorf("解析响应失败: %w", err)
		}
	}
	return nil
}
