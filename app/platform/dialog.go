package platform

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// PickFile 选择单个文件。
func (d *Desktop) PickFile() (string, error) {
	dialog := d.App.Dialog.OpenFile()
	dialog.SetTitle("选择附件")
	if d.Window != nil {
		dialog.AttachToWindow(d.Window)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", fmt.Errorf("选择文件失败: %w", err)
	}
	return path, nil
}

// PickFolder 选择目录。
func (d *Desktop) PickFolder() (string, error) {
	dialog := d.App.Dialog.OpenFile()
	dialog.CanChooseFiles(false).CanChooseDirectories(true)
	dialog.SetTitle("选择目录")
	if d.Window != nil {
		dialog.AttachToWindow(d.Window)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", fmt.Errorf("选择目录失败: %w", err)
	}
	return path, nil
}

// PickSaveFile 选择保存位置。
func (d *Desktop) PickSaveFile(defaultName string) (string, error) {
	dialog := d.App.Dialog.SaveFile()
	if defaultName != "" {
		dialog.SetFilename(defaultName)
	}
	if d.Window != nil {
		dialog.AttachToWindow(d.Window)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", fmt.Errorf("选择保存位置失败: %w", err)
	}
	return path, nil
}

// PickImportFile 选择导入文件（JSON / CSV / ICS）。
func (d *Desktop) PickImportFile() (string, error) {
	dialog := d.App.Dialog.OpenFile()
	dialog.SetTitle("选择导入文件")
	dialog.AddFilter("Todo Flow 导入", "*.json;*.csv;*.ics")
	dialog.AddFilter("滴答清单备份", "*.csv")
	dialog.AddFilter("所有文件", "*.*")
	if d.Window != nil {
		dialog.AttachToWindow(d.Window)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", fmt.Errorf("选择导入文件失败: %w", err)
	}
	return path, nil
}

var _ = application.DialogType(0)
