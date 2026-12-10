package main

import (
	"log/slog"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// buildOptions 组装 Wails 应用配置；单实例开关来自用户设置。
func buildOptions(singleInstance bool, services []application.Service, onSecondInstance func(), onShutdown func()) application.Options {
	options := application.Options{
		Name:        "Todo Flow",
		Description: "离线优先的待办事项与个人时间管理软件",
		LogLevel:    slog.LevelInfo,
		// 与托盘、任务栏、界面内 logo 同源：都是 build/appicon.png（由 assets/logo.svg 渲染而来）。
		Icon:     appIcon,
		Services: services,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		Linux:   application.LinuxOptions{DisableQuitOnLastWindowClosed: true},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		OnShutdown: onShutdown,
	}
	// 仅开发诊断：TF_DEBUG_CDP=1 时开放 WebView2 调试端口，便于自动化验收。
	if os.Getenv("TF_DEBUG_CDP") == "1" {
		options.Windows.AdditionalBrowserArgs = []string{"--remote-debugging-port=9222"}
	}
	if singleInstance {
		options.SingleInstance = &application.SingleInstanceOptions{
			UniqueID: "com.todoflow.app",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if onSecondInstance != nil {
					onSecondInstance()
				}
			},
		}
	}
	return options
}
