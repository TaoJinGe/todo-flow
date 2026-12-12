// Todo Flow 桌面端入口：初始化本地数据库、桌面能力、绑定服务与主窗口。
package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/TaoJinGe/todo-flow/app/backup"
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/reminder"
	"github.com/TaoJinGe/todo-flow/app/service"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/sync"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var trayIcon []byte

//go:embed build/appicon.png
var appIcon []byte

// version 由构建时 -ldflags "-X main.version=x.y.z" 注入。
var version = "0.2.34"

func main() {
	dataDir := platform.DefaultDataDir()
	if handleCLI(dataDir) {
		return
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		fatal("无法创建数据目录", err)
	}
	dbPath := filepath.Join(dataDir, "todoflow.db")
	database, err := db.Open(dbPath)
	if err != nil {
		fatal("无法打开本地数据库", err)
	}
	platform.InitSecrets(dataDir)
	platform.Version = version

	changes := store.NewChangeStore(database)
	settingsStore := store.NewSettingsStore(database, changes)
	applyTimezone(settingsStore)
	tasks := store.NewTaskStore(database, changes)
	lists := store.NewListStore(database, changes)
	tags := store.NewTagStore(database, changes)
	habits := store.NewHabitStore(database, changes)
	focus := store.NewFocusStore(database, changes)
	stats := store.NewStatsStore(database, habits)
	dump := store.NewDumpStore(database)
	syncDB := store.NewSyncStore(database)

	if err := lists.EnsureBuiltins(); err != nil {
		fatal("初始化内置清单失败", err)
	}

	hub := core.NewHub()
	var desktop *platform.Desktop
	onSettingsChanged := func(keys []string) error {
		for _, key := range keys {
			if key == "datetime.timezone" {
				applyTimezone(settingsStore)
				break
			}
		}
		if desktop == nil {
			return nil
		}
		return desktop.Apply(keys)
	}

	sectionStore := store.NewSectionStore(database, changes)
	taskService := service.NewTaskService(tasks, sectionStore, settingsStore, hub)
	listService := service.NewListService(lists, hub)
	tagService := service.NewTagService(tags, hub)
	settingsService := service.NewSettingsService(settingsStore, hub, onSettingsChanged)
	habitService := service.NewHabitService(habits, hub)
	focusService := service.NewFocusService(focus)
	statsService := service.NewStatsService(stats)

	backupManager := backup.NewManager(database, settingsStore, dataDir)
	exporter := backup.NewExporter(dump, settingsStore)
	importer := backup.NewImporter(database, changes, settingsStore)
	csvImporter := backup.NewTickTickCSVImporter(lists, tags, tasks, sectionStore)
	icsImporter := backup.NewICSImporter(lists, tasks)
	backupService := service.NewBackupService(backupManager, exporter, importer, csvImporter, icsImporter,
		settingsStore, hub, dataDir, desktop, version)

	syncEngine := sync.NewEngine(database, changes, syncDB, settingsStore, hub)
	syncService := service.NewSyncService(syncEngine, settingsStore, hub)
	updateService := service.NewUpdateService(version, dataDir, settingsStore, hub, desktop)
	schemaVersion, _ := database.SchemaVersion()
	desktopService := service.NewDesktopService(desktop, tasks, settingsService, hub, version, dataDir, dbPath, int(schemaVersion))

	app := application.New(buildOptions(
		settingsStore.Bool("general.singleInstance"),
		[]application.Service{
			application.NewService(taskService),
			application.NewService(listService),
			application.NewService(tagService),
			application.NewService(settingsService),
			application.NewService(habitService),
			application.NewService(focusService),
			application.NewService(statsService),
			application.NewService(backupService),
			application.NewService(syncService),
			application.NewService(updateService),
			application.NewService(desktopService),
		},
		func() {
			if desktop != nil {
				desktop.ShowWindow()
			}
		},
		func() {
			if desktop != nil {
				desktop.SaveWindowState()
			}
			_ = database.Close()
		},
	))
	hub.SetApp(app)

	desktop = platform.NewDesktop(app, hub, settingsStore, dataDir, trayIcon, appIcon)
	syncEngine.OnStatus = func(status model.SyncStatus) {
		desktop.SetSyncState(status.State)
	}
	desktop.SetSyncState(syncEngine.Status().State)
	backupService.SetDesktop(desktop)
	updateService.SetDesktop(desktop)
	desktopService.SetDesktop(desktop)
	desktop.OnSync = func() {
		go func() {
			if _, err := syncEngine.SyncNow(); err != nil {
				hub.Notify(err.Error())
			}
		}()
	}
	desktop.OnCheckUpdate = func() {
		desktop.ShowWindow()
		hub.Navigate("/settings/update")
	}

	window := desktop.CreateWindow()
	_ = window
	settingsService.ApplyNow()
	ensureShortcuts(desktop, settingsStore, settingsService, hub)

	scheduler := reminder.New(database, desktop, settingsStore, changes, hub)
	scheduler.Start()
	syncEngine.StartAuto()
	go updateService.RunAutoNotify()

	go func() {
		time.Sleep(2 * time.Second)
		if _, err := backupService.AutoBackupIfDue(); err != nil {
			hub.Notify("自动备份失败: " + err.Error())
		}
		if days := settingsStore.Int("tasks.trashRetentionDays"); days > 0 {
			_, _ = tasks.PurgeTrashOlderThan(days)
		}
		_ = changes.PruneSynced(30 * 24 * time.Hour)
	}()

	if err := app.Run(); err != nil {
		fatal("应用启动失败", err)
	}
}

func fatal(message string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", message, err)
	os.Exit(1)
}

// applyTimezone 将设置中的 IANA 时区应用到进程，影响提醒、时间戳与自动备份时间。
// 留空表示跟随系统；非法时区保持系统时区，不阻断启动。
func applyTimezone(settings *store.SettingsStore) {
	follow, err := settings.Get("datetime.followSystemTimezone")
	if err != nil || follow != "false" {
		return
	}
	name, err := settings.Get("datetime.timezone")
	if err != nil {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return
	}
	time.Local = location
}
