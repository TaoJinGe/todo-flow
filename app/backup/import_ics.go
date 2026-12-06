package backup

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// ICSEvent 是从 ICS 解析出的最小事件结构。
type ICSEvent struct {
	Summary     string
	Description string
	Date        string
	Time        string
	AllDay      bool
	UID         string
}

// ICSImporter 导入 ICS 日历事件为任务。
type ICSImporter struct {
	lists *store.ListStore
	tasks *store.TaskStore
}

// NewICSImporter 创建 ICS 导入器。
func NewICSImporter(lists *store.ListStore, tasks *store.TaskStore) *ICSImporter {
	return &ICSImporter{lists: lists, tasks: tasks}
}

// ParseICS 解析 ICS 文件中的 VEVENT。
func ParseICS(path string) ([]ICSEvent, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取文件: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lines := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if len(lines) > 0 {
				lines[len(lines)-1] += strings.TrimPrefix(strings.TrimPrefix(line, " "), "\t")
			}
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	events := []ICSEvent{}
	current := ICSEvent{}
	inEvent := false
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if line == "BEGIN:VEVENT" {
			inEvent = true
			current = ICSEvent{}
			continue
		}
		if line == "END:VEVENT" {
			if inEvent && current.Summary != "" {
				events = append(events, current)
			}
			inEvent = false
			continue
		}
		if !inEvent {
			continue
		}
		key, value := splitProperty(line)
		switch key {
		case "SUMMARY":
			current.Summary = unescapeICSText(value)
		case "DESCRIPTION":
			current.Description = unescapeICSText(value)
		case "UID":
			current.UID = value
		case "DTSTART":
			current.Date, current.Time, current.AllDay = parseICSDate(value)
		case "DTSTART;VALUE=DATE":
			current.Date, current.Time, current.AllDay = parseICSDate(value)
		}
	}
	if len(events) == 0 {
		return nil, fmt.Errorf("文件中没有可导入的日程")
	}
	return events, nil
}

func splitProperty(line string) (string, string) {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return "", ""
	}
	return line[:idx], line[idx+1:]
}

func unescapeICSText(s string) string {
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "\\,", ",")
	s = strings.ReplaceAll(s, "\\;", ";")
	s = strings.ReplaceAll(s, "\\\\", "\\")
	return s
}

func parseICSDate(value string) (string, string, bool) {
	value = strings.TrimSuffix(value, "Z")
	if len(value) == 8 {
		t, err := time.ParseInLocation("20060102", value, time.Local)
		if err != nil {
			return "", "", false
		}
		return t.Format(util.DateLayout), "", true
	}
	if len(value) >= 15 {
		t, err := time.ParseInLocation("20060102T150405", value[:15], time.Local)
		if err != nil {
			return "", "", false
		}
		return t.Format(util.DateLayout), t.Format("15:04"), false
	}
	return "", "", false
}

// Import 导入事件；apply=false 时只返回预览数量。
func (im *ICSImporter) Import(path string, apply bool) (ImportResult, error) {
	events, err := ParseICS(path)
	if err != nil {
		return ImportResult{}, err
	}
	result := ImportResult{Source: "ics", Preview: len(events), Tasks: len(events)}
	if !apply {
		return result, nil
	}
	result.Tasks = 0
	name := "导入日历"
	kind := "list"
	list, err := im.lists.Create(model.ListInput{Name: &name, Kind: &kind})
	if err != nil {
		return result, err
	}
	result.Lists = 1
	for _, ev := range events {
		title := ev.Summary
		notes := ev.Description
		input := model.TaskInput{Title: &title, Notes: &notes, ListID: &list.ID}
		if ev.Date != "" {
			input.DueDate = &ev.Date
			if ev.Time != "" {
				input.DueTime = &ev.Time
			}
			allDay := ev.AllDay
			input.AllDay = &allDay
		}
		if _, err := im.tasks.Create(input, false); err != nil {
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		result.Tasks++
	}
	return result, nil
}
