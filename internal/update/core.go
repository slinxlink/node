package update

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"

	engine "github.com/slinxlink/node/internal/core"
	"github.com/slinxlink/node/internal/database"
	"github.com/slinxlink/node/internal/util"
	"golang.org/x/mod/semver"
)

// minCoreVersion 面板支持的最低核心版本
const minCoreVersion = "1.13.12"

type core struct{}

var Core core

var switching sync.Mutex

// Versions 返回可选的核心版本：最新 3 个、再往前两个系列各自的最新版、最低支持版本
func (core) Versions() ([]string, error) {
	path := strings.TrimPrefix(repo, "https://github.com/")
	resp, err := http.Get("https://api.github.com/repos/" + path + "/git/matching-refs/tags/sing-box-")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var refs []struct {
		Ref string `json:"ref"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&refs); err != nil {
		return nil, err
	}

	var versions []string
	for _, r := range refs {
		v := strings.TrimPrefix(r.Ref, "refs/tags/sing-box-")
		if semver.Compare("v"+v, "v"+minCoreVersion) >= 0 {
			versions = append(versions, v)
		}
	}
	slices.SortFunc(versions, func(a, b string) int { return semver.Compare("v"+b, "v"+a) })

	var result []string
	series := map[string]bool{}
	older := 0
	for i, v := range versions {
		s := semver.MajorMinor("v" + v)
		if i >= 3 {
			if series[s] || older == 2 {
				continue
			}
			older++
		}
		series[s] = true
		result = append(result, v)
	}

	// 过滤后的最后一个就是最低支持版本，没有发布它时是比它高的最近版本
	if n := len(versions); n > 0 && !slices.Contains(result, versions[n-1]) {
		result = append(result, versions[n-1])
	}

	return result, nil
}

// Switch 下载指定版本的核心，通过配置校验后替换并重启
func (core) Switch(version string) error {
	if !semver.IsValid("v" + version) {
		return errors.New("版本号不合法")
	}
	if !switching.TryLock() {
		return errors.New("正在切换核心版本")
	}
	defer switching.Unlock()

	err := install(coreURL(version), engine.Default.BinPath, func(tmp string) error {
		if err := gunzip(tmp); err != nil {
			return fmt.Errorf("解压失败: %w", err)
		}
		next := engine.Manager{BinPath: tmp, ConfigPath: engine.Default.ConfigPath}
		if err := next.Check(); err != nil {
			return fmt.Errorf("当前配置与 %s 不兼容: %w", version, err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	database.DB.Model(&database.Core{}).Where("id = 1").Update("version", version)
	util.Info("[update] 核心已切换到 %s", version)

	if engine.Default.Status() == "running" {
		return engine.Default.Restart()
	}
	return nil
}

// latest 把核心换成最新版本，面板更新时用。不做校验，配置兼容由新面板的版本迁移保证
func (c core) latest() error {
	versions, err := c.Versions()
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return errors.New("没有可用的核心版本")
	}
	if versions[0] == engine.Default.Version() {
		return nil
	}
	return install(coreURL(versions[0]), engine.Default.BinPath, gunzip)
}

func coreURL(version string) string {
	return fmt.Sprintf("%s/releases/download/sing-box-%s/sing-box_linux_%s.gz", repo, version, runtime.GOARCH)
}

// gunzip 原地解压，并加上执行权限
func gunzip(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0755); err != nil {
		return err
	}
	return os.Chmod(path, 0755)
}
