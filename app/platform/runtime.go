package platform

import "runtime"

// RuntimeOS 返回运行时操作系统标识。
func RuntimeOS() string { return runtime.GOOS }

// RuntimeArch 返回运行时 CPU 架构标识。
func RuntimeArch() string { return runtime.GOARCH }

// Version 返回编译时注入的版本号（由 main 包设置）。
var Version = "0.1.0"
