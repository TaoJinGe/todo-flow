// Command gen-web-schema 把 Go 端设置清单导出为 Web 前端只读 JSON 镜像。
// 用法：go run ./tools/gen-web-schema [--out frontend/src/platform/web/settings-schema.json]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/TaoJinGe/todo-flow/app/settings"
)

func main() {
	out := flag.String("out", filepath.Join("frontend", "src", "platform", "web", "settings-schema.json"),
		"输出路径（相对仓库根目录）")
	flag.Parse()

	data, err := json.MarshalIndent(settings.Items, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "生成设置 JSON 失败:", err)
		os.Exit(1)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "创建输出目录失败:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "写入设置 JSON 失败:", err)
		os.Exit(1)
	}
	fmt.Printf("已写入 %d 个设置项到 %s\n", len(settings.Items), filepath.ToSlash(*out))
}
