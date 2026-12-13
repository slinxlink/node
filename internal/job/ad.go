package job

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/util"
)

var adURL = "https://hub.slinx.link/api/node/ad"

func AdSync() {
	go func() {
		for {
			syncAd()
			time.Sleep(24 * time.Hour)
		}
	}()
}

func syncAd() {
	var ad database.Ad
	database.DB.Limit(1).Find(&ad)

	// ── 1. 请求 hub ──
	req, err := http.NewRequest(http.MethodGet, adURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Slinx", "node")
	if ad.Etag != "" {
		req.Header.Set("If-None-Match", ad.Etag)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		util.Warn("[ad] 同步失败: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	// ── 2. 检查返回内容 ──
	var data struct {
		Title    *string `json:"title"`
		Subtitle *string `json:"subtitle"`
		Content  *string `json:"content"`
		Link     *string `json:"link"`
		Logo     *string `json:"logo"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		util.Warn("[ad] 返回内容解析失败: %v", err)
		return
	}
	if data.Title == nil || data.Subtitle == nil || data.Content == nil || data.Link == nil || data.Logo == nil {
		util.Warn("[ad] 返回内容缺少字段")
		return
	}

	// ── 3. 写入数据库 ──
	ad.ID = 1
	ad.Title = *data.Title
	ad.Subtitle = *data.Subtitle
	ad.Content = *data.Content
	ad.Link = *data.Link
	ad.Logo = *data.Logo
	ad.Etag = resp.Header.Get("ETag")
	ad.CheckedAt = time.Now()
	database.DB.Save(&ad)
}
