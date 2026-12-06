package platform

import "os"

// Hostname 返回当前设备名，用于同步设备识别与设置中心展示。
func Hostname() (string, error) {
	return os.Hostname()
}
