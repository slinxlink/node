package sspanel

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

	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/sync/common"
	"github.com/slinxlink/node/internal/util"
)

func Sync(b database.Board) {
	report := common.Collect(b)

	// ── 1. 上报流量和在线 ────────────────────────────────────────────────
	traffic := []trafficItem{}
	alive := []aliveItem{}
	for _, r := range report {
		if r.Upload > 0 || r.Download > 0 {
			traffic = append(traffic, trafficItem{UserID: r.ID, Upload: r.Upload, Download: r.Download})
		}
		for _, ip := range r.IP {
			alive = append(alive, aliveItem{UserID: r.ID, IP: ip})
		}
	}

	if len(traffic) > 0 {
		if _, err := call(b, "users/traffic", listRequest{Data: traffic}); err != nil {
			util.Error("[board:%s] 上报流量失败: %v", b.Name, err)
			common.Keep(b.ID, report)
		}
	}
	if len(alive) > 0 {
		if _, err := call(b, "users/aliveip", listRequest{Data: alive}); err != nil {
			util.Error("[board:%s] 上报在线失败: %v", b.Name, err)
		}
	}

	// ── 2. 拉取用户 ──────────────────────────────────────────────────────
	users, err := fetchUsers(b)
	if err != nil {
		util.Error("[board:%s] 同步失败: %v", b.Name, err)
		return
	}

	common.Apply(b, users)
	common.Done(b, users, report)
}

func fetchUsers(b database.Board) ([]common.User, error) {
	data, err := call(b, "users", nil)
	if errors.Is(err, errUnavailable) {
		util.Warn("[board:%s] %v", b.Name, err)
		return []common.User{}, nil
	}
	if err != nil {
		return nil, err
	}

	var list []userItem
	if err := json.Unmarshal(data, &list); err != nil || list == nil {
		return nil, errors.New("返回里没有用户列表")
	}

	users := []common.User{}
	for _, u := range list {
		password := u.Passwd
		if password == "" {
			password = u.UUID
		}
		if u.ID > 0 && u.UUID != "" {
			users = append(users, common.User{ID: int(u.ID), UUID: u.UUID, Password: password})
		}
	}
	return users, nil
}

func call(b database.Board, path string, send any) (json.RawMessage, error) {
	query := url.Values{}
	query.Set("key", b.Key)
	query.Set("node_id", strconv.Itoa(b.NodeID))

	method := http.MethodGet
	var reader io.Reader
	if send != nil {
		data, err := json.Marshal(send)
		if err != nil {
			return nil, err
		}
		method = http.MethodPost
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, strings.TrimRight(b.Host, "/")+"/mod_mu/"+path+"?"+query.Encode(), reader)
	if err != nil {
		return nil, errors.New("面板地址不正确")
	}
	if send != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := client.Do(req)
	if err != nil {
		client.CloseIdleConnections()
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer res.Body.Close()

	var body infoResponse
	decodeErr := json.NewDecoder(res.Body).Decode(&body)

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d %s", res.StatusCode, body.Msg)
	}
	if decodeErr != nil {
		return nil, fmt.Errorf("解析响应失败: %w", decodeErr)
	}
	if body.Ret != 1 {
		if strings.Contains(body.Msg, "not enabled") || strings.Contains(body.Msg, "out of bandwidth") {
			return nil, fmt.Errorf("%w: %s", errUnavailable, body.Msg)
		}
		return nil, fmt.Errorf("面板返回 %s", body.Msg)
	}
	return body.Data, nil
}
