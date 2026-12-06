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

// ToCSV 导出任务 CSV（UTF-8 BOM，便于 Excel 直接打开）。
func (e *Exporter) ToCSV(path string) (int, error) {
	data, err := e.Collect()
	if err != nil {
		return 0, err
	}
	lists := map[string]string{}
	for _, l := range data.Lists {
		lists[l.ID] = l.Name
	}
	tags := map[string]string{}
	for _, t := range data.Tags {
		tags[t.ID] = t.Name
	}
	var b strings.Builder
	b.WriteString("\uFEFF")
	w := csv.NewWriter(&b)
	header := []string{"Folder Name", "List Name", "Title", "Content", "Is Checked", "Priority",
		"Due Date", "Is All Day", "Tags", "Status", "Created At", "Completed At", "Repeat Rule", "parentId"}
	if err := w.Write(header); err != nil {
		return 0, err
	}
	for _, t := range data.Tasks {
		tagNames := []string{}
		for _, id := range t.TagIDs {
			if name, ok := tags[id]; ok {
				tagNames = append(tagNames, name)
			}
		}
		checked := "false"
		if t.Status == model.StatusDone {
			checked = "true"
		}
		allDay := "false"
		if t.AllDay {
			allDay = "true"
		}
		due := t.DueDate
		if t.DueTime != "" {
			due = t.DueDate + "T" + t.DueTime + ":00"
		}
		err := w.Write([]string{
			"", lists[t.ListID], t.Title, t.Notes, checked,
			fmt.Sprintf("%d", t.Priority), due, allDay, strings.Join(tagNames, ","),
			t.Status, t.CreatedAt, t.CompletedAt, t.RepeatRule, t.ParentID,
		})
		if err != nil {
			return 0, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return 0, err
	}
	return len(b.String()), writeFile(path, []byte(b.String()))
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
