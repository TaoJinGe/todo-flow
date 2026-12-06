package service

import (
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/settings"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// SettingsService 暴露设置读写与 schema。设置变化的副作用通过 onChanged 回调交由平台层处理。
type SettingsService struct {
	store     *store.SettingsStore
	hub       *core.Hub
	onChanged func(keys []string) error
}

// NewSettingsService 创建设置服务。onChanged 返回错误时应回滚本次写入。
func NewSettingsService(st *store.SettingsStore, hub *core.Hub, onChanged func(keys []string) error) *SettingsService {
	return &SettingsService{store: st, hub: hub, onChanged: onChanged}
}

// Schema 返回全部设置项的元信息与默认值。
func (s *SettingsService) Schema() []settings.Item {
	return settings.Items
}

// All 返回全部设置当前值。
func (s *SettingsService) All() (map[string]string, error) {
	return s.store.All()
}

// Set 写入单个设置。
func (s *SettingsService) Set(key, value string) error {
	return s.SetMany(map[string]string{key: value})
}

// SetMany 批量写入设置并立即生效；生效失败时回滚到写入前的值。
func (s *SettingsService) SetMany(values map[string]string) error {
	previous, err := s.snapshotKeys(values)
	if err != nil {
		return err
	}
	if err := s.store.SetMany(values); err != nil {
		return err
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	if s.onChanged != nil {
		if err := s.onChanged(keys); err != nil {
			_ = s.store.SetMany(previous)
			_ = s.onChanged(keys)
			return err
		}
	}
	s.hub.SettingsChanged(keys)
	return nil
}

func (s *SettingsService) snapshotKeys(values map[string]string) (map[string]string, error) {
	all, err := s.store.All()
	if err != nil {
		return nil, err
	}
	previous := map[string]string{}
	for key := range values {
		previous[key] = all[key]
	}
	return previous, nil
}

// Reset 恢复指定设置项的默认值。
func (s *SettingsService) Reset(keys []string) error {
	previous := map[string]string{}
	all, err := s.store.All()
	if err != nil {
		return err
	}
	for _, key := range keys {
		previous[key] = all[key]
	}
	if err := s.store.Reset(keys); err != nil {
		return err
	}
	if s.onChanged != nil {
		if err := s.onChanged(keys); err != nil {
			_ = s.store.SetMany(previous)
			_ = s.onChanged(keys)
			return err
		}
	}
	s.hub.SettingsChanged(keys)
	return nil
}

// ResetAll 恢复全部默认设置，不删除任何任务数据。
func (s *SettingsService) ResetAll() error {
	previous, err := s.store.All()
	if err != nil {
		return err
	}
	if err := s.store.ResetAll(); err != nil {
		return err
	}
	keys := make([]string, 0, len(settings.Items))
	for _, it := range settings.Items {
		keys = append(keys, it.Key)
	}
	if s.onChanged != nil {
		if err := s.onChanged(keys); err != nil {
			_ = s.store.SetMany(previous)
			_ = s.onChanged(keys)
			return err
		}
	}
	s.hub.SettingsChanged(keys)
	return nil
}

// Get 读取单个设置值。
func (s *SettingsService) Get(key string) (string, error) {
	return s.store.Get(key)
}

// ApplyNow 供平台层在启动时应用全部设置。
func (s *SettingsService) ApplyNow() {
	keys := make([]string, 0, len(settings.Items))
	for _, it := range settings.Items {
		keys = append(keys, it.Key)
	}
	if s.onChanged != nil {
		_ = s.onChanged(keys)
	}
}

// SettingItem 兼容前端直接使用 model 类型。
type SettingItem = model.SettingItem
