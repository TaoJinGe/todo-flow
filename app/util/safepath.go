package util

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SafeJoin 把相对候选路径限制在 root 目录内，拒绝 `..`、绝对路径和盘符跳出。
func SafeJoin(root, candidate string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(rootAbs, targetAbs)
	if err != nil {
		return "", fmt.Errorf("路径无效: %w", err)
	}
	if rel == "." {
		return targetAbs, nil
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("路径越界: %s", candidate)
	}
	return targetAbs, nil
}

// IsSafeID 拒绝包含路径分隔符、盘符或 `..` 的标识符，用于拼接目录名。
func IsSafeID(id string) bool {
	if id == "" || id == "." || id == ".." {
		return false
	}
	if strings.ContainsAny(id, `/\:`) {
		return false
	}
	return filepath.Base(id) == id
}
