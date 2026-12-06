package platform

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// OpenPath 使用系统默认程序打开文件或目录。
func OpenPath(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开路径: %w", err)
	}
	return nil
}

// OpenURL 使用默认浏览器打开链接，只允许 http/https。
func OpenURL(url string) error {
	if len(url) < 8 {
		return fmt.Errorf("链接无效")
	}
	if url[:7] != "http://" && url[:8] != "https://" {
		return fmt.Errorf("仅支持 http/https 链接")
	}
	return OpenPath(url)
}

// DefaultDataDir 返回平台用户数据目录下的应用目录。
func DefaultDataDir() string {
	return filepath.Join(application.Path(application.PathDataHome), "TodoFlow")
}
