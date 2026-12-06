package platform

import (
	"fmt"
)

// shortcutDef 描述一个可配置的全局快捷键。
type shortcutDef struct {
	action  string
	setting string
	handler func()
}

func (d *Desktop) definitions() []shortcutDef {
	return []shortcutDef{
		{action: "toggleMain", setting: "shortcuts.global.toggleMain", handler: func() { d.ToggleWindow() }},
		{action: "quickAdd", setting: "shortcuts.global.quickAdd", handler: func() {
			d.ShowWindow()
			d.hub.QuickAdd()
		}},
		{action: "inbox", setting: "shortcuts.global.inbox", handler: func() {
			d.ShowWindow()
			d.hub.Navigate("/inbox")
		}},
		{action: "today", setting: "shortcuts.global.today", handler: func() {
			d.ShowWindow()
			d.hub.Navigate("/today")
		}},
		{action: "search", setting: "shortcuts.global.search", handler: func() {
			d.ShowWindow()
			d.hub.Navigate("/search")
		}},
		{action: "settings", setting: "shortcuts.global.settings", handler: func() {
			d.ShowWindow()
			d.hub.Navigate("/settings")
		}},
	}
}

func (d *Desktop) handlerFor(action string) func() {
	for _, def := range d.definitions() {
		if def.action == action {
			return def.handler
		}
	}
	return func() {}
}

// registerShortcuts 先注册新组合键，失败时回滚到上一组可用配置。
func (d *Desktop) registerShortcuts() error {
	d.shortcutMu.Lock()
	defer d.shortcutMu.Unlock()

	defs := d.definitions()
	next := map[string]string{}
	if d.settings.Bool("shortcuts.enabled") {
		for _, def := range defs {
			accel, err := d.settings.Get(def.setting)
			if err != nil || accel == "" {
				continue
			}
			for action, other := range next {
				if other == accel {
					return fmt.Errorf("快捷键 %s 与 %s 冲突", accel, action)
				}
			}
			next[def.action] = accel
		}
	}

	for _, accel := range d.lastShortcuts {
		_ = d.App.GlobalShortcut.Unregister(accel)
	}
	registered := map[string]string{}
	for _, def := range defs {
		accel, ok := next[def.action]
		if !ok {
			continue
		}
		if err := d.App.GlobalShortcut.Register(accel, def.handler); err != nil {
			for _, done := range registered {
				_ = d.App.GlobalShortcut.Unregister(done)
			}
			for action, old := range d.lastShortcuts {
				_ = d.App.GlobalShortcut.Register(old, d.handlerFor(action))
			}
			return fmt.Errorf("快捷键 %s 注册失败（可能已被其它程序占用）: %w", accel, err)
		}
		registered[def.action] = accel
	}
	d.lastShortcuts = registered
	d.writeRuntimeStatus()
	return nil
}

// RegisteredShortcuts 返回当前已注册的快捷键，供设置中心展示。
func (d *Desktop) RegisteredShortcuts() map[string]string {
	out := map[string]string{}
	for k, v := range d.lastShortcuts {
		out[k] = v
	}
	return out
}

// ValidateShortcut 检查组合键是否可被解析且未被占用。
func (d *Desktop) ValidateShortcut(accel string) error {
	if accel == "" {
		return nil
	}
	for _, current := range d.lastShortcuts {
		if current == accel {
			return nil
		}
	}
	err := d.App.GlobalShortcut.Register(accel, func() {})
	if err != nil {
		return fmt.Errorf("该快捷键不可用: %w", err)
	}
	return d.App.GlobalShortcut.Unregister(accel)
}
