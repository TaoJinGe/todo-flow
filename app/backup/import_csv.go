package backup

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// TickTickCSVImporter 导入滴答清单 / TickTick 的 CSV 备份。
// 真实导出格式包含若干行元信息，然后是以 Folder Name、List Name、Title 开头的表头。
// 参考：https://github.com/OpenTodoApp/OpenTodo/blob/main/docs/import.md
type TickTickCSVImporter struct {
	lists *store.ListStore
	tags  *store.TagStore
	tasks *store.TaskStore
}

// NewTickTickCSVImporter 创建 CSV 导入器。
func NewTickTickCSVImporter(lists *store.ListStore, tags *store.TagStore, tasks *store.TaskStore) *TickTickCSVImporter {
	return &TickTickCSVImporter{lists: lists, tags: tags, tasks: tasks}
}

// Import 执行导入；apply=false 时只统计预览。
func (im *TickTickCSVImporter) Import(path string, apply bool) (ImportResult, error) {
	rows, err := ParseTickTickCSV(path)
	if err != nil {
		return ImportResult{}, err
	}
	result := ImportResult{Source: "ticktick-csv", Preview: len(rows), Tasks: 0}
	if !apply {
		result.Tasks = len(rows)
		return result, nil
	}
	folderIDs := map[string]string{}
	listIDs := map[string]string{}
	tagIDs := map[string]string{}
	oldToNew := map[string]string{}
	pendingParents := map[string]string{}

	existingFolders, _ := im.lists.List(true, false)
	for _, l := range existingFolders {
		if l.Kind == "folder" {
			folderIDs[l.Name] = l.ID
		} else {
			listIDs[l.Name] = l.ID
		}
	}

	var firstErr error
	for _, row := range rows {
		title := row["title"]
		if title == "" {
			continue
		}
		listName := row["list name"]
		if listName == "" {
			listName = "Inbox"
		}
		folderName := row["folder name"]
		folderID := ""
		if folderName != "" {
			if id, ok := folderIDs[folderName]; ok {
				folderID = id
			} else {
				folder, err := im.lists.Create(model.ListInput{Name: &folderName, Kind: strPtr("folder")})
				if err != nil {
					result.Errors = append(result.Errors, err.Error())
					continue
				}
				folderIDs[folderName] = folder.ID
				folderID = folder.ID
				result.Lists++
			}
		}
		listID, ok := listIDs[listName]
		if !ok {
			name := listName
			kind := "list"
			view := "board"
			if strings.EqualFold(row["view mode"], "kanban") {
				view = "board"
			}
			folder := folderID
			created, err := im.lists.Create(model.ListInput{Name: &name, Kind: &kind, FolderID: &folder, ViewMode: &view})
			if err != nil {
				result.Errors = append(result.Errors, err.Error())
				continue
			}
			listIDs[listName] = created.ID
			listID = created.ID
			result.Lists++
		}
		task := model.TaskInput{Title: &title, ListID: &listID}
		notes := row["content"]
		task.Notes = &notes
		priority := parsePriority(row["priority"])
		task.Priority = &priority
		dueDate, dueTime, allDay := parseDue(row["due date"], row["is all day"])
		if exists, checkErr := im.tasks.ExistsByTitleDueInList(listID, title, dueDate); checkErr == nil && exists {
			result.Skipped++
			continue
		}
		if dueDate != "" {
			task.DueDate = &dueDate
			if dueTime != "" {
				task.DueTime = &dueTime
			}
		}
		if allDay {
			task.AllDay = &allDay
		}
		if isChecked(row["is checked"]) {
			status := model.StatusDone
			task.Status = &status
		}
		var pendingTags []string
		if raw := row["tags"]; raw != "" {
			for _, name := range strings.Split(raw, ",") {
				name = strings.TrimSpace(name)
				if name == "" {
					continue
				}
				id, ok := tagIDs[name]
				if !ok {
					created, err := im.tags.Create(model.TagInput{Name: &name})
					if err != nil {
						result.Errors = append(result.Errors, err.Error())
						continue
					}
					tagIDs[name] = created.ID
					id = created.ID
					result.Tags++
				}
				pendingTags = append(pendingTags, id)
			}
		}
		if len(pendingTags) > 0 {
			task.TagIDs = &pendingTags
		}
		created, err := im.tasks.Create(task, false)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			result.Errors = append(result.Errors, fmt.Sprintf("「%s」: %v", title, err))
			continue
		}
		result.Tasks++
		if legacyID := row["taskid"]; legacyID != "" {
			oldToNew[legacyID] = created.ID
		}
		if parent := row["parentid"]; parent != "" {
			pendingParents[created.ID] = parent
		}
	}
	// 第二轮：补父子关系。
	for childID, legacyParent := range pendingParents {
		if newParent, ok := oldToNew[legacyParent]; ok {
			if _, err := im.tasks.Update(model.TaskInput{ID: childID, ParentID: &newParent}); err != nil {
				result.Errors = append(result.Errors, err.Error())
			}
		}
	}
	if firstErr != nil && result.Tasks == 0 {
		return result, firstErr
	}
	return result, nil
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
func parseDue(raw, allDayRaw string) (string, string, bool) {
	if raw == "" {
		return "", "", false
	}
	trimmed := strings.TrimSpace(raw)
	allDay := strings.EqualFold(allDayRaw, "true") || strings.EqualFold(allDayRaw, "1")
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
			if strings.Contains(layout, "15:04") {
				if allDay {
					return t.Format(util.DateLayout), "", true
				}
				return t.Format(util.DateLayout), t.Format("15:04"), false
			}
			return t.Format(util.DateLayout), "", true
		}
	}
	return "", "", false
}

func isChecked(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes", "checked", "completed":
		return true
	}
	return false
}

func strPtr(s string) *string { return &s }
