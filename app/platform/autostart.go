package platform

import (
	"time"
)

// applyAutostart 让系统启动项与设置保持一致。
func (d *Desktop) applyAutostart() {
	want := d.settings.Bool("general.startAtLogin")
	enabled, err := d.App.Autostart.IsEnabled()
	if err != nil {
		return
	}
	if want == enabled {
		return
	}
	if want {
		_ = d.App.Autostart.Enable()
		return
	}
	_ = d.App.Autostart.Disable()
}

// AutostartStatus 返回系统启动项的真实状态与注册位置。
func (d *Desktop) AutostartStatus() (bool, string) {
	status, err := d.App.Autostart.Status()
	if err != nil {
		return false, ""
	}
	return status.Enabled, status.Path
}

// SettingsBool 读取布尔设置（平台层内部使用）。
func (d *Desktop) SettingsBool(key string) bool {
	return d.settings.Bool(key)
}

// InDNDWindow 判断当前时间是否处于免打扰时段，支持跨午夜。
func InDNDWindow(now time.Time, start, end string) bool {
	if !validClock(start) || !validClock(end) {
		return false
	}
	current := now.Format("15:04")
	if start == end {
		return false
	}
	if start < end {
		return current >= start && current < end
	}
	return current >= start || current < end
}

func validClock(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	return s[0] >= '0' && s[0] <= '2' && s[3] >= '0' && s[3] <= '5'
}
