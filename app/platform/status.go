package platform

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// runtimeStatus 记录进程级能力初始化结果，便于诊断与自动化验证。
type runtimeStatus struct {
	Version      string            `json:"version"`
	Platform     string            `json:"platform"`
	TrayReady    bool              `json:"trayReady"`
	SyncState    string            `json:"syncState"`
	TrayMenu     []string          `json:"trayMenu"`
	TrayLanguage string            `json:"trayLanguage"`
	Shortcuts    map[string]string `json:"shortcuts"`
	StartedAt    string            `json:"startedAt"`
	WindowAlive  bool              `json:"windowAlive"`
}

// writeRuntimeStatus 把运行时能力状态写到数据目录，供诊断与 CLI 查询。
func (d *Desktop) writeRuntimeStatus() {
	if d.dataDir == "" {
		return
	}
	status := runtimeStatus{
		Version:      Version,
		Platform:     d.Platform(),
		TrayReady:    d.tray != nil,
		SyncState:    d.syncState,
		TrayMenu:     d.trayMenuLabels(),
		TrayLanguage: d.trayLang,
		Shortcuts:    d.RegisteredShortcuts(),
		StartedAt:    time.Now().UTC().Format(time.RFC3339),
		WindowAlive:  d.Window != nil,
	}
	raw, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(d.dataDir, 0o755)
	_ = os.WriteFile(filepath.Join(d.dataDir, "runtime-status.json"), raw, 0o600)
}
