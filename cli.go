package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// handleCLI 处理无需启动界面的维护命令，便于自动化验证与运维。
// 支持：--version、--set-setting key=value、--print-settings、--integrity。
func handleCLI(dataDir string) bool {
	args := os.Args[1:]
	if len(args) == 0 {
		return false
	}
	command := args[0]
	switch command {
	case "--version":
		fmt.Println(version)
		return true
	case "--status":
		raw, err := os.ReadFile(filepath.Join(dataDir, "runtime-status.json"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "未找到运行时状态（请先启动一次图形界面）: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(raw))
		return true
	case "--set-setting", "--print-settings", "--integrity", "--counts", "--print-tasks":
	default:
		return false
	}

	database, err := db.Open(filepath.Join(dataDir, "todoflow.db"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开数据库失败: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()
	changes := store.NewChangeStore(database)
	settings := store.NewSettingsStore(database, changes)

	switch command {
	case "--set-setting":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "用法: --set-setting key=value")
			os.Exit(2)
		}
		parts := strings.SplitN(args[1], "=", 2)
		if len(parts) != 2 {
			fmt.Fprintln(os.Stderr, "参数格式应为 key=value")
			os.Exit(2)
		}
		if err := settings.Set(parts[0], parts[1]); err != nil {
			fmt.Fprintf(os.Stderr, "写入失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("OK")
	case "--print-settings":
		values, err := settings.All()
		if err != nil {
			fmt.Fprintf(os.Stderr, "读取失败: %v\n", err)
			os.Exit(1)
		}
		for key, value := range values {
			fmt.Printf("%s=%s\n", key, value)
		}
	case "--integrity":
		result, err := database.IntegrityCheck()
		if err != nil {
			fmt.Fprintf(os.Stderr, "检查失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(result)
	case "--counts":
		for _, table := range []string{"tasks", "lists", "tags", "reminders", "habits", "focus_sessions"} {
			var n int
			if err := database.SQL.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
				fmt.Fprintf(os.Stderr, "统计 %s 失败: %v\n", table, err)
				os.Exit(1)
			}
			fmt.Printf("%s=%d\n", table, n)
		}
	case "--print-tasks":
		rows, err := database.SQL.Query(`SELECT id, title, status, list_id, due_date FROM tasks WHERE deleted_at = '' ORDER BY created_at`)
		if err != nil {
			fmt.Fprintf(os.Stderr, "读取任务失败: %v\n", err)
			os.Exit(1)
		}
		defer rows.Close()
		for rows.Next() {
			var id, title, status, listID, due string
			if err := rows.Scan(&id, &title, &status, &listID, &due); err != nil {
				fmt.Fprintf(os.Stderr, "读取任务失败: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("%s\t%s\t%s\t%s\t%s\n", id, status, listID, due, title)
		}
	}
	return true
}
