package platform

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// CreateTray 创建或重建系统托盘菜单（语言变化时重建）。
func (d *Desktop) CreateTray() {
	if d.tray != nil {
		d.tray.Destroy()
		d.tray = nil
	}
	lang := d.Language()
	tray := d.App.SystemTray.New()
	if len(d.trayIcon) > 0 {
		tray.SetIcon(d.trayIcon)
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
	d.writeRuntimeStatus()
	d.trayMenu = menu
}

// RebuildTray 在语言或状态变化后重建托盘菜单。
func (d *Desktop) RebuildTray() {
	if d.tray == nil {
		return
	}
	d.CreateTray()
}

// TrayAvailable 判断当前平台是否成功创建托盘。
func (d *Desktop) TrayAvailable() bool {
	return d.tray != nil
}
