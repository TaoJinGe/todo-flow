// Package service 暴露给前端的 Wails 服务。每个服务只负责一个业务域。
package service

import (
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// TaskService 是任务相关的绑定服务。
type TaskService struct {
	tasks    *store.TaskStore
	sections *store.SectionStore
	settings *store.SettingsStore
	hub      *core.Hub
}

// NewTaskService 创建任务服务。
func NewTaskService(tasks *store.TaskStore, sections *store.SectionStore, settings *store.SettingsStore, hub *core.Hub) *TaskService {
	return &TaskService{tasks: tasks, sections: sections, settings: settings, hub: hub}
}

// Sections 返回清单内的自定义分组。
func (s *TaskService) Sections(listID string) ([]model.TaskSection, error) {
	return s.sections.List(listID)
}

// CreateSection 新建自定义分组。
func (s *TaskService) CreateSection(listID, name string) (model.TaskSection, error) {
	item, err := s.sections.Create(listID, name)
	if err != nil {
		return model.TaskSection{}, err
	}
	s.hub.TasksChanged()
	return item, nil
}

// RenameSection 重命名自定义分组。
func (s *TaskService) RenameSection(id, name string) (model.TaskSection, error) {
	item, err := s.sections.Rename(id, name)
	if err != nil {
		return model.TaskSection{}, err
	}
	s.hub.TasksChanged()
	return item, nil
}

// DeleteSection 删除自定义分组并把任务移回未分组。
func (s *TaskService) DeleteSection(id string) error {
	if err := s.sections.Delete(id); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// ReorderSections 调整自定义分组顺序。
func (s *TaskService) ReorderSections(ids []string) error {
	if err := s.sections.Reorder(ids); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// List 查询任务列表。
func (s *TaskService) List(q model.TaskQuery) ([]model.Task, error) {
	return s.tasks.List(q)
}

// Groups 按分组维度查询任务（看板列）。
func (s *TaskService) Groups(q model.TaskQuery) ([]model.TaskGroup, error) {
	return s.tasks.Groups(q)
}

// Get 读取任务详情。
func (s *TaskService) Get(id string) (model.TaskDetail, error) {
	return s.tasks.GetDetail(id)
}

// Create 创建任务，插入位置遵循任务偏好。
func (s *TaskService) Create(in model.TaskInput) (model.Task, error) {
	t, err := s.tasks.Create(in, s.settings.Bool("tasks.insertAtTop"))
	if err != nil {
		return model.Task{}, err
	}
	s.hub.TasksChanged()
	return t, nil
}

// Update 更新任务。
func (s *TaskService) Update(in model.TaskInput) (model.Task, error) {
	t, err := s.tasks.Update(in)
	if err != nil {
		return model.Task{}, err
	}
	s.hub.TasksChanged()
	return t, nil
}

// SetStatus 完成或取消完成任务。
func (s *TaskService) SetStatus(id string, done bool) (model.Task, error) {
	t, err := s.tasks.SetStatus(id, done)
	if err != nil {
		return model.Task{}, err
	}
	s.hub.TasksChanged()
	return t, nil
}

// Delete 把任务移入回收站。
func (s *TaskService) Delete(id string) error {
	return s.BulkDelete([]string{id})
}

// BulkDelete 批量软删除任务（单事务，单次刷新）。
func (s *TaskService) BulkDelete(ids []string) error {
	if err := s.tasks.DeleteMany(ids); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// Restore 从回收站恢复任务。
func (s *TaskService) Restore(id string) error {
	return s.BulkRestore([]string{id})
}

// BulkRestore 批量恢复任务（单事务，单次刷新）。
func (s *TaskService) BulkRestore(ids []string) error {
	if err := s.tasks.RestoreMany(ids); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// EmptyTrash 永久清空回收站，返回删除数量。
func (s *TaskService) EmptyTrash() (int, error) {
	n, err := s.tasks.EmptyTrash()
	if err != nil {
		return 0, err
	}
	s.hub.TasksChanged()
	return n, nil
}

// Purge 永久删除回收站中的单个任务。
func (s *TaskService) Purge(id string) error {
	if err := s.tasks.PurgeTask(id); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// Move 移动任务到其它清单。
func (s *TaskService) Move(id, listID string) error {
	if err := s.tasks.MoveToList(id, listID); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// Reorder 保存看板或列表中的手动排序。
func (s *TaskService) Reorder(listID string, ids []string) error {
	if err := s.tasks.Reorder(listID, ids); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// Duplicate 复制任务。
func (s *TaskService) Duplicate(id string) (model.Task, error) {
	t, err := s.tasks.Duplicate(id)
	if err != nil {
		return model.Task{}, err
	}
	s.hub.TasksChanged()
	return t, nil
}

// Bulk 批量更新任务。
func (s *TaskService) Bulk(ids []string, in model.TaskInput) (int, error) {
	n, err := s.tasks.BulkUpdate(ids, in)
	if err != nil {
		return 0, err
	}
	s.hub.TasksChanged()
	return n, nil
}

// AddReminder 添加提醒。offsetMinutes >= 0 表示相对到期时间，absolute 用于绝对时间。
func (s *TaskService) AddReminder(taskID string, offsetMinutes int, absolute string) (model.Reminder, error) {
	r, err := s.tasks.AddReminder(taskID, offsetMinutes, absolute)
	if err != nil {
		return model.Reminder{}, err
	}
	s.hub.TasksChanged()
	return r, nil
}

// DeleteReminder 删除提醒。
func (s *TaskService) DeleteReminder(id string) error {
	if err := s.tasks.DeleteReminder(id); err != nil {
		return err
	}
	s.hub.TasksChanged()
	return nil
}

// Counts 返回各视图任务数量。
func (s *TaskService) Counts() (map[string]int, error) {
	return s.tasks.Counts()
}

// Search 全局搜索任务。
func (s *TaskService) Search(keyword string) ([]model.Task, error) {
	return s.tasks.KeywordSearch(keyword)
}

// Trash 返回回收站任务。
func (s *TaskService) Trash() ([]model.Task, error) {
	return s.tasks.TrashList()
}

// PurgeTrash 按保留天数清理回收站（由设置或启动任务调用）。
func (s *TaskService) PurgeTrash(days int) (int, error) {
	return s.tasks.PurgeTrashOlderThan(days)
}
