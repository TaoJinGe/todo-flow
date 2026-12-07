//go:build !windows

package platform

import (
	"fmt"
	"os/exec"
	"runtime"
)

// openPath 直接执行系统打开命令，不经过 shell。
func openPath(path string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", "--", path)
	} else {
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开路径: %w", err)
	}
	return nil
}
