//go:build windows

package platform

import (
	"os"
	"syscall"
	"unsafe"
)

// Windows 上 Wails 把窗口类图标固定成 IDI_APPLICATION（系统通用图标），
// 因此任务栏显示的是一张白纸，而不是可执行文件里嵌的图标。
// 这里在窗口创建后把 exe 内嵌图标通过 WM_SETICON 设到窗口上，
// 并显式声明 AppUserModelID，让任务栏把进程识别为独立应用。
var (
	user32DLL  = syscall.NewLazyDLL("user32.dll")
	shell32DLL = syscall.NewLazyDLL("shell32.dll")

	procEnumWindows          = user32DLL.NewProc("EnumWindows")
	procGetWindowThreadPID   = user32DLL.NewProc("GetWindowThreadProcessId")
	procGetClassNameW        = user32DLL.NewProc("GetClassNameW")
	procIsWindowVisible      = user32DLL.NewProc("IsWindowVisible")
	procSendMessageW         = user32DLL.NewProc("SendMessageW")
	procExtractIconExW       = shell32DLL.NewProc("ExtractIconExW")
	procSetProcessAppUserMod = shell32DLL.NewProc("SetCurrentProcessExplicitAppUserModelID")
)

const (
	wmSetIcon = 0x0080
	iconSmall = 0
	iconBig   = 1
)

// applyAppUserModelID 声明进程级 AppUserModelID，保证任务栏分组与图标稳定。
func applyAppUserModelID() {
	id, err := syscall.UTF16PtrFromString("com.todoflow.app")
	if err != nil {
		return
	}
	_, _, _ = procSetProcessAppUserMod.Call(uintptr(unsafe.Pointer(id)))
}

// applyWindowIcon 把可执行文件里的图标设为窗口的大/小图标（任务栏、Alt+Tab 使用）。
func (d *Desktop) applyWindowIcon() {
	if d.Window == nil {
		return
	}
	hwnd := findOwnWindow(uint32(os.Getpid()))
	if hwnd == 0 {
		return
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return
	}
	pathPtr, err := syscall.UTF16PtrFromString(exe)
	if err != nil {
		return
	}
	var large, small uintptr
	ret, _, _ := procExtractIconExW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		uintptr(unsafe.Pointer(&large)),
		uintptr(unsafe.Pointer(&small)),
		1,
	)
	if ret == 0 {
		return
	}
	if large != 0 {
		_, _, _ = procSendMessageW.Call(hwnd, wmSetIcon, iconBig, large)
	}
	if small == 0 {
		// Exe 里通常没有单独的小图标尺寸；没有就复用大图标，系统会自行缩放。
		small = large
	}
	if small != 0 {
		_, _, _ = procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, small)
	}
}

// findOwnWindow 在本进程的顶层窗口里找到第一个可见的 Wails 窗口。
func findOwnWindow(pid uint32) uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var winPID uint32
		_, _, _ = procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&winPID)))
		if winPID != pid {
			return 1
		}
		if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
			return 1
		}
		buf := make([]uint16, 128)
		n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n == 0 {
			return 1
		}
		if syscall.UTF16ToString(buf[:n]) == "WailsWebviewWindow" {
			found = hwnd
			return 0
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return found
}
