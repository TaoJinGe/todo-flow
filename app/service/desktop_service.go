package service

import (
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
	"github.com/google/uuid"
)

// AppInfo 是“关于软件”与诊断需要的运行时信息。
type AppInfo struct {
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	Platform        string            `json:"platform"`
	DataDir         string            `json:"dataDir"`
	DatabasePath    string            `json:"databasePath"`
	TrayAvailable   bool              `json:"trayAvailable"`
	Autostart       bool              `json:"autostart"`
	AutostartPath   string            `json:"autostartPath"`
	RegisteredKeys  map[string]string `json:"registeredKeys"`
	AttachmentDir   string            `json:"attachmentDir"`
	DatabaseVersion int               `json:"databaseVersion"`
}

// DesktopService 暴露窗口、系统集成、文件与附件能力。
type DesktopService struct {
	desktop      *platform.Desktop
	tasks        *store.TaskStore
	settings     *SettingsService
	version      string
	dataDir      string
	attachDir    string
	databasePath string
	dbVersion    int
	hub          *core.Hub
}

// NewDesktopService 创建桌面服务。
func NewDesktopService(desktop *platform.Desktop, tasks *store.TaskStore, settings *SettingsService, hub *core.Hub, version, dataDir, dbPath string, dbVersion int) *DesktopService {
	return &DesktopService{
		desktop:      desktop,
		tasks:        tasks,
		settings:     settings,
		version:      version,
		dataDir:      dataDir,
		attachDir:    filepath.Join(dataDir, "attachments"),
		databasePath: dbPath,
		dbVersion:    dbVersion,
		hub:          hub,
	}
}

// SetDesktop 注入平台层实例（应用创建后调用）。
func (s *DesktopService) SetDesktop(d *platform.Desktop) { s.desktop = d }

// Info 返回运行时信息。
func (s *DesktopService) Info() AppInfo {
	info := AppInfo{
		Name:            "Todo Flow",
		Version:         s.version,
		Platform:        s.desktop.Platform(),
		DataDir:         s.dataDir,
		DatabasePath:    s.databasePath,
		TrayAvailable:   s.desktop.TrayAvailable(),
		RegisteredKeys:  s.desktop.RegisteredShortcuts(),
		AttachmentDir:   s.attachDir,
		DatabaseVersion: s.dbVersion,
	}
	enabled, path := s.desktop.AutostartStatus()
	info.Autostart = enabled
	info.AutostartPath = path
	return info
}

// ShowWindow 显示主窗口。
func (s *DesktopService) ShowWindow() { s.desktop.ShowWindow() }

// HideWindow 隐藏主窗口。
func (s *DesktopService) HideWindow() { s.desktop.HideWindow() }

// ToggleWindow 切换主窗口显隐。
func (s *DesktopService) ToggleWindow() { s.desktop.ToggleWindow() }

// Minimise 最小化窗口。
func (s *DesktopService) Minimise() {
	if s.desktop.Window != nil {
		s.desktop.Window.Minimise()
	}
}

// ToggleMaximise 最大化/还原窗口。
func (s *DesktopService) ToggleMaximise() {
	if s.desktop.Window != nil {
		s.desktop.Window.ToggleMaximise()
	}
}

// ToggleFullscreen 全屏/退出全屏。
func (s *DesktopService) ToggleFullscreen() {
	if s.desktop.Window != nil {
		s.desktop.Window.ToggleFullscreen()
	}
}

// Quit 保存状态后退出。
func (s *DesktopService) Quit() { s.desktop.RequestQuit() }

// CloseWindow 复用标题栏关闭按钮逻辑（托盘/退出/询问由设置决定）。
func (s *DesktopService) CloseWindow() { s.desktop.CloseRequest() }

// IsWindowVisible 返回窗口可见状态。
func (s *DesktopService) IsWindowVisible() bool { return s.desktop.IsWindowVisible() }

// ValidateShortcut 校验快捷键是否可用。
func (s *DesktopService) ValidateShortcut(accel string) error {
	return s.desktop.ValidateShortcut(accel)
}

// RegisteredShortcuts 返回当前注册结果。
func (s *DesktopService) RegisteredShortcuts() map[string]string {
	return s.desktop.RegisteredShortcuts()
}

// TestNotification 发送测试通知。
func (s *DesktopService) TestNotification() error {
	if !s.desktop.SettingsBool("notifications.enabled") {
		return fmt.Errorf("系统通知已在设置中禁用")
	}
	title := platform.Tr(s.desktop.Language(), "notifyTitle")
	body := platform.Tr(s.desktop.Language(), "reminderTitle")
	return platform.NotifySystem(title, body, nil)
}

// OpenFocusFloating 打开专注悬浮窗。
func (s *DesktopService) OpenFocusFloating() { s.desktop.OpenFloatingFocus() }

// CloseFocusFloating 关闭专注悬浮窗。
func (s *DesktopService) CloseFocusFloating() { s.desktop.CloseFloatingFocus() }

// FocusFloatingOpen 返回悬浮窗状态。
func (s *DesktopService) FocusFloatingOpen() bool { return s.desktop.FloatingFocusOpen() }

// Notify 发送一条系统通知（遵循通知开关、免打扰与内容隐藏设置）。
func (s *DesktopService) Notify(title, body string) {
	s.desktop.Notify(title, body)
}

// OpenDataDir 打开数据目录。
func (s *DesktopService) OpenDataDir() error {
	return platform.OpenPath(s.dataDir)
}

// OpenPath 打开指定文件或目录。
func (s *DesktopService) OpenPath(path string) error {
	if path == "" {
		return fmt.Errorf("路径为空")
	}
	return platform.OpenPath(path)
}

// OpenURL 打开外部链接。
func (s *DesktopService) OpenURL(url string) error {
	return platform.OpenURL(url)
}

// AddAttachment 弹出文件选择框，把文件复制到附件目录并记录。
func (s *DesktopService) AddAttachment(taskID string) (model.Attachment, error) {
	if !util.IsSafeID(taskID) {
		return model.Attachment{}, fmt.Errorf("任务标识无效")
	}
	if _, err := s.tasks.GetTask(taskID); err != nil {
		return model.Attachment{}, fmt.Errorf("任务不存在")
	}
	path, err := s.desktop.PickFile()
	if err != nil || path == "" {
		return model.Attachment{}, err
	}
	stat, err := os.Stat(path)
	if err != nil {
		return model.Attachment{}, fmt.Errorf("无法读取文件: %w", err)
	}
	if stat.Size() > 50*1024*1024 {
		return model.Attachment{}, fmt.Errorf("附件不能超过 50MB")
	}
	dir, err := util.SafeJoin(s.attachDir, filepath.Join(s.attachDir, taskID))
	if err != nil {
		return model.Attachment{}, fmt.Errorf("附件目录无效")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return model.Attachment{}, err
	}
	name := filepath.Base(path)
	if name == "" || name == "." {
		name = "attachment"
	}
	target, err := util.SafeJoin(dir, filepath.Join(dir, uuid.NewString()+"_"+name))
	if err != nil {
		return model.Attachment{}, fmt.Errorf("附件路径无效")
	}
	if err := copyFile(path, target); err != nil {
		return model.Attachment{}, err
	}
	mimeType := mime.TypeByExtension(filepath.Ext(name))
	attachment, err := s.tasks.AddAttachment(taskID, name, target, mimeType, stat.Size())
	if err != nil {
		_ = os.Remove(target)
		return model.Attachment{}, err
	}
	s.hub.TasksChanged()
	return attachment, nil
}

// OpenAttachment 使用系统默认程序打开附件。
func (s *DesktopService) OpenAttachment(id string) error {
	a, err := s.tasks.GetAttachment(id)
	if err != nil {
		return fmt.Errorf("附件不存在")
	}
	safe, err := util.SafeJoin(s.attachDir, a.Path)
	if err != nil {
		return fmt.Errorf("附件路径不安全，已拒绝打开")
	}
	if _, err := os.Stat(safe); err != nil {
		return fmt.Errorf("附件文件已丢失")
	}
	return platform.OpenPath(safe)
}

// DeleteAttachment 删除附件记录并移除本地文件。
func (s *DesktopService) DeleteAttachment(id string) error {
	a, err := s.tasks.GetAttachment(id)
	if err != nil {
		return err
	}
	safe, err := util.SafeJoin(s.attachDir, a.Path)
	if err != nil {
		return fmt.Errorf("附件路径不安全，已拒绝删除")
	}
	if err := s.tasks.DeleteAttachment(id); err != nil {
		return err
	}
	_ = os.Remove(safe)
	s.hub.TasksChanged()
	return nil
}

// PickFolder 选择目录（备份目录等）。
func (s *DesktopService) PickFolder() (string, error) {
	return s.desktop.PickFolder()
}

// PickSaveFile 选择导出文件保存位置。
func (s *DesktopService) PickSaveFile(defaultName string) (string, error) {
	return s.desktop.PickSaveFile(defaultName)
}

// PickImportFile 选择导入文件（JSON/CSV/ICS）。
func (s *DesktopService) PickImportFile() (string, error) {
	return s.desktop.PickImportFile()
}

// Restart 提示后退出（用于需要重启的设置）。
func (s *DesktopService) Restart() {
	s.desktop.RequestQuit()
}

// SetAutostart 立即切换开机自启（写入设置并由平台层真实注册）。
func (s *DesktopService) SetAutostart(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return s.settings.Set("general.startAtLogin", value)
}

// Now 返回当前时间，供前端校准。
func (s *DesktopService) Now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
