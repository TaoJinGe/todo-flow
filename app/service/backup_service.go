package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/backup"
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/settings"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// BackupInfo 是数据管理页面需要的本地存储信息。
type BackupInfo struct {
	DataDir       string `json:"dataDir"`
	DatabasePath  string `json:"databasePath"`
	DatabaseSize  int64  `json:"databaseSize"`
	BackupDir     string `json:"backupDir"`
	AutoBackup    bool   `json:"autoBackup"`
	IntervalHours int    `json:"intervalHours"`
	Keep          int    `json:"keep"`
	LastBackupAt  string `json:"lastBackupAt"`
}

// BackupService 暴露导出、导入、备份与诊断能力。
type BackupService struct {
	manager  *backup.Manager
	exporter *backup.Exporter
	importer *backup.Importer
	csv      *backup.TickTickCSVImporter
	ics      *backup.ICSImporter
	store    *store.SettingsStore
	hub      *core.Hub
	dataDir  string
	desktop  *platform.Desktop
	version  string
}

// NewBackupService 创建数据管理服务。
func NewBackupService(manager *backup.Manager, exporter *backup.Exporter, importer *backup.Importer,
	csvImporter *backup.TickTickCSVImporter, icsImporter *backup.ICSImporter,
	st *store.SettingsStore, hub *core.Hub, dataDir string, desktop *platform.Desktop, version string) *BackupService {
	return &BackupService{
		manager: manager, exporter: exporter, importer: importer, csv: csvImporter,
		ics: icsImporter, store: st, hub: hub, dataDir: dataDir, desktop: desktop, version: version,
	}
}

// SetDesktop 注入平台层实例。
func (s *BackupService) SetDesktop(d *platform.Desktop) { s.desktop = d }

// Info 返回存储信息。
func (s *BackupService) Info() BackupInfo {
	info := BackupInfo{
		DataDir:       s.dataDir,
		DatabasePath:  s.manager.DatabasePath(),
		BackupDir:     s.manager.Dir(),
		AutoBackup:    s.store.Bool("data.autoBackup"),
		IntervalHours: s.store.Int("data.backupIntervalHours"),
		Keep:          s.store.Int("data.backupKeep"),
		LastBackupAt:  s.manager.LastBackupAt(),
	}
	if stat, err := os.Stat(info.DatabasePath); err == nil {
		info.DatabaseSize = stat.Size()
	}
	return info
}

// BackupNow 手动创建备份。
func (s *BackupService) BackupNow() (string, error) {
	path, err := s.manager.Snapshot()
	if err != nil {
		return "", err
	}
	s.hub.Notify("备份完成: " + filepath.Base(path))
	return path, nil
}

// ListBackups 返回全部备份。
func (s *BackupService) ListBackups() ([]backup.BackupFile, error) {
	return s.manager.List()
}

// RestoreBackup 恢复备份（恢复前自动再备份当前数据库）。
func (s *BackupService) RestoreBackup(path string) error {
	if err := s.manager.Restore(path); err != nil {
		return err
	}
	s.hub.TasksChanged()
	s.hub.ListsChanged()
	s.hub.TagsChanged()
	return nil
}

// VerifyBackup 校验备份文件。
func (s *BackupService) VerifyBackup(path string) error {
	return s.manager.Verify(path)
}

// ExportTo 导出数据，kind 取 json/csv/ics。
func (s *BackupService) ExportTo(kind, path string) (int, error) {
	if path == "" {
		return 0, fmt.Errorf("请选择保存位置")
	}
	switch strings.ToLower(kind) {
	case "json":
		return s.exporter.ToJSON(path)
	case "csv":
		return s.exporter.ToCSV(path)
	case "ics":
		return s.exporter.ToICS(path)
	default:
		return 0, fmt.Errorf("不支持的导出格式: %s", kind)
	}
}

// AutoBackupIfDue 在启动后调用，按周期自动备份。
func (s *BackupService) AutoBackupIfDue() (string, error) {
	return s.manager.AutoBackupIfDue()
}

// ImportFile 导入 JSON / TickTick CSV / ICS。apply=false 时只做预览；apply=true 失败时整体回滚。
func (s *BackupService) ImportFile(path string, apply bool) (backup.ImportResult, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if !apply {
		switch ext {
		case ".json":
			return s.importer.FromJSON(path, false)
		case ".csv":
			return s.csv.Import(path, false)
		case ".ics":
			return s.ics.Import(path, false)
		default:
			return backup.ImportResult{}, fmt.Errorf("仅支持 .json、.csv、.ics 文件")
		}
	}
	result, err := backup.ApplyWithRollback(s.manager, func() (backup.ImportResult, error) {
		switch ext {
		case ".json":
			return s.importer.FromJSON(path, true)
		case ".csv":
			return s.csv.Import(path, true)
		case ".ics":
			return s.ics.Import(path, true)
		default:
			return backup.ImportResult{}, fmt.Errorf("仅支持 .json、.csv、.ics 文件")
		}
	})
	if err != nil {
		return result, err
	}
	s.hub.TasksChanged()
	s.hub.ListsChanged()
	s.hub.TagsChanged()
	return result, nil
}

// IntegrityCheck 执行数据库完整性检查。
func (s *BackupService) IntegrityCheck() (string, error) {
	return s.manager.IntegrityCheck()
}

// Diagnostics 导出脱敏诊断日志，返回文件路径。
func (s *BackupService) Diagnostics() (string, error) {
	payload := map[string]any{
		"app":         "Todo Flow",
		"version":     s.version,
		"platform":    s.desktop.Platform(),
		"generatedAt": db.Now(),
		"goVersion":   runtimeVersion(),
		"database": map[string]any{
			"path":    s.manager.DatabasePath(),
			"version": s.manager.SchemaVersion(),
			"counts":  s.manager.EntityCounts(),
		},
		"settings": s.safeSettings(),
		"tray":     s.desktop.TrayAvailable(),
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(s.dataDir, "diagnostics-"+time.Now().Format("20060102-150405")+".json")
	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// safeSettings 只导出非敏感设置。
func (s *BackupService) safeSettings() map[string]string {
	all, err := s.store.All()
	if err != nil {
		return map[string]string{}
	}
	items := settings.ByKey()
	out := map[string]string{}
	for key, value := range all {
		if !settings.IsKnown(key) {
			continue
		}
		if strings.HasPrefix(key, "sync.") {
			continue
		}
		if items[key].Scope == settings.ScopeLocal && strings.Contains(key, "server") {
			continue
		}
		out[key] = value
	}
	return out
}

// OpenBackupDir 打开备份目录。
func (s *BackupService) OpenBackupDir() error {
	return platform.OpenPath(s.manager.Dir())
}

// ClearCache 清理可安全删除的缓存目录，返回释放字节数。
func (s *BackupService) ClearCache() (int64, error) {
	dir := filepath.Join(s.dataDir, "cache")
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	if !info.IsDir() {
		return 0, nil
	}
	var freed int64
	_ = filepath.Walk(dir, func(path string, fi os.FileInfo, walkErr error) error {
		if walkErr == nil && fi != nil && !fi.IsDir() {
			freed += fi.Size()
		}
		return nil
	})
	if err := os.RemoveAll(dir); err != nil {
		return 0, err
	}
	return freed, nil
}

func runtimeVersion() string {
	return runtime.Version()
}
