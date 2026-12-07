package update

import (
	"fmt"
	"path/filepath"

	"github.com/TaoJinGe/todo-flow/app/util"
)

// ValidateInstallPath 只允许执行/打开 updates 目录内的已下载文件，防止前端传入任意路径。
func ValidateInstallPath(path, dataDir string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("没有已下载的更新包")
	}
	updates := filepath.Join(dataDir, "updates")
	safe, err := util.SafeJoin(updates, path)
	if err != nil {
		return "", fmt.Errorf("只能安装下载目录中的更新包")
	}
	return safe, nil
}
