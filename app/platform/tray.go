package platform

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// CreateTray 创建或重建系统托盘菜单（语言变化时重建）。
func (d *Desktop) CreateTray() {
	lang := d.Language()
	// 语言未变时不重建：启动阶段 ApplyNow 会把所有设置键过一遍（含 general.language），
	// 而窗口创建时已经建过托盘。Wails 的托盘注册延迟到 app.Run，
	// 先 Destroy 再 New 会遗留一个移除不掉的图标，表现为托盘同时出现两个 logo。
	if d.tray != nil && d.trayLang == lang {
		return
	}
	if d.tray != nil {
		d.tray.Destroy()
		d.tray = nil
	}
	d.trayLang = lang

	tray := d.App.SystemTray.New()
	if icon := d.trayVisualIcon(); len(icon) > 0 {
		tray.SetIcon(icon)
	}
	tray.SetTooltip(d.trayTooltip())

	menu := d.App.NewMenu()
	menu.Add(tr(lang, "open")).OnClick(func(*application.Context) {
		d.ShowWindow()
	})
	menu.Add(tr(lang, "hide")).OnClick(func(*application.Context) {
		d.HideWindow()
	})
	menu.AddSeparator()
	menu.Add(tr(lang, "quickAdd")).OnClick(func(*application.Context) {
		d.ShowWindow()
		d.hub.QuickAdd()
	})
	menu.Add(tr(lang, "today")).OnClick(func(*application.Context) {
		d.ShowWindow()
		d.hub.Navigate("/today")
	})
	menu.Add(tr(lang, "settings")).OnClick(func(*application.Context) {
		d.ShowWindow()
		d.hub.Navigate("/settings")
	})
	menu.AddSeparator()
	menu.Add(tr(lang, "sync")).OnClick(func(*application.Context) {
		if d.OnSync != nil {
			d.OnSync()
		} else {
			d.hub.Navigate("/settings/sync")
		}
	})
	menu.Add(tr(lang, "checkUpdate")).OnClick(func(*application.Context) {
		if d.OnCheckUpdate != nil {
			d.OnCheckUpdate()
		} else {
			d.hub.Navigate("/settings/update")
		}
	})
	menu.AddSeparator()
	menu.Add(tr(lang, "quit")).OnClick(func(*application.Context) {
		d.RequestQuit()
	})
	tray.SetMenu(menu)
	tray.OnClick(func() {
		d.ToggleWindow()
	})
	d.tray = tray
	d.trayMenu = menu
	d.writeRuntimeStatus()
}

// RebuildTray 在语言或状态变化后重建托盘菜单。
func (d *Desktop) RebuildTray() {
	if d.tray == nil {
		return
	}
	d.CreateTray()
}

// trayVisualIcon 在同步失败时返回带红色角标的图标，其余状态使用原图标。
func (d *Desktop) trayVisualIcon() []byte {
	if d.syncState == "error" {
		if icon, err := badgedIconPNG(d.appIcon); err == nil {
			return icon
		}
	}
	return d.trayIcon
}

// trayMenuLabels 返回当前托盘菜单文案，用于运行时诊断与自动化验收。
func (d *Desktop) trayMenuLabels() []string {
	if d.trayMenu == nil {
		return nil
	}
	labels := []string{}
	for i := 0; ; i++ {
		item := d.trayMenu.ItemAt(i)
		if item == nil {
			break
		}
		labels = append(labels, item.Label())
	}
	return labels
}

// TrayAvailable 判断当前平台是否成功创建托盘。
func (d *Desktop) TrayAvailable() bool {
	return d.tray != nil
}
