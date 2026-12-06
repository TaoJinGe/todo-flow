package service

import (
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/sync"
)

// SyncService 暴露账号与同步操作。
type SyncService struct {
	engine   *sync.Engine
	settings *store.SettingsStore
	hub      *core.Hub
}

// NewSyncService 创建同步服务。
func NewSyncService(engine *sync.Engine, settings *store.SettingsStore, hub *core.Hub) *SyncService {
	return &SyncService{engine: engine, settings: settings, hub: hub}
}

// Login 登录自建服务器账号，登录后立即在后台推送本地数据。
func (s *SyncService) Login(serverURL, email, password, deviceName string) error {
	if deviceName == "" {
		deviceName = defaultDeviceName()
	}
	if err := s.engine.Login(serverURL, email, password, deviceName); err != nil {
		return err
	}
	s.engine.StartAuto()
	go func() { _, _ = s.engine.SyncNow() }()
	return nil
}

// Register 注册账号。
func (s *SyncService) Register(serverURL, email, password, deviceName string) error {
	if deviceName == "" {
		deviceName = defaultDeviceName()
	}
	if err := s.engine.Register(serverURL, email, password, deviceName); err != nil {
		return err
	}
	s.engine.StartAuto()
	go func() { _, _ = s.engine.SyncNow() }()
	return nil
}

// Logout 退出登录，本地数据保留。
func (s *SyncService) Logout() error {
	return s.engine.Logout()
}

// Status 返回同步状态。
func (s *SyncService) Status() model.SyncStatus {
	return s.engine.Status()
}

// SyncNow 立即同步。
func (s *SyncService) SyncNow() (int, error) {
	return s.engine.SyncNow()
}

// TestConnection 检查服务器地址是否可用。
func (s *SyncService) TestConnection(serverURL string) error {
	return sync.NewClient(serverURL).Health()
}

// Devices 返回已登录设备。
func (s *SyncService) Devices() ([]sync.Device, error) {
	return s.engine.Devices()
}

// RevokeDevice 吊销设备。
func (s *SyncService) RevokeDevice(id string) error {
	return s.engine.RevokeDevice(id)
}

// SetAutoSync 调整自动同步开关与频率。
func (s *SyncService) SetAutoSync(enabled bool, intervalSeconds int) error {
	values := map[string]string{"sync.autoSync": boolString(enabled)}
	if intervalSeconds >= 30 {
		values["sync.intervalSeconds"] = itoa(intervalSeconds)
	}
	return s.settings.SetMany(values)
}

func defaultDeviceName() string {
	host, err := platform.Hostname()
	if err != nil || host == "" {
		return "Todo Flow Desktop"
	}
	return host
}

func boolString(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}
