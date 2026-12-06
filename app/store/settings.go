// Package store 实现 SQLite 数据访问层，每个文件只负责一个业务实体。
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/settings"
)

// SettingsStore 负责设置的读写、校验与默认值合并。
type SettingsStore struct {
	db      *db.DB
	changes *ChangeStore
}

// NewSettingsStore 创建设置仓储。
func NewSettingsStore(d *db.DB, changes *ChangeStore) *SettingsStore {
	return &SettingsStore{db: d, changes: changes}
}

// All 返回全部设置，未存储的键使用默认值。
func (s *SettingsStore) All() (map[string]string, error) {
	out := settings.Defaults()
	rows, err := s.db.SQL.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		if settings.IsKnown(k) {
			out[k] = v
		}
	}
	return out, rows.Err()
}

// Get 读取单个设置，未知键返回错误。
func (s *SettingsStore) Get(key string) (string, error) {
	if !settings.IsKnown(key) {
		return "", fmt.Errorf("未知设置项: %s", key)
	}
	var v string
	err := s.db.SQL.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return settings.ByKey()[key].Default, nil
	}
	if err != nil {
		return "", err
	}
	return v, nil
}

// Set 校验并写入单个设置，同时记录变更供同步。
func (s *SettingsStore) Set(key, value string) error {
	return s.SetMany(map[string]string{key: value})
}

// SetMany 在单个事务内写入多个设置；任一校验失败则整体不生效。
func (s *SettingsStore) SetMany(values map[string]string) error {
	items := settings.ByKey()
	for key, value := range values {
		item, ok := items[key]
		if !ok {
			return fmt.Errorf("未知设置项: %s", key)
		}
		if err := ValidateValue(item.Type, value); err != nil {
			return fmt.Errorf("设置项 %s 的值无效: %w", key, err)
		}
	}
	now := db.Now()
	err := s.db.Tx(func(tx *sql.Tx) error {
		for key, value := range values {
			if _, err := tx.Exec(`INSERT INTO settings(key, value, updated_at) VALUES(?, ?, ?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
				key, value, now); err != nil {
				return err
			}
			if items[key].Scope == settings.ScopeSynced {
				payload, _ := json.Marshal(map[string]string{"key": key, "value": value})
				if err := s.changes.Add(tx, "setting", key, "upsert", string(payload)); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return err
}

// Reset 恢复指定键的默认值（删除存储值）。
func (s *SettingsStore) Reset(keys []string) error {
	items := settings.ByKey()
	err := s.db.Tx(func(tx *sql.Tx) error {
		for _, key := range keys {
			if _, ok := items[key]; !ok {
				continue
			}
			if _, err := tx.Exec(`DELETE FROM settings WHERE key = ?`, key); err != nil {
				return err
			}
			if items[key].Scope == settings.ScopeSynced {
				payload, _ := json.Marshal(map[string]string{"key": key, "value": items[key].Default})
				if err := s.changes.Add(tx, "setting", key, "upsert", string(payload)); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return err
}

// ResetAll 恢复全部默认值，不删除任何任务数据。
func (s *SettingsStore) ResetAll() error {
	keys := make([]string, 0, len(settings.Items))
	for _, it := range settings.Items {
		keys = append(keys, it.Key)
	}
	if _, err := s.db.SQL.Exec(`DELETE FROM settings`); err != nil {
		return err
	}
	return s.Reset(keys)
}

// ValidateValue 按设置类型校验值。
func ValidateValue(typ, value string) error {
	switch typ {
	case "boolean":
		if value != "true" && value != "false" {
			return fmt.Errorf("需要 true 或 false")
		}
	case "number":
		if _, err := strconv.ParseFloat(value, 64); err != nil {
			return fmt.Errorf("需要数字")
		}
	case "json":
		var v any
		if err := json.Unmarshal([]byte(value), &v); err != nil {
			return fmt.Errorf("需要合法 JSON")
		}
	}
	return nil
}

// Bool 读取布尔设置。
func (s *SettingsStore) Bool(key string) bool {
	v, err := s.Get(key)
	return err == nil && v == "true"
}

// Int 读取数字设置。
func (s *SettingsStore) Int(key string) int {
	v, err := s.Get(key)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

// Duration 读取秒数并转换为 time.Duration。
func (s *SettingsStore) Duration(key string) time.Duration {
	return time.Duration(s.Int(key)) * time.Second
}
