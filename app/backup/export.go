package backup

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// Exporter 生成 JSON / CSV / ICS 导出文件。
type Exporter struct {
	dump     *store.DumpStore
	settings *store.SettingsStore
}

// NewExporter 创建导出器。
func NewExporter(dump *store.DumpStore, settings *store.SettingsStore) *Exporter {
	return &Exporter{dump: dump, settings: settings}
}

// Collect 收集全量数据。
func (e *Exporter) Collect() (ExportData, error) {
	data := ExportData{
		Version:    ExportVersion,
		App:        "Todo Flow",
		ExportedAt: db.Now(),
	}
	var err error
	if data.Lists, err = e.dump.Lists(); err != nil {
		return data, err
	}
	if data.Tags, err = e.dump.Tags(); err != nil {
		return data, err
	}
	if data.Tasks, err = e.dump.Tasks(false); err != nil {
		return data, err
	}
	if data.Sections, err = e.dump.Sections(); err != nil {
		return data, err
	}
	if data.Reminders, err = e.dump.Reminders(); err != nil {
		return data, err
	}
	if data.Attachments, err = e.dump.Attachments(); err != nil {
		return data, err
	}
	if data.Habits, err = e.dump.Habits(); err != nil {
		return data, err
	}
	if data.HabitLogs, err = e.dump.HabitLogs(); err != nil {
		return data, err
	}
	if data.Focus, err = e.dump.FocusSessions(); err != nil {
		return data, err
	}
	if data.Settings, err = e.settings.All(); err != nil {
		return data, err
	}
	return data, nil
}

// ToJSON 导出全量 JSON。
func (e *Exporter) ToJSON(path string) (int, error) {
	data, err := e.Collect()
	if err != nil {
		return 0, err
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return 0, err
	}
	return len(raw), writeFile(path, raw)
}

// ToCSV 导出为滴答清单 v7.2 兼容的 CSV（UTF-8 BOM）：
// 3 条元信息 + 官方表头 + 任务行，滴答清单与本项目都能直接导入。
func (e *Exporter) ToCSV(path string) (int, error) {
	data, err := e.Collect()
	if err != nil {
		return 0, err
	}
	folders := map[string]string{}
	lists := map[string]model.List{}
	for _, l := range data.Lists {
		if l.Kind == "folder" {
			folders[l.ID] = l.Name
		} else {
			lists[l.ID] = l
		}
	}
	tags := map[string]string{}
	for _, t := range data.Tags {
		tags[t.ID] = t.Name
	}
	sections := map[string]model.TaskSection{}
	for _, s := range data.Sections {
		sections[s.ID] = s
	}
	var b strings.Builder
	b.WriteString("\uFEFF")
	w := csv.NewWriter(&b)
	if err := writeTickTickHeader(w, data.ExportedAt); err != nil {
		return 0, err
	}
	for _, t := range data.Tasks {
		list := lists[t.ListID]
		tagNames := []string{}
		for _, id := range t.TagIDs {
			if name, ok := tags[id]; ok {
				tagNames = append(tagNames, name)
			}
		}
		status := "0"
		if t.Status == model.StatusDone {
			status = "2"
		}
		kind := "TEXT"
		checked := "N"
		sortOrder := fmt.Sprintf("%.0f", t.SortOrder)
		row := []string{
			folders[list.FolderID], // Folder Name
			list.Name,              // List Name
			t.Title,                // Title
			kind,                   // Kind
			strings.Join(tagNames, ","),
			t.Notes, // Content
			checked, // Is Check list
			tickTickStamp(t.StartDate, t.StartTime, t.AllDay),
			tickTickStamp(t.DueDate, t.DueTime, t.AllDay),
			tickTickReminder(data.Reminders, t.ID),
			expandRepeat(t.RepeatRule),
			fmt.Sprintf("%d", t.Priority),
			status,
			tickTickStampOf(t.CreatedAt),
			tickTickStampOf(t.CompletedAt),
			sortOrder,
			time.Local.String(),
			boolText(t.AllDay),
			"false",
			sections[t.SectionID].Name,
			"",
			"list",
			t.ID,
			t.ParentID,
			"TASK",
		}
		if err := w.Write(row); err != nil {
			return 0, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return 0, err
	}
	return len(b.String()), writeFile(path, []byte(b.String()))
}

// writeTickTickHeader 写滴答清单的元信息与表头。
func writeTickTickHeader(w *csv.Writer, exportedAt string) error {
	stamp := tickTickStampOf(exportedAt)
	status := "Status: \n0 Normal\n-1 Abandoned \n2 Completed"
	rows := [][]string{
		{"Date: " + stamp},
		{"Version: 7.2"},
		{status},
		{"Folder Name", "List Name", "Title", "Kind", "Tags", "Content", "Is Check list",
			"Start Date", "Due Date", "Reminder", "Repeat", "Priority", "Status", "Created Time",
			"Completed Time", "Order", "Timezone", "Is All Day", "Is Floating", "Column Name",
			"Column Order", "View Mode", "taskId", "parentId", "projectKind"},
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}

// tickTickStamp 把日期/时间拼成滴答清单的写法；全天任务写本地零点。
func tickTickStamp(date, clock string, allDay bool) string {
	if date == "" {
		return ""
	}
	if clock == "" || allDay {
		return date + "T00:00:00+0800"
	}
	return date + "T" + clock + ":00+0800"
}

// tickTickStampOf 把库内时间戳（YYYY-MM-DD HH:MM:SS）转成滴答清单写法。
func tickTickStampOf(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	layouts := []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t.Format("2006-01-02T15:04:05-0700")
		}
	}
	return raw
}

// tickTickReminder 取该任务的第一个提醒，写成 TRIGGER 偏移。
func tickTickReminder(reminders []model.Reminder, taskID string) string {
	for _, r := range reminders {
		if r.TaskID != taskID {
			continue
		}
		if r.OffsetMinutes > 0 {
			return fmt.Sprintf("-PT%dM", r.OffsetMinutes)
		}
		return "PT0S"
	}
	return ""
}

// 正文里的子任务标记是应用内部的行内占位（[[tf:<id>]]），导出时必须剔掉，
// 子任务本身会作为独立的行（带 parentId）导出。
func stripBodyMarks(notes string) string {
	if !strings.Contains(notes, "[[tf:") {
		return notes
	}
	lines := strings.Split(notes, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[[tf:") && strings.HasSuffix(trimmed, "]]") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimRight(strings.Join(kept, "\n"), "\n ")
}
func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// ToICS 导出带日期的任务为日历事件。
func (e *Exporter) ToICS(path string) (int, error) {
	data, err := e.Collect()
	if err != nil {
		return 0, err
	}
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Todo Flow//EN\r\nCALSCALE:GREGORIAN\r\n")
	for _, t := range data.Tasks {
		if t.DueDate == "" {
			continue
		}
		b.WriteString("BEGIN:VEVENT\r\n")
		b.WriteString("UID:" + escapeICS(t.ID) + "@todoflow\r\n")
		b.WriteString("DTSTAMP:" + time.Now().UTC().Format("20060102T150405Z") + "\r\n")
		if t.AllDay || t.DueTime == "" {
			b.WriteString("DTSTART;VALUE=DATE:" + strings.ReplaceAll(t.DueDate, "-", "") + "\r\n")
			b.WriteString("DTEND;VALUE=DATE:" + strings.ReplaceAll(util.AddDays(t.DueDate, 1), "-", "") + "\r\n")
		} else {
			stamp := strings.ReplaceAll(t.DueDate, "-", "") + "T" + strings.ReplaceAll(t.DueTime, ":", "") + "00"
			b.WriteString("DTSTART:" + stamp + "\r\nDTEND:" + stamp + "\r\n")
		}
		b.WriteString("SUMMARY:" + escapeICS(t.Title) + "\r\n")
		if t.Notes != "" {
			b.WriteString("DESCRIPTION:" + escapeICS(t.Notes) + "\r\n")
		}
		if t.Status == model.StatusDone {
			b.WriteString("STATUS:COMPLETED\r\n")
		}
		b.WriteString("END:VEVENT\r\n")
	}
	b.WriteString("END:VCALENDAR\r\n")
	return len(b.String()), writeFile(path, []byte(b.String()))
}

func escapeICS(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\r\n", "\\n")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

func writeFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}
