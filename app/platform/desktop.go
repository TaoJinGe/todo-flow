package platform

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Desktop 负责窗口、托盘、快捷键、自启、通知等桌面原生能力。
type Desktop struct {
	App      *application.App
	Window   *application.WebviewWindow
	hub      *core.Hub
	settings *store.SettingsStore

	state    *stateStore
	dataDir  string
	tray     *application.SystemTray
	trayMenu *application.Menu
	trayLang string

	trayIcon []byte
	appIcon  []byte

	shortcutMu    sync.Mutex
	lastShortcuts map[string]string

	quitting  atomic.Bool
	syncState string
	saveTimer *time.Timer
	focusWin  *application.WebviewWindow

	// OnSync 与 OnCheckUpdate 由 main 注入，避免平台层依赖业务服务。
	OnSync        func()
	OnCheckUpdate func()
}

// NewDesktop 创建桌面能力管理器。
func NewDesktop(app *application.App, hub *core.Hub, st *store.SettingsStore, dataDir string, trayIcon, appIcon []byte) *Desktop {
	return &Desktop{
		App:           app,
		hub:           hub,
		settings:      st,
		state:         newStateStore(dataDir),
		dataDir:       dataDir,
		trayIcon:      trayIcon,
		appIcon:       appIcon,
		lastShortcuts: map[string]string{},
	}
}

// Language 返回当前界面语言。
func (d *Desktop) Language() string {
	lang, err := d.settings.Get("general.language")
	if err != nil || lang == "" {
		return "zh-CN"
	}
	return lang
}

// LaunchMode 返回启动方式。
func (d *Desktop) LaunchMode() string {
	mode, err := d.settings.Get("launch.mode")
	if err != nil || mode == "" {
		return "normal"
	}
	return mode
}

// CreateWindow 按保存状态与启动方式创建主窗口。
func (d *Desktop) CreateWindow() *application.WebviewWindow {
	st := d.state.load()
	opts := application.WebviewWindowOptions{
		Name:             "main",
		Title:            "Todo Flow",
		Width:            1280,
		Height:           820,
		MinWidth:         960,
		MinHeight:        620,
		BackgroundColour: application.NewRGB(249, 250, 251),
		URL:              "/",
		Hidden:           d.LaunchMode() == "tray",
		// Windows/Linux 去掉系统外框，改用前端自绘标题栏（与滴答清单一致）；
		// macOS 继续使用隐藏内嵌标题栏，保留系统红绿灯与圆角。
		Frameless: runtime.GOOS != "darwin",
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 48,
			Backdrop:                application.MacBackdropNormal,
		},
	}

	if d.settings.Bool("window.restoreLastState") && st.Valid {
		if d.settings.Bool("window.rememberSize") && st.Width >= 960 && st.Height >= 620 {
			opts.Width, opts.Height = st.Width, st.Height
		}
		if st.Maximised {
			opts.StartState = application.WindowStateMaximised
		}
	}
	if d.LaunchMode() == "maximized" {
		opts.StartState = application.WindowStateMaximised
	}
	if d.LaunchMode() == "minimized" {
		opts.StartState = application.WindowStateMinimised
	}
	w := d.App.Window.NewWithOptions(opts)
	d.Window = w

	if d.settings.Bool("window.rememberPosition") && d.settings.Bool("window.restoreLastState") && st.Valid {
		if visibleOnAnyScreen(d.App, st.X, st.Y, opts.Width, opts.Height) {
			w.SetPosition(st.X, st.Y)
		} else {
			w.Center()
		}
	}
	d.applyAlwaysOnTop()
	// 任务栏与 Alt+Tab 用的是窗口图标；Wails 默认给系统通用图标，这里换成 exe 内嵌图标。
	applyAppUserModelID()
	d.applyWindowIcon()
	d.registerWindowEvents()
	d.registerShortcuts()
	d.applyAutostart()
	d.CreateTray()
	d.registerAppEvents()
	return w
}

// applyAlwaysOnTop 同步置顶设置。
func (d *Desktop) applyAlwaysOnTop() {
	if d.Window == nil {
		return
	}
	d.Window.SetAlwaysOnTop(d.settings.Bool("window.alwaysOnTop"))
}

// registerWindowEvents 处理关闭、最小化、移动与缩放。
//
// 关闭必须用 RegisterHook 而不是 OnWindowEvent：Wails v3 在创建窗口时已通过
// OnWindowEvent 注册了「销毁窗口」的监听器，而 HandleWindowEvent 会先同步跑完所有
// hook，再把 listener 丢进 goroutine 并发执行。因此 OnWindowEvent 里调 e.Cancel()
// 拦不住销毁，表现为：点关闭后窗口真的被销毁、托盘图标还在，但 Show() 对已销毁的
// 窗口无效，托盘点左键/右键「打开主界面」都没反应。改用 hook 在分发前取消即可。
func (d *Desktop) registerWindowEvents() {
	w := d.Window
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if d.quitting.Load() {
			return
		}
		e.Cancel()
		d.handleCloseRequest()
	})
	w.OnWindowEvent(events.Common.WindowMinimise, func(e *application.WindowEvent) {
		action, _ := d.settings.Get("window.minimizeAction")
		if action == "tray" {
			time.AfterFunc(30*time.Millisecond, func() {
				w.Hide()
				d.hub.Emit(core.EventVisibility, false)
			})
		}
	})
	w.OnWindowEvent(events.Common.WindowDidMove, func(e *application.WindowEvent) {
		d.scheduleStateSave()
	})
	w.OnWindowEvent(events.Common.WindowDidResize, func(e *application.WindowEvent) {
		d.scheduleStateSave()
	})
}

// registerAppEvents 处理二次启动等应用级事件。
func (d *Desktop) registerAppEvents() {
	d.App.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(e *application.ApplicationEvent) {
		go d.applyStartupState()
	})
}

// applyStartupState 根据启动方式决定窗口是否显示。
func (d *Desktop) applyStartupState() {
	time.Sleep(120 * time.Millisecond)
	d.registerShortcuts()
	switch d.LaunchMode() {
	case "tray":
		// 保持隐藏，托盘与快捷键可唤起。
	case "minimized":
		// Windows 上窗口在显示完成前调用 Minimise 可能被系统忽略，延迟补一次。
		d.Window.Minimise()
		time.AfterFunc(500*time.Millisecond, func() {
			if d.Window != nil {
				d.Window.Minimise()
			}
		})
	default:
		d.ShowWindow()
	}
	d.hub.Emit(core.EventVisibility, d.Window.IsVisible())
}

// CloseRequest 触发与标题栏关闭按钮一致的行为（按 window.closeAction 设置）。
func (d *Desktop) CloseRequest() {
	d.handleCloseRequest()
}

// handleCloseRequest 执行关闭按钮行为设置。
func (d *Desktop) handleCloseRequest() {
	action, _ := d.settings.Get("window.closeAction")
	if !d.settings.Bool("general.backgroundPersist") {
		d.RequestQuit()
		return
	}
	switch action {
	case "quit":
		d.RequestQuit()
	case "ask":
		d.hub.Emit(core.EventCloseRequest, nil)
	default:
		d.HideWindow()
	}
}

// RequestQuit 保存状态后退出应用；前端可先收到事件保存编辑草稿。
func (d *Desktop) RequestQuit() {
	if d.quitting.Swap(true) {
		return
	}
	d.SaveWindowState()
	d.hub.Emit(core.EventBeforeQuit, nil)
	time.AfterFunc(450*time.Millisecond, func() {
		d.App.Quit()
	})
}

// Notify 发送系统通知，遵循通知开关、免打扰与内容隐藏设置。
func (d *Desktop) Notify(title, body string) {
	if !d.settings.Bool("notifications.enabled") || d.inDND() {
		return
	}
	if d.settings.Bool("notifications.hideContent") {
		body = tr(d.Language(), "notifyTitle")
	}
	if err := NotifySystem(title, body, d.appIcon); err != nil {
		d.hub.Emit(core.EventNotify, fmt.Sprintf("系统通知发送失败: %v", err))
	}
	if d.settings.Bool("notifications.sound") {
		soundName, _ := d.settings.Get("notifications.soundName")
		_ = PlaySoundNamed(soundName)
	}
}

func (d *Desktop) inDND() bool {
	if !d.settings.Bool("notifications.dndEnabled") {
		return false
	}
	start, _ := d.settings.Get("notifications.dndStart")
	end, _ := d.settings.Get("notifications.dndEnd")
	return InDNDWindow(time.Now(), start, end)
}

// NotificationsSuppressed 报告通知是否被总开关或免打扰压制。
func (d *Desktop) NotificationsSuppressed() bool {
	return !d.settings.Bool("notifications.enabled") || d.inDND()
}

// SetSyncState 更新托盘上的同步状态提示。
func (d *Desktop) SetSyncState(state string) {
	d.syncState = state
	if d.tray != nil {
		if icon := d.trayVisualIcon(); len(icon) > 0 {
			d.tray.SetIcon(icon)
		}
		d.tray.SetTooltip(d.trayTooltip())
	}
	d.writeRuntimeStatus()
}

func (d *Desktop) trayTooltip() string {
	text := tr(d.Language(), "trayTooltip")
	if d.syncState == "error" {
		text += " · " + tr(d.Language(), "syncError")
	}
	return text
}

// Apply 让设置变更立即生效。返回错误时由设置服务负责回滚。
func (d *Desktop) Apply(keys []string) error {
	for _, key := range keys {
		switch {
		case key == "window.alwaysOnTop":
			d.applyAlwaysOnTop()
		case key == "appearance.zoom" && d.Window != nil:
			d.Window.SetZoom(float64(d.settings.Int("appearance.zoom")))
		case len(key) > 10 && key[:10] == "shortcuts.":
			if err := d.registerShortcuts(); err != nil {
				return err
			}
		case key == "general.language":
			d.CreateTray()
		case key == "general.startAtLogin":
			d.applyAutostart()
		}
	}
	return nil
}

// ApplyAll 在启动时应用全部设置。
func (d *Desktop) ApplyAll() {
	d.applyAlwaysOnTop()
	d.applyStartupState()
}

// Platform 返回运行时平台标识。
func (d *Desktop) Platform() string {
	return runtime.GOOS
}
