package update

import (
	"fmt"
	"os"
	"os/exec"
)

const repo = "https://github.com/slinxlink/node"

// install 下载到 dst.tmp，经 prepare 处理后原子替换 dst
func install(url, dst string, prepare func(tmp string) error) error {
	tmp := dst + ".tmp"
	defer os.Remove(tmp)

	if err := exec.Command("wget", "-q", "-O", tmp, url).Run(); err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}
	if prepare != nil {
		if err := prepare(tmp); err != nil {
			return err
		}
	}
	if err := os.Chmod(tmp, 0755); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
