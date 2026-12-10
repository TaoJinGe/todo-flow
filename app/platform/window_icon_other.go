//go:build !windows

package platform

// applyAppUserModelID 在非 Windows 平台无需声明应用标识。
func applyAppUserModelID() {}

// applyWindowIcon 在非 Windows 平台由系统按安装包元数据决定图标。
func (d *Desktop) applyWindowIcon() {}
