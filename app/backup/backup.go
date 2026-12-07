package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// Manager 管理 SQLite 备份文件。
type Manager struct {
	db       *db.DB
	settings *store.SettingsStore
	dataDir  string
}

// NewManager 创建备份管理器。
func NewManager(d *db.DB, settings *store.SettingsStore, dataDir string) *Manager {
	return &Manager{db: d, settings: settings, dataDir: dataDir}
}

// Dir 返回备份目录（可在设置中自定义）。
func (m *Manager) Dir() string {
	dir, _ := m.settings.Get("data.backupDir")
	if strings.TrimSpace(dir) != "" {
		return dir
	}
	return filepath.Join(m.dataDir, "backups")
}

// Snapshot 创建一致性快照并返回文件路径。
func (m *Manager) Snapshot() (string, error) {
	dir := m.Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("无法创建备份目录: %w", err)
	}
	name := "todoflow-" + time.Now().Format("20060102-150405") + ".db"
	target := filepath.Join(dir, name)
	for i := 1; exists(target); i++ {
		target = filepath.Join(dir, strings.TrimSuffix(name, ".db")+fmt.Sprintf("-%d.db", i))
	}
	quoted := strings.ReplaceAll(target, "'", "''")
	if _, err := m.db.SQL.Exec(`VACUUM INTO '` + quoted + `'`); err != nil {
		return "", fmt.Errorf("创建备份失败: %w", err)
	}
	m.setState("last_backup", db.Now())
	if err := m.Prune(); err != nil {
		return target, err
	}
	return target, nil
}

// List 返回备份文件列表（按时间倒序）。
func (m *Manager) List() ([]BackupFile, error) {
	entries, err := os.ReadDir(m.Dir())
	if err != nil {
		if os.IsNotExist(err) {
			return []BackupFile{}, nil
		}
		return nil, err
	}
	out := []BackupFile{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "todoflow-") || !strings.HasSuffix(entry.Name(), ".db") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupFile{
			Path:      filepath.Join(m.Dir(), entry.Name()),
			Name:      entry.Name(),
			Size:      info.Size(),
			CreatedAt: info.ModTime().UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out, nil
}

// Prune 按保留数量清理旧备份。
func (m *Manager) Prune() error {
	keep := m.settings.Int("data.backupKeep")
	if keep <= 0 {
		keep = 10
	}
	files, err := m.List()
	if err != nil {
		return err
	}
	for i := keep; i < len(files); i++ {
		_ = os.Remove(files[i].Path)
	}
	return nil
}

// LastBackupAt 返回最近一次备份时间。
func (m *Manager) LastBackupAt() string {
	return m.getState("last_backup")
}

// AutoBackupIfDue 在自动备份开启且超过周期时执行备份。
func (m *Manager) AutoBackupIfDue() (string, error) {
	if !m.settings.Bool("data.autoBackup") {
		return "", nil
	}
	hours := m.settings.Int("data.backupIntervalHours")
	if hours <= 0 {
		hours = 24
	}
	last := m.LastBackupAt()
	if last != "" {
		if t, err := time.Parse(time.RFC3339, last); err == nil {
			if time.Since(t) < time.Duration(hours)*time.Hour {
				return "", nil
			}
		}
	}
	return m.Snapshot()
}

// Verify 校验备份文件是否可用。
func (m *Manager) Verify(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("备份文件不存在")
	}
	probe, err := db.OpenReadOnly(path)
	if err != nil {
		return fmt.Errorf("备份文件无法打开: %w", err)
	}
	defer probe.Close()
	result, err := probe.IntegrityCheck()
	if err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("备份文件完整性检查失败: %s", result)
	}
	var count int
	if err := probe.SQL.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='tasks'`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("备份文件缺少任务表")
	}
	return nil
}

// Restore 用备份替换当前数据库。恢复前会为当前数据再创建一份备份。
func (m *Manager) Restore(path string) error {
	source, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("备份路径无效: %w", err)
	}
	current, err := filepath.Abs(m.db.Path)
	if err != nil {
		return fmt.Errorf("数据库路径无效: %w", err)
	}
	if sameFile(source, current) {
		return fmt.Errorf("不能用当前数据库作为恢复源")
	}
	backupDir, err := filepath.Abs(m.Dir())
	if err != nil {
		return fmt.Errorf("备份目录无效: %w", err)
	}
	if _, err := util.SafeJoin(backupDir, source); err != nil {
		return fmt.Errorf("只能恢复备份目录中的快照")
	}
	name := filepath.Base(source)
	if !strings.HasPrefix(name, "todoflow-") || !strings.HasSuffix(name, ".db") {
		return fmt.Errorf("不是 Todo Flow 备份文件")
	}
	if err := m.Verify(source); err != nil {
		return err
	}
	currentVersion, err := m.db.SchemaVersion()
	if err != nil {
		return err
	}
	probe, err := db.OpenReadOnly(source)
	if err != nil {
		return fmt.Errorf("无法读取备份版本: %w", err)
	}
	var sourceVersion int
	versionErr := probe.SQL.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&sourceVersion)
	_ = probe.Close()
	if versionErr != nil {
		return fmt.Errorf("无法读取备份版本: %w", versionErr)
	}
	if sourceVersion > currentVersion {
		return fmt.Errorf("备份 schema 版本 %d 高于当前程序版本 %d，请升级应用后再恢复", sourceVersion, currentVersion)
	}
	authValues := map[string]string{}
	authRows, err := m.db.SQL.Query(`SELECT key, value FROM settings WHERE key IN
		('sync.enabled','sync.serverURL','sync.email','sync.deviceName','sync.autoSync','sync.intervalSeconds')`)
	if err != nil {
		return err
	}
	for authRows.Next() {
		var key, value string
		if err := authRows.Scan(&key, &value); err != nil {
			authRows.Close()
			return err
		}
		authValues[key] = value
	}
	authRows.Close()
	if err := authRows.Err(); err != nil {
		return err
	}
	currentDeviceID := m.getState("device_id")
	pre, err := m.Snapshot()
	if err != nil {
		return fmt.Errorf("恢复前自动备份失败，已中止: %w", err)
	}
	// 使用 ATTACH + 事务复制数据，不关闭在线数据库，避免调度/同步写入撞上关闭窗口。
	if _, err := m.db.SQL.Exec(`ATTACH DATABASE ? AS restore_src`, source); err != nil {
		return fmt.Errorf("挂载备份失败（当前库未修改，恢复前快照：%s）: %w", pre, err)
	}
	defer func() { _, _ = m.db.SQL.Exec(`DETACH DATABASE restore_src`) }()
	tx, err := m.db.SQL.Begin()
	if err != nil {
		return err
	}
	rollback := func(cause error) error {
		_ = tx.Rollback()
		return fmt.Errorf("恢复失败，当前库未修改（恢复前快照：%s）: %w", pre, cause)
	}
	for _, table := range restoreTables {
		if _, err := tx.Exec(`DELETE FROM main."` + table + `"`); err != nil {
			return rollback(err)
		}
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM restore_src.sqlite_master WHERE type='table' AND name = ?`, table).Scan(&exists); err != nil {
			return rollback(err)
		}
		if exists == 0 {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO main."` + table + `" SELECT * FROM restore_src."` + table + `"`); err != nil {
			return rollback(err)
		}
	}
	// 快照可能带有旧 outbox/游标：清空待推送变更并从头拉取，避免旧变更复活已删除实体。
	if _, err := tx.Exec(`DELETE FROM main.changes`); err != nil {
		return rollback(err)
	}
	if _, err := tx.Exec(`INSERT INTO main.sync_state(key, value) VALUES('sync_cursor', '0')
		ON CONFLICT(key) DO UPDATE SET value = '0'`); err != nil {
		return rollback(err)
	}
	// 保留当前登录身份，避免恢复其他账号/设备的备份后 token 与 device_id 不匹配。
	if currentDeviceID == "" {
		if _, err := tx.Exec(`DELETE FROM main.settings WHERE key LIKE 'sync.%'`); err != nil {
			return rollback(err)
		}
		if _, err := tx.Exec(`INSERT INTO main.settings(key, value, updated_at) VALUES('sync.enabled', 'false', ?)`, db.Now()); err != nil {
			return rollback(err)
		}
		if _, err := tx.Exec(`DELETE FROM main.sync_state WHERE key = 'device_id'`); err != nil {
			return rollback(err)
		}
	} else {
		for key, value := range authValues {
			if _, err := tx.Exec(`INSERT INTO main.settings(key, value, updated_at) VALUES(?, ?, ?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
				key, value, db.Now()); err != nil {
				return rollback(err)
			}
		}
		if _, err := tx.Exec(`INSERT INTO main.sync_state(key, value) VALUES('device_id', ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, currentDeviceID); err != nil {
			return rollback(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交恢复失败，当前库未修改（恢复前快照：%s）: %w", pre, err)
	}
	return nil
}

// restoreTables 是恢复时复制的数据表；schema_migrations 保持当前版本不覆盖。
var restoreTables = []string{
	"lists", "tasks", "tags", "task_tags", "reminders", "attachments",
	"habits", "habit_logs", "focus_sessions", "settings", "sync_state", "changes", "ics_imports", "task_sections",
}

func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	left, err := os.Stat(a)
	if err != nil {
		return false
	}
	right, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(left, right)
}

func (m *Manager) setState(key, value string) {
	_, _ = m.db.SQL.Exec(`INSERT INTO sync_state(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
}

func (m *Manager) getState(key string) string {
	var v string
	if err := m.db.SQL.QueryRow(`SELECT value FROM sync_state WHERE key = ?`, key).Scan(&v); err != nil {
		return ""
	}
	return v
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// DatabasePath 返回当前数据库文件路径。
func (m *Manager) DatabasePath() string {
	return m.db.Path
}

// IntegrityCheck 执行 SQLite 完整性检查。
func (m *Manager) IntegrityCheck() (string, error) {
	result, err := m.db.IntegrityCheck()
	if err != nil {
		return "", err
	}
	var fk int
	if err := m.db.SQL.QueryRow(`PRAGMA foreign_key_check`).Scan(&fk); err != nil {
		// 没有外键违规时 QueryRow 返回 sql.ErrNoRows，属正常情况。
		return result, nil
	}
	return result + "（存在外键违规）", nil
}

// SchemaVersion 返回数据库 schema 版本。
func (m *Manager) SchemaVersion() int {
	v, err := m.db.SchemaVersion()
	if err != nil {
		return 0
	}
	return v
}

// EntityCounts 返回各实体数量，用于诊断。
func (m *Manager) EntityCounts() map[string]int {
	counts := map[string]int{}
	tables := []string{"tasks", "lists", "tags", "reminders", "attachments", "habits", "habit_logs", "focus_sessions"}
	for _, table := range tables {
		var n int
		if err := m.db.SQL.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err == nil {
			counts[table] = n
		}
	}
	return counts
}
