package sync

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// Engine 负责登录态、推送、拉取与状态维护。
type Engine struct {
	db       *db.DB
	changes  *store.ChangeStore
	syncDB   *store.SyncStore
	settings *store.SettingsStore
	hub      *core.Hub

	mu     sync.Mutex
	client *Client
	state  string
	errMsg string

	// OnStatus 在状态变化时通知平台层（托盘图标/提示），由 main 注入。
	OnStatus func(model.SyncStatus)

	autoOnce sync.Once
}

// NewEngine 创建同步引擎。
func NewEngine(d *db.DB, changes *store.ChangeStore, syncDB *store.SyncStore,
	settings *store.SettingsStore, hub *core.Hub) *Engine {
	return &Engine{db: d, changes: changes, syncDB: syncDB, settings: settings, hub: hub, state: "idle"}
}

// Login 连接服务端并保存凭据。
func (e *Engine) Login(serverURL, email, password, deviceName string) error {
	if strings.TrimSpace(serverURL) == "" || email == "" {
		return fmt.Errorf("请填写服务器地址与账号")
	}
	if err := ValidateServerURL(serverURL); err != nil {
		return err
	}
	client := NewClient(serverURL)
	if err := client.Health(); err != nil {
		return fmt.Errorf("无法连接同步服务: %w", err)
	}
	auth, err := client.Login(email, password, deviceName, platformTag())
	if err != nil {
		return err
	}
	return e.persistAuth(serverURL, email, deviceName, auth)
}

// Register 注册账号并登录。
func (e *Engine) Register(serverURL, email, password, deviceName string) error {
	if err := ValidateServerURL(serverURL); err != nil {
		return err
	}
	client := NewClient(serverURL)
	if err := client.Health(); err != nil {
		return fmt.Errorf("无法连接同步服务: %w", err)
	}
	auth, err := client.Register(email, password, deviceName, platformTag())
	if err != nil {
		return err
	}
	return e.persistAuth(serverURL, email, deviceName, auth)
}

func (e *Engine) persistAuth(serverURL, email, deviceName string, auth AuthResponse) error {
	values := map[string]string{
		"sync.enabled":    "true",
		"sync.serverURL":  strings.TrimRight(serverURL, "/"),
		"sync.email":      email,
		"sync.deviceName": deviceName,
	}
	if err := e.settings.SetMany(values); err != nil {
		return err
	}
	if err := platform.SaveSecret("sync.access_token", auth.AccessToken); err != nil {
		return err
	}
	if err := platform.SaveSecret("sync.refresh_token", auth.RefreshToken); err != nil {
		return err
	}
	e.setState("device_id", auth.DeviceID)
	e.mu.Lock()
	e.client = NewClient(serverURL)
	e.state = "idle"
	e.errMsg = ""
	e.mu.Unlock()
	e.publishStatus()
	return nil
}

// Logout 清除登录态，本地数据保持不变。
func (e *Engine) Logout() error {
	token := platform.LoadSecret("sync.access_token")
	serverURL, _ := e.settings.Get("sync.serverURL")
	if token != "" && serverURL != "" {
		// 尽力吊销服务端设备；失败不阻塞本地退出。
		_ = NewClient(serverURL).Logout(token)
	}
	_ = platform.SaveSecret("sync.access_token", "")
	_ = platform.SaveSecret("sync.refresh_token", "")
	e.setState("device_id", "")
	values := map[string]string{"sync.enabled": "false"}
	if err := e.settings.SetMany(values); err != nil {
		return err
	}
	e.mu.Lock()
	e.client = nil
	e.state = "idle"
	e.errMsg = ""
	e.mu.Unlock()
	e.publishStatus()
	return nil
}

// SyncNow 执行一次推送 + 拉取。
func (e *Engine) SyncNow() (int, error) {
	e.mu.Lock()
	if e.state == "syncing" {
		e.mu.Unlock()
		return 0, fmt.Errorf("同步正在进行中")
	}
	e.state = "syncing"
	e.errMsg = ""
	client := e.client
	e.mu.Unlock()
	e.publishStatus()

	if client == nil {
		if url, _ := e.settings.Get("sync.serverURL"); url != "" {
			client = NewClient(url)
			e.mu.Lock()
			e.client = client
			e.mu.Unlock()
		}
	}
	if client == nil {
		e.fail(fmt.Errorf("尚未登录同步账号"))
		return 0, fmt.Errorf("尚未登录同步账号")
	}
	token := platform.LoadSecret("sync.access_token")
	if token == "" {
		e.fail(fmt.Errorf("登录凭据已失效，请重新登录"))
		return 0, fmt.Errorf("登录凭据已失效，请重新登录")
	}
	pushed, err := e.push(client, token)
	if err != nil {
		e.fail(err)
		return pushed, err
	}
	pulled, err := e.pull(client, token)
	if err != nil {
		e.fail(err)
		return pushed, err
	}
	e.setState("last_sync", db.Now())
	e.mu.Lock()
	e.state = "idle"
	e.errMsg = ""
	e.mu.Unlock()
	e.hub.TasksChanged()
	e.publishStatus()
	return pushed + pulled, nil
}

func (e *Engine) fail(err error) {
	e.mu.Lock()
	e.state = "error"
	e.errMsg = err.Error()
	e.mu.Unlock()
	e.publishStatus()
}

// Status 返回当前同步状态。
func (e *Engine) Status() model.SyncStatus {
	e.mu.Lock()
	state, errMsg := e.state, e.errMsg
	e.mu.Unlock()
	serverURL, _ := e.settings.Get("sync.serverURL")
	account, _ := e.settings.Get("sync.email")
	deviceName, _ := e.settings.Get("sync.deviceName")
	pending, _ := e.changes.Count()
	status := model.SyncStatus{
		Enabled:        e.settings.Bool("sync.enabled"),
		LoggedIn:       platform.LoadSecret("sync.access_token") != "",
		ServerURL:      serverURL,
		Account:        account,
		DeviceName:     deviceName,
		LastSyncAt:     e.getState("last_sync"),
		PendingChanges: pending,
		State:          state,
		LastError:      errMsg,
	}
	if !status.Enabled {
		status.State = "disabled"
	}
	return status
}

// Devices 返回登录账号的设备列表。
func (e *Engine) Devices() ([]Device, error) {
	serverURL, _ := e.settings.Get("sync.serverURL")
	token := platform.LoadSecret("sync.access_token")
	if serverURL == "" || token == "" {
		return nil, fmt.Errorf("尚未登录同步账号")
	}
	return NewClient(serverURL).Devices(token)
}

// RevokeDevice 吊销指定设备。
func (e *Engine) RevokeDevice(id string) error {
	serverURL, _ := e.settings.Get("sync.serverURL")
	token := platform.LoadSecret("sync.access_token")
	return NewClient(serverURL).RevokeDevice(token, id)
}

func (e *Engine) publishStatus() {
	status := e.Status()
	e.hub.Emit(core.EventSyncStatus, status)
	if e.OnStatus != nil {
		e.OnStatus(status)
	}
}

func (e *Engine) getState(key string) string {
	var v string
	if err := e.db.SQL.QueryRow(`SELECT value FROM sync_state WHERE key = ?`, key).Scan(&v); err != nil {
		return ""
	}
	return v
}

func (e *Engine) setState(key, value string) {
	_, _ = e.db.SQL.Exec(`INSERT INTO sync_state(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
}

func (e *Engine) getCursor() int64 {
	raw := e.getState("sync_cursor")
	var n int64
	_, _ = fmt.Sscanf(raw, "%d", &n)
	return n
}

func (e *Engine) setCursor(seq int64) {
	e.setState("sync_cursor", fmt.Sprintf("%d", seq))
}

func changeTimestamp(c model.Change) string {
	var probe struct {
		UpdatedAt string `json:"updatedAt"`
	}
	if json.Unmarshal([]byte(c.Payload), &probe) == nil && probe.UpdatedAt != "" {
		return probe.UpdatedAt
	}
	return c.CreatedAt
}

func platformTag() string {
	return platform.RuntimeOS() + "-" + platform.RuntimeArch()
}
