package slinx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/sync/common"
	"github.com/slinxlink/node/internal/util"
)

var client = &http.Client{Timeout: 30 * time.Second}

func do(req *http.Request) (*http.Response, error) {
	res, err := client.Do(req)
	if err != nil {
		client.CloseIdleConnections()
	}
	return res, err
}

func Sync(b database.Board) {
	report := common.Collect(b)

	users, err := post(b, report)
	if err != nil {
		util.Error("[board:%s] 同步失败: %v", b.Name, err)
		common.Keep(b.ID, report)
		return
	}

	list := []common.User{}
	for _, u := range users {
		list = append(list, common.User(u))
	}
	common.Apply(b, list)
	common.Done(b, list, report)
}

func post(b database.Board, report []common.Usage) ([]UserResponse, error) {
	list := []ReportUser{}
	for _, r := range report {
		list = append(list, ReportUser(r))
	}
	body, err := json.Marshal(SyncRequest{User: list})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(b.Host, "/")+"/api/node/sync", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Node-Id", strconv.Itoa(b.NodeID))
	req.Header.Set("Node-Key", b.Key)

	res, err := do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var e ErrorResponse
		json.NewDecoder(res.Body).Decode(&e)
		return nil, fmt.Errorf("HTTP %d %s", res.StatusCode, e.Message)
	}

	var result SyncResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return result.User, nil
}
