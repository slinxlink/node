package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/slinxlink/node/internal/util"
)

type panel struct{}

var Panel panel

type CheckResult struct {
	HasUpdate     bool   `json:"has_update"`
	LatestVersion string `json:"latest_version"`
	Changelog     string `json:"changelog"`
}

type releaseInfo struct {
	TagName string `json:"tag_name"`
	Body    string `json:"body"`
}

func downloadURL(version string) string {
	return fmt.Sprintf("%s/releases/download/%s/slinx_linux_%s", repo, version, runtime.GOARCH)
}

func (panel) Check(currentVersion string) (*CheckResult, error) {
	path := strings.TrimPrefix(repo, "https://github.com/")
	resp, err := http.Get("https://api.github.com/repos/" + path + "/releases/latest")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var release releaseInfo
	if err := json.Unmarshal(body, &release); err != nil {
		return nil, err
	}

	return &CheckResult{
		HasUpdate:     release.TagName != "" && release.TagName != currentVersion,
		LatestVersion: release.TagName,
		Changelog:     release.Body,
	}, nil
}

// Update 下载新版本并换好文件，返回是否需要重启
func (p panel) Update(currentVersion string) (bool, error) {
	result, err := p.Check(currentVersion)
	if err != nil {
		util.Error("[update] 版本检测失败: %v", err)
		return false, err
	}
	if !result.HasUpdate {
		return false, nil
	}

	util.Info("[update] 开始更新: %s → %s", currentVersion, result.LatestVersion)

	exe, err := os.Executable()
	if err != nil {
		return false, err
	}

	// 面板下载好后先换核心，核心失败时面板也不替换
	core := func(string) error { return Core.latest() }
	if err := install(downloadURL(result.LatestVersion), exe, core); err != nil {
		util.Error("[update] 更新失败: %v", err)
		return false, err
	}

	util.Info("[update] 更新成功: %s，面板即将重启", result.LatestVersion)
	return true, nil
}

func (panel) Restart() {
	exec.Command("systemctl", "restart", "slinx").Run()
}
