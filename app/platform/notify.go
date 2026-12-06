package platform

import (
	"github.com/gen2brain/beeep"
)

// NotifySystem 发送系统通知。icon 为可选图标字节，跨平台由 beeep 处理。
func NotifySystem(title, body string, icon []byte) error {
	var payload any = icon
	if len(icon) == 0 {
		payload = ""
	}
	return beeep.Notify(title, body, payload)
}

// PlaySound 播放默认提醒音。
func PlaySound() error {
	return beeep.Beep(880, 180)
}

// PlaySoundNamed 按设置选择提示音音高，三种选项有真实差异。
func PlaySoundNamed(name string) error {
	switch name {
	case "chime":
		return beeep.Beep(1046, 160)
	case "bell":
		return beeep.Beep(660, 220)
	default:
		return beeep.Beep(880, 180)
	}
}

// PlayAlert 播放更明显的提醒音（用于专注结束）。
func PlayAlert() error {
	return beeep.Alert("Todo Flow", "Time is up", nil)
}
