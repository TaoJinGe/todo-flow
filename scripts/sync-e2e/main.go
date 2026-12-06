// 双设备同步端到端验证脚本。
// 前置：一个可用的 Todo Flow 同步服务端（PostgreSQL）。
// 用法：
//
//	$env:SYNC_SERVER_URL="http://127.0.0.1:18080"
//	$env:SYNC_EMAIL="e2e@example.com"; $env:SYNC_PASSWORD="Passw0rd!123"
//	go run ./scripts/sync-e2e
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/sync"
)

type device struct {
	name     string
	dir      string
	database *db.DB
	tasks    *store.TaskStore
	changes  *store.ChangeStore
	settings *store.SettingsStore
	engine   *sync.Engine
}

func newDevice(name, dir string) (*device, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	database, err := db.Open(filepath.Join(dir, "todoflow.db"))
	if err != nil {
		return nil, err
	}
	changes := store.NewChangeStore(database)
	settings := store.NewSettingsStore(database, changes)
	lists := store.NewListStore(database, changes)
	if err := lists.EnsureBuiltins(); err != nil {
		return nil, err
	}
	hub := core.NewHub()
	engine := sync.NewEngine(database, changes, store.NewSyncStore(database), settings, hub)
	return &device{
		name: name, dir: dir, database: database,
		tasks: store.NewTaskStore(database, changes), changes: changes,
		settings: settings, engine: engine,
	}, nil
}

func (d *device) activateSecrets() {
	platform.InitSecrets(d.dir)
}

func (d *device) create(title string) (string, error) {
	task, err := d.tasks.Create(model.TaskInput{Title: &title}, true)
	if err != nil {
		return "", err
	}
	return task.ID, nil
}

func main() {
	serverURL := os.Getenv("SYNC_SERVER_URL")
	email := os.Getenv("SYNC_EMAIL")
	password := os.Getenv("SYNC_PASSWORD")
	if serverURL == "" || email == "" || password == "" {
		fmt.Fprintln(os.Stderr, "缺少 SYNC_SERVER_URL / SYNC_EMAIL / SYNC_PASSWORD")
		os.Exit(2)
	}
	base, err := os.MkdirTemp("", "todoflow-e2e-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(base)

	a, err := newDevice("device-a", filepath.Join(base, "a"))
	if err != nil {
		fail("创建设备 A 失败: %v", err)
	}
	defer a.database.Close()
	b, err := newDevice("device-b", filepath.Join(base, "b"))
	if err != nil {
		fail("创建设备 B 失败: %v", err)
	}
	defer b.database.Close()

	// A 注册并推送第一个任务。
	a.activateSecrets()
	if err := a.engine.Register(serverURL, email, password, "e2e-device-a"); err != nil {
		fail("设备 A 注册失败: %v", err)
	}
	taskA, err := a.create("同步任务 A")
	if err != nil {
		fail("设备 A 创建任务失败: %v", err)
	}
	if _, err := a.engine.SyncNow(); err != nil {
		fail("设备 A 同步失败: %v", err)
	}
	pass("设备 A 注册并推送任务")

	// B 登录同一账号并拉取。
	b.activateSecrets()
	if err := b.engine.Login(serverURL, email, password, "e2e-device-b"); err != nil {
		fail("设备 B 登录失败: %v", err)
	}
	if _, err := b.engine.SyncNow(); err != nil {
		fail("设备 B 同步失败: %v", err)
	}
	if !hasTask(b, taskA) {
		fail("设备 B 未拉取到任务 A")
	}
	pass("设备 B 拉取到任务 A")

	// B 创建任务并推送，A 拉取。
	taskB, err := b.create("同步任务 B")
	if err != nil {
		fail("设备 B 创建任务失败: %v", err)
	}
	if _, err := b.engine.SyncNow(); err != nil {
		fail("设备 B 推送失败: %v", err)
	}
	a.activateSecrets()
	if _, err := a.engine.SyncNow(); err != nil {
		fail("设备 A 同步失败: %v", err)
	}
	if !hasTask(a, taskB) {
		fail("设备 A 未拉取到任务 B")
	}
	pass("设备 A 拉取到任务 B")

	// A 删除任务 B，B 同步后任务消失（墓碑不复活）。
	if err := a.tasks.Delete(taskB); err != nil {
		fail("设备 A 删除任务失败: %v", err)
	}
	if _, err := a.engine.SyncNow(); err != nil {
		fail("设备 A 删除同步失败: %v", err)
	}
	b.activateSecrets()
	if _, err := b.engine.SyncNow(); err != nil {
		fail("设备 B 删除同步失败: %v", err)
	}
	if hasTask(b, taskB) {
		fail("任务 B 在设备 B 未被删除")
	}
	pass("删除墓碑跨设备生效")

	// 幂等：重复同步不应产生重复任务。
	if _, err := b.engine.SyncNow(); err != nil {
		fail("设备 B 重复同步失败: %v", err)
	}
	count, err := countTasks(b)
	if err != nil {
		fail("统计数据失败: %v", err)
	}
	if count != 1 {
		fail("重复同步后任务数异常: %d", count)
	}
	pass("重复同步保持幂等")

	fmt.Println("SYNC_E2E_OK")
}

func hasTask(d *device, id string) bool {
	var count int
	if err := d.database.SQL.QueryRow(`SELECT COUNT(*) FROM tasks WHERE id = ? AND deleted_at = ''`, id).Scan(&count); err != nil {
		return false
	}
	return count > 0
}

func countTasks(d *device) (int, error) {
	var count int
	err := d.database.SQL.QueryRow(`SELECT COUNT(*) FROM tasks WHERE deleted_at = ''`).Scan(&count)
	return count, err
}

func pass(message string) {
	fmt.Printf("PASS  %s\n", message)
}

func fail(format string, args ...any) {
	fmt.Printf("FAIL  "+format+"\n", args...)
	os.Exit(1)
}
