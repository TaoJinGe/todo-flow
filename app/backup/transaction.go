package backup

import "fmt"

// ApplyWithRollback 在导入前创建备份；导入返回错误或存在失败条目时恢复备份，保证整批要么成功要么不落库。
func ApplyWithRollback(m *Manager, apply func() (ImportResult, error)) (ImportResult, error) {
	snapshot, err := m.Snapshot()
	if err != nil {
		return ImportResult{}, fmt.Errorf("导入前备份失败，已中止: %w", err)
	}
	result, applyErr := apply()
	if applyErr == nil && len(result.Errors) == 0 {
		return result, nil
	}
	reason := applyErr
	if reason == nil {
		reason = fmt.Errorf("%d 条记录导入失败", len(result.Errors))
	}
	if restoreErr := m.Restore(snapshot); restoreErr != nil {
		return result, fmt.Errorf("导入失败且回滚失败（导入前备份：%s）: %v；原始错误：%w", snapshot, restoreErr, reason)
	}
	result.RolledBack = true
	result.Errors = append(result.Errors, "导入失败，已整体回滚到导入前状态")
	return result, reason
}
