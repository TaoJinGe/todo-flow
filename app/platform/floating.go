package platform

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// OpenFloatingFocus 打开（或复用）专注悬浮窗。
func (d *Desktop) OpenFloatingFocus() {
	if d.focusWin != nil {
		d.focusWin.Show()
		d.focusWin.Focus()
		return
	}
	win := d.App.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "focus-floating",
		Title:            "Todo Flow Focus",
		Width:            280,
		Height:           170,
		MinWidth:         240,
		MinHeight:        150,
		DisableResize:    true,
		AlwaysOnTop:      true,
		URL:              "/#/focus-floating",
		BackgroundColour: application.NewRGB(23, 26, 33),
	})
	d.focusWin = win
	win.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) {
		// 允许关闭，下一次打开时重新创建。
		d.focusWin = nil
	})
}

// CloseFloatingFocus 关闭专注悬浮窗。
func (d *Desktop) CloseFloatingFocus() {
	if d.focusWin == nil {
		return
	}
	win := d.focusWin
	d.focusWin = nil
	win.Close()
}

// FloatingFocusOpen 报告悬浮窗是否打开。
func (d *Desktop) FloatingFocusOpen() bool {
	return d.focusWin != nil
}
