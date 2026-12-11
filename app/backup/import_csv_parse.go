package backup

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

// ParseTickTickCSV 读取 CSV 并返回记录与表头。
func ParseTickTickCSV(path string) ([]map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取文件: %w", err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV 解析失败: %w", err)
	}
	headerIndex := -1
	var header []string
	for i, row := range records {
		if i > 20 {
			break
		}
		if looksLikeTickTickHeader(row) {
			headerIndex = i
			header = row
			break
		}
	}
	if headerIndex < 0 {
		return nil, fmt.Errorf("未找到表头（需要包含 Title 与 List Name 或 Due Date）")
	}
	out := []map[string]string{}
	for _, row := range records[headerIndex+1:] {
		if len(row) == 0 {
			continue
		}
		item := map[string]string{}
		nonEmpty := false
		for i, key := range header {
			if i >= len(row) {
				break
			}
			normalized := normalizeHeader(key)
			if normalized == "" {
				continue
			}
			value := strings.TrimSpace(strings.TrimPrefix(row[i], "\uFEFF"))
			item[normalized] = value
			// 滴答清单备份里 Folder Name 常常整列为空，不能用第一列判断有效性
			if value != "" {
				nonEmpty = true
			}
		}
		if nonEmpty && item["title"] != "" {
			out = append(out, item)
		}
	}
	return out, nil
}

func looksLikeTickTickHeader(row []string) bool {
	hasTitle := false
	hasOther := false
	for _, cell := range row {
		switch normalizeHeader(cell) {
		case "title":
			hasTitle = true
		case "list name", "due date", "content":
			hasOther = true
		}
	}
	return hasTitle && hasOther
}

func normalizeHeader(s string) string {
	s = strings.TrimSpace(strings.ToLower(strings.TrimPrefix(s, "\uFEFF")))
	s = strings.ReplaceAll(s, "_", " ")
	return s
}
