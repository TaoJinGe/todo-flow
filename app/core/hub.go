// Package core 存放跨模块共享的应用运行时能力（事件广播等）。
package core

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 前端监听的事件名。新增事件必须同步 docs/flow-tree 索引。
const (
	EventTasksChanged    = "tasks:changed"
	EventListsChanged    = "lists:changed"
	EventTagsChanged     = "tags:changed"
	EventSettingsChanged = "settings:changed"
	EventNavigate        = "app:navigate"
	EventQuickAdd        = "app:quick-add"
	EventSyncStatus      = "sync:status"
	EventNotify          = "app:notify"
	EventReminderFired   = "reminder:fired"
	EventBeforeQuit      = "app:before-quit"
	EventCloseRequest    = "app:close-request"
	EventVisibility      = "app:visibility"
	EventShortcutFailed  = "shortcut:failed"
)

// Hub 持有应用实例并向所有窗口广播事件。
type Hub struct {
	App *application.App
	mu  sync.RWMutex
}

// NewHub 创建事件中心。
func NewHub() *Hub {
	return &Hub{}
}

// SetApp 在应用创建后注入实例。
func (h *Hub) SetApp(app *application.App) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.App = app
}

// Emit 广播事件；应用尚未创建时安全忽略。
func (h *Hub) Emit(name string, data any) {
	h.mu.RLock()
	app := h.App
	h.mu.RUnlock()
	if app == nil {
		return
	}
	app.Event.Emit(name, data)
}

// TasksChanged 通知前端任务数据已变化。
func (h *Hub) TasksChanged() { h.Emit(EventTasksChanged, nil) }

// ListsChanged 通知前端清单数据已变化。
func (h *Hub) ListsChanged() { h.Emit(EventListsChanged, nil) }

// TagsChanged 通知前端标签数据已变化。
func (h *Hub) TagsChanged() { h.Emit(EventTagsChanged, nil) }

// SettingsChanged 通知前端设置已变化。
func (h *Hub) SettingsChanged(keys []string) { h.Emit(EventSettingsChanged, keys) }

// Navigate 让前端跳转到指定路由。
func (h *Hub) Navigate(route string) { h.Emit(EventNavigate, route) }

// QuickAdd 让前端打开快速添加弹层。
func (h *Hub) QuickAdd() { h.Emit(EventQuickAdd, nil) }

// Notify 在前端展示一条应用内提示。
func (h *Hub) Notify(message string) { h.Emit(EventNotify, message) }
