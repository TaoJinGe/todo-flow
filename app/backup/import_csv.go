package backup

import (
	"fmt"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// TickTickCSVImporter 导入滴答清单 / TickTick 的 CSV 备份。
// 真实备份（v7.2）结构：3 条元信息（Date / Version / Status）→ 表头 → 任务行。
// Column Name 是清单内的看板列，对应本项目的分组（section）。
type TickTickCSVImporter struct {
	lists    *store.ListStore
	tags     *store.TagStore
	tasks    *store.TaskStore
	sections *store.SectionStore
}

// NewTickTickCSVImporter 创建 CSV 导入器。
func NewTickTickCSVImporter(lists *store.ListStore, tags *store.TagStore, tasks *store.TaskStore, sections *store.SectionStore) *TickTickCSVImporter {
	return &TickTickCSVImporter{lists: lists, tags: tags, tasks: tasks, sections: sections}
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
	pendingChecklists := map[int][]string{} // 行号 -> 清单条目

	existingFolders, _ := im.lists.List(true, false)
	for _, l := range existingFolders {
		if l.Kind == "folder" {
			folderIDs[l.Name] = l.ID
		} else {
			listIDs[l.Name] = l.ID
		}
	}

	var firstErr error
	for rowIndex, row := range rows {
		title := row["title"]
		if title == "" {
			continue
		}
		listID, ok, err := im.ensureList(row, folderIDs, listIDs, &result)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if !ok {
			continue
		}
		// 列已经建成了清单，这里不再重复建分组
		sectionID := ""

		notes := row["content"]
		kind := strings.ToUpper(strings.TrimSpace(row["kind"]))
		if kind == "CHECKLIST" || parseBool(row["is check list"]) {
			var items []string
			notes, items = splitChecklist(row["content"])
			if len(items) > 0 {
				pendingChecklists[rowIndex] = items
			}
		}

		priority := parsePriority(row["priority"])
		task := model.TaskInput{Title: &title, ListID: &listID, Notes: &notes, Priority: &priority}
		if sectionID != "" {
			task.SectionID = &sectionID
		}
		dueDate, dueTime, allDay := parseDue(row["due date"], row["is all day"])
		done := statusDone(row["status"], row["is checked"])
		statusKey := model.StatusTodo
		if done {
			statusKey = model.StatusDone
		}
		if exists, checkErr := im.tasks.ExistsByTitleDueInListStatus(listID, title, dueDate, statusKey); checkErr == nil && exists {
			result.Skipped++
			continue
		}
		if dueDate != "" {
			task.DueDate = &dueDate
			if dueTime != "" {
				task.DueTime = &dueTime
			}
			task.AllDay = &allDay
		}
		if startDate, startTime, _ := parseDue(row["start date"], row["is all day"]); startDate != "" {
			task.StartDate = &startDate
			if startTime != "" {
				task.StartTime = &startTime
			}
		}
		if repeat := parseRepeat(row["repeat"]); repeat != "" {
			task.RepeatRule = &repeat
		}
		if statusDone(row["status"], row["is checked"]) {
			status := model.StatusDone
			task.Status = &status
		}
		if tagIDs := im.ensureTags(row["tags"], tagIDs, &result); len(tagIDs) > 0 {
			task.TagIDs = &tagIDs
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
		if items, ok := pendingChecklists[rowIndex]; ok {
			delete(pendingChecklists, rowIndex)
			im.createChecklistItems(created.ID, listID, sectionID, items, &result)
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

// ensureList 复用已有清单，缺目录/清单时创建。
// 滴答清单的「看板列」（Column Name）在本项目里直接建成清单：
// 本项目的看板首页就是「一个清单 = 一列」，这样导入后立刻恢复原来的列布局。
func (im *TickTickCSVImporter) ensureList(row map[string]string, folderIDs, listIDs map[string]string, result *ImportResult) (string, bool, error) {
	listName := strings.TrimSpace(row["column name"])
	if listName == "" {
		listName = row["list name"]
	}
	if listName == "" {
		listName = "Inbox"
	}
	if id, ok := listIDs[listName]; ok {
		return id, true, nil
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
				return "", false, err
			}
			folderIDs[folderName] = folder.ID
			folderID = folder.ID
			result.Lists++
		}
	}
	name := listName
	kind := "list"
	view := "board"
	if strings.EqualFold(row["view mode"], "board") || strings.EqualFold(row["view mode"], "kanban") {
		view = "board"
	}
	created, err := im.lists.Create(model.ListInput{Name: &name, Kind: &kind, FolderID: &folderID, ViewMode: &view})
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		return "", false, err
	}
	listIDs[listName] = created.ID
	result.Lists++
	return created.ID, true, nil
}

// ensureSection 按「Column Name」创建/复用清单内的分组。
func (im *TickTickCSVImporter) ensureSection(name, listID string, cache map[string]string, result *ImportResult) string {
	name = strings.TrimSpace(name)
	if name == "" || im.sections == nil {
		return ""
	}
	key := listID + "\x00" + name
	if id, ok := cache[key]; ok {
		return id
	}
	created, err := im.sections.Create(listID, name)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("分组「%s」: %v", name, err))
		return ""
	}
	cache[key] = created.ID
	result.Sections++
	return created.ID
}

// ensureTags 按逗号拆分标签名并复用/创建。
func (im *TickTickCSVImporter) ensureTags(raw string, cache map[string]string, result *ImportResult) []string {
	if raw == "" {
		return nil
	}
	ids := []string{}
	for _, name := range strings.Split(raw, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		id, ok := cache[name]
		if !ok {
			created, err := im.tags.Create(model.TagInput{Name: &name})
			if err != nil {
				result.Errors = append(result.Errors, err.Error())
				continue
			}
			cache[name] = created.ID
			id = created.ID
			result.Tags++
		}
		ids = append(ids, id)
	}
	return ids
}

// createChecklistItems 把清单条目建成本任务的子任务。
func (im *TickTickCSVImporter) createChecklistItems(parentID, listID, sectionID string, items []string, result *ImportResult) {
	for _, item := range items {
		title := item
		child := model.TaskInput{Title: &title, ListID: &listID, ParentID: &parentID}
		if sectionID != "" {
			child.SectionID = &sectionID
		}
		if _, err := im.tasks.Create(child, false); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("「%s」: %v", title, err))
			continue
		}
		result.Tasks++
	}
}
