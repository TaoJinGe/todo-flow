package sync

import (
	"time"

	"github.com/TaoJinGe/todo-flow/app/platform"
)

// StartAuto 启动自动同步循环。设置变化会在下一轮读取时生效。
func (e *Engine) StartAuto() {
	e.autoOnce.Do(func() {
		go func() {
			failures := 0
			for {
				if !e.settings.Bool("sync.enabled") || !e.settings.Bool("sync.autoSync") ||
					platform.LoadSecret("sync.access_token") == "" {
					time.Sleep(20 * time.Second)
					continue
				}
				interval := e.settings.Int("sync.intervalSeconds")
				if interval < 30 {
					interval = 30
				}
				if _, err := e.SyncNow(); err != nil {
					failures++
					// 首次失败 10 秒后重试，指数退避至 300 秒上限。
					seconds := 10 * (1 << minInt(failures-1, 5))
					if seconds > 300 {
						seconds = 300
					}
					time.Sleep(time.Duration(seconds) * time.Second)
					continue
				}
				failures = 0
				time.Sleep(time.Duration(interval) * time.Second)
			}
		}()
	})
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
