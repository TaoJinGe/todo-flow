package service

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/update"
)

// UpdateService 负责检查更新、下载与安装。
type UpdateService struct {
	checker    *update.Checker
	settings   *store.SettingsStore
	hub        *core.Hub
	desktop    *platform.Desktop
	dataDir    string
	version    string
	mu         sync.Mutex
	last       update.ReleaseInfo
	downloaded string
}

// NewUpdateService 创建更新服务。
func NewUpdateService(version, dataDir string, settings *store.SettingsStore, hub *core.Hub, desktop *platform.Desktop) *UpdateService {
	return &UpdateService{
		checker:  update.NewChecker(version),
		settings: settings,
		hub:      hub,
		desktop:  desktop,
		dataDir:  dataDir,
		version:  version,
	}
}

// RunAutoNotify 在后台按设置执行启动检查与每日自动检查，发现新版本时通知前端。
func (s *UpdateService) RunAutoNotify() {
	first := true
	for {
		checkStart := first && s.settings.Bool("general.checkUpdateOnStart")
		checkPeriodic := s.settings.Bool("update.autoCheck")
		if checkStart || checkPeriodic {
			info, err := s.Check()
			if err == nil && info.HasUpdate {
				message := fmt.Sprintf("发现新版本 %s", info.LatestVersion)
				if s.settings.Bool("update.autoDownload") && info.DownloadURL != "" {
					if path, downloadErr := s.DownloadLatest(); downloadErr == nil {
						message = fmt.Sprintf("新版本 %s 已下载: %s", info.LatestVersion, filepath.Base(path))
					}
				}
				s.hub.Notify(message)
			}
		}
		first = false
		time.Sleep(24 * time.Hour)
	}
}

// SetDesktop 注入平台层实例。
func (s *UpdateService) SetDesktop(d *platform.Desktop) { s.desktop = d }

// Version 返回当前版本。
func (s *UpdateService) Version() string { return s.version }

// Check 检查更新（不自动安装）。
func (s *UpdateService) Check() (update.ReleaseInfo, error) {
	info, err := s.checker.Check()
	if err != nil {
		return info, err
	}
	s.mu.Lock()
	s.last = info
	s.mu.Unlock()
	return info, nil
}

// DownloadLatest 下载最新版本安装包并校验 SHA256。
func (s *UpdateService) DownloadLatest() (string, error) {
	s.mu.Lock()
	info := s.last
	s.mu.Unlock()
	if info.DownloadURL == "" {
		checked, err := s.Check()
		if err != nil {
			return "", err
		}
		info = checked
	}
	if !info.HasUpdate {
		return "", fmt.Errorf("当前已是最新版本")
	}
	path, err := s.checker.Download(info, s.dataDir, func(done, total int64) {
		percent := 0
		if total > 0 {
			percent = int(done * 100 / total)
		}
		s.hub.Emit("update:progress", map[string]any{"downloaded": done, "total": total, "percent": percent})
	})
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.downloaded = path
	s.mu.Unlock()
	return path, nil
}

// DownloadedPath 返回最近下载成功的安装包路径。
func (s *UpdateService) DownloadedPath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.downloaded
}

// Install 启动已下载的安装程序（必须由用户在前端确认后调用）。
func (s *UpdateService) Install(path string) error {
	if path == "" {
		path = s.DownloadedPath()
	}
	path, err := update.ValidateInstallPath(path, s.dataDir)
	if err != nil {
		return err
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".exe", ".msi", ".dmg", ".appimage", ".deb":
		cmd := exec.Command(path)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("无法启动安装程序: %w", err)
		}
		return nil
	default:
		// 压缩包无法静默安装，打开所在目录由用户手动替换。
		return platform.OpenPath(filepath.Dir(path))
	}
}

// SignatureAvailable 如实报告更新签名验证是否配置。
func (s *UpdateService) SignatureAvailable() bool {
	return update.SignatureAvailable()
}

// VerifySignature 对已下载文件旁的 .sig 做 Ed25519 校验；未配置公钥时明确返回未验证。
func (s *UpdateService) VerifySignature(path string) (bool, string) {
	if !update.SignatureAvailable() {
		return false, "未配置更新签名公钥：已校验 SHA256 完整性，但未验证发布者签名"
	}
	if path == "" {
		path = s.DownloadedPath()
	}
	if path == "" {
		return false, "没有可校验的更新包"
	}
	if err := update.VerifyFile(path, path+".sig"); err != nil {
		return false, err.Error()
	}
	return true, "签名校验通过"
}

// OpenReleasesPage 在浏览器打开 Release 页面。
func (s *UpdateService) OpenReleasesPage() error {
	return platform.OpenURL("https://github.com/TaoJinGe/todo-flow/releases")
}

// PlatformTag 返回当前平台/架构标识，便于前端展示下载分类。
func (s *UpdateService) PlatformTag() string {
	return runtime.GOOS + "-" + runtime.GOARCH
}
