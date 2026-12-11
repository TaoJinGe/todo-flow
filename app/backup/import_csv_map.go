package backup

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// 滴答清单没有「已完成」布尔列，而是 Status：0 正常、2 已完成、-1 放弃。
func statusDone(status, checkedRaw string) bool {
	switch strings.TrimSpace(status) {
	case "2", "-2":
		return true
	}
	return isChecked(checkedRaw)
}

func parsePriority(raw string) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return model.PriorityNone
	}
	switch n {
	case 5:
		return model.PriorityHigh
	case 3:
		return model.PriorityMedium
	case 1:
		return model.PriorityLow
	default:
		return model.PriorityNone
	}
}

// parseDue 兼容滴答清单多种日期写法，返回本地日期、时间与是否全天。
// 滴答清单写的是带偏移的时间戳（2026-12-10T16:00:00+0000 配 Asia/Shanghai），
// 必须换算到本地再取日期，否则全天任务会整体差一天。
func parseDue(raw, allDayRaw string) (string, string, bool) {
	when, ok := parseTimestamp(raw)
	if !ok {
		return "", "", false
	}
	allDay := parseBool(allDayRaw)
	if allDay || (when.Hour() == 0 && when.Minute() == 0) {
		return when.Format(util.DateLayout), "", true
	}
	return when.Format(util.DateLayout), when.Format("15:04"), false
}

// parseTimestamp 解析各种带时区/不带时区的时间串，并统一换算成本地时间。
func parseTimestamp(raw string) (time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, false
	}
	layouts := []string{
		"2006-01-02T15:04:05.000-0700",
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05.000Z0700",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, trimmed, time.Local); err == nil {
			return t.In(time.Local), true
		}
	}
	return time.Time{}, false
}

// 滴答清单存 FREQ=DAILY;INTERVAL=1，本项目库里存 repeat.Rule 的 JSON。
func parseRepeat(raw string) string {
	rule := strings.ToUpper(strings.TrimSpace(raw))
	if rule == "" {
		return ""
	}
	if strings.Contains(rule, "BYDAY=MO,TU,WE,TH,FR") {
		return `{"freq":"weekday","interval":1}`
	}
	freq := ""
	switch {
	case strings.Contains(rule, "FREQ=DAILY"):
		freq = "daily"
	case strings.Contains(rule, "FREQ=WEEKLY"):
		freq = "weekly"
	case strings.Contains(rule, "FREQ=MONTHLY"):
		freq = "monthly"
	case strings.Contains(rule, "FREQ=YEARLY"):
		freq = "yearly"
	}
	if freq == "" {
		return ""
	}
	interval := 1
	if idx := strings.Index(rule, "INTERVAL="); idx >= 0 {
		rest := rule[idx+len("INTERVAL="):]
		value := rest
		if end := strings.IndexAny(rest, ";,"); end >= 0 {
			value = rest[:end]
		}
		if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && n > 0 {
			interval = n
		}
	}
	return fmt.Sprintf(`{"freq":"%s","interval":%d}`, freq, interval)
}

// expandRepeat 把库里的 repeat.Rule JSON 还原成滴答清单的 RRULE 写法。
func expandRepeat(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	freq := ""
	interval := 1
	var rule struct {
		Freq     string `json:"freq"`
		Interval int    `json:"interval"`
	}
	if err := json.Unmarshal([]byte(raw), &rule); err == nil && rule.Freq != "" {
		freq = strings.ToLower(rule.Freq)
		if rule.Interval > 0 {
			interval = rule.Interval
		}
	} else {
		freq = strings.ToLower(strings.TrimSpace(raw))
	}
	switch freq {
	case "daily":
		return fmt.Sprintf("FREQ=DAILY;INTERVAL=%d", interval)
	case "weekday":
		return fmt.Sprintf("FREQ=WEEKLY;INTERVAL=%d;BYDAY=MO,TU,WE,TH,FR", interval)
	case "weekly":
		return fmt.Sprintf("FREQ=WEEKLY;INTERVAL=%d", interval)
	case "monthly":
		return fmt.Sprintf("FREQ=MONTHLY;INTERVAL=%d", interval)
	case "yearly":
		return fmt.Sprintf("FREQ=YEARLY;INTERVAL=%d", interval)
	}
	return ""
}

// 滴答清单的清单式任务把每一条写在 Content 里，用 ▫ 开头。
// 行分隔符可能是 \r\n、\n，也可能只有 \r（Windows 端导出），三种都要拆开。
func splitChecklist(content string) (string, []string) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")
	notes := make([]string, 0, len(lines))
	items := make([]string, 0, len(lines))
	for _, line := range lines {
		text := strings.TrimSpace(line)
		if text == "" {
			continue
		}
		trimmed, ok := trimChecklistMark(text)
		if ok {
			if trimmed != "" {
				items = append(items, trimmed)
			}
			continue
		}
		notes = append(notes, text)
	}
	return strings.Join(notes, "\n"), items
}

// trimChecklistMark 逐条剥离滴答清单/常见 Markdown 的清单前缀。
func trimChecklistMark(text string) (string, bool) {
	for _, prefix := range []string{"▫", "□", "☐", "•"} {
		if strings.HasPrefix(text, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(text, prefix)), true
		}
	}
	lower := strings.ToLower(text)
	for _, prefix := range []string{"- [ ] ", "- [x] ", "* [ ] ", "* [x] ", "- [ ]", "- [x]"} {
		if strings.HasPrefix(lower, prefix) {
			return strings.TrimSpace(text[len(prefix):]), true
		}
	}
	return text, false
}

func parseBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes", "y":
		return true
	}
	return false
}

func isChecked(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes", "checked", "completed", "y":
		return true
	}
	return false
}

func strPtr(s string) *string { return &s }
