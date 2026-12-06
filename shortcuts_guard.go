package main

import (
	"strings"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/service"
	"github.com/TaoJinGe/todo-flow/app/settings"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// ensureShortcuts 在启动时检查全局快捷键是否注册成功。
// 若用户配置冲突导致全部注册失败，回退到默认组合键并通知用户，避免软件无法呼出。
func ensureShortcuts(desktop *platform.Desktop, settingsStore *store.SettingsStore,
	settingsService *service.SettingsService, hub *core.Hub) {
	if desktop == nil || !settingsStore.Bool("shortcuts.enabled") {
		return
	}
	if len(desktop.RegisteredShortcuts()) > 0 {
		return
	}
	defaults := map[string]string{}
	for _, item := range settings.Items {
		if strings.HasPrefix(item.Key, "shortcuts.global.") {
			defaults[item.Key] = item.Default
		}
	}
	if len(defaults) == 0 {
		return
	}
	if err := settingsService.SetMany(defaults); err != nil {
		hub.Emit(core.EventShortcutFailed, "全局快捷键注册失败，且默认组合键也不可用: "+err.Error())
		return
	}
	hub.Emit(core.EventShortcutFailed, "检测到快捷键冲突，已恢复默认组合键")
}
