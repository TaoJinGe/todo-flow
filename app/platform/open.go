package platform

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// OpenPath 使用系统默认程序打开文件或目录，不经过 shell，避免参数注入。
func OpenPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("路径为空")
	}
	return openPath(path)
}

// OpenURL 使用默认浏览器打开链接，只允许 http/https。
func OpenURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("链接无效")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("仅支持 http/https 链接")
	}
	if parsed.Host == "" {
		return fmt.Errorf("链接缺少主机")
	}
	if strings.ContainsAny(rawURL, "\r\n\x00") {
		return fmt.Errorf("链接包含非法字符")
	}
	return openPath(rawURL)
}

// DefaultDataDir 返回平台用户数据目录下的应用目录。
func DefaultDataDir() string {
	return filepath.Join(application.Path(application.PathDataHome), "TodoFlow")
}
