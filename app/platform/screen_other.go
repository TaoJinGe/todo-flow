//go:build !windows

package platform

// cursorPosition 在非 Windows 平台暂不可用，调用方会回退到默认窗口位置。
func cursorPosition() (int, int, bool) {
	return 0, 0, false
}
