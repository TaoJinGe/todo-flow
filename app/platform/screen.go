package platform

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// moveToCurrentMonitor 把窗口移动到鼠标所在显示器并居中。
func (d *Desktop) moveToCurrentMonitor() {
	if d.Window == nil {
		return
	}
	x, y, ok := cursorPosition()
	if !ok {
		return
	}
	screens := d.App.Screen.GetAll()
	var target *application.Screen
	for _, screen := range screens {
		bounds := screen.Bounds
		if x >= bounds.X && x < bounds.X+bounds.Width && y >= bounds.Y && y < bounds.Y+bounds.Height {
			target = screen
			break
		}
	}
	if target == nil {
		return
	}
	width, height := d.Window.Size()
	bounds := target.Bounds
	posX := bounds.X + (bounds.Width-width)/2
	posY := bounds.Y + (bounds.Height-height)/2
	if posX < bounds.X {
		posX = bounds.X
	}
	if posY < bounds.Y {
		posY = bounds.Y
	}
	d.Window.SetPosition(posX, posY)
}
