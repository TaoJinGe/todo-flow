package platform

import (
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
)

func (d *Desktop) scheduleStateSave() {
	if !d.settings.Bool("window.rememberSize") && !d.settings.Bool("window.rememberPosition") {
		return
	}
	if d.saveTimer != nil {
		d.saveTimer.Stop()
	}
	d.saveTimer = time.AfterFunc(600*time.Millisecond, d.SaveWindowState)
}

// SaveWindowState 立即保存窗口几何状态。
func (d *Desktop) SaveWindowState() {
	if d.Window == nil {
		return
	}
	x, y := d.Window.Position()
	w, h := d.Window.Size()
	d.state.save(windowState{X: x, Y: y, Width: w, Height: h, Maximised: d.Window.IsMaximised(), Valid: true})
}

// ShowWindow 显示并激活窗口，保留原有前端状态。
func (d *Desktop) ShowWindow() {
	if d.Window == nil {
		return
	}
	if d.Window.IsMinimised() {
		d.Window.UnMinimise()
	}
	if d.settings.Bool("window.showOnCurrentMonitor") {
		d.moveToCurrentMonitor()
	}
	d.Window.Show()
	// 首次显示后再补一次窗口图标：此时窗口已可被 EnumWindows 找到，任务栏才能拿到。
	d.applyWindowIcon()
	if d.settings.Bool("window.activateOnShow") {
		d.Window.Focus()
	}
	d.hub.Emit(core.EventVisibility, true)
}

// HideWindow 隐藏窗口到托盘，不退出进程。
func (d *Desktop) HideWindow() {
	if d.Window == nil {
		return
	}
	d.Window.Hide()
	d.hub.Emit(core.EventVisibility, false)
}

// ToggleWindow 按“前台则隐藏、后台则置前”的规则切换。
func (d *Desktop) ToggleWindow() {
	if d.Window == nil {
		return
	}
	if d.Window.IsVisible() && d.Window.IsFocused() {
		d.HideWindow()
		return
	}
	d.ShowWindow()
}

// IsWindowVisible 判断主窗口是否可见。
func (d *Desktop) IsWindowVisible() bool {
	return d.Window != nil && d.Window.IsVisible()
}
