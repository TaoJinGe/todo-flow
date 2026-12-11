package service

import (
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// ListService 是清单、清单文件夹与标签之外的导航数据服务。
type ListService struct {
	lists *store.ListStore
	hub   *core.Hub
}

// NewListService 创建清单服务。
func NewListService(lists *store.ListStore, hub *core.Hub) *ListService {
	return &ListService{lists: lists, hub: hub}
}

// All 返回全部清单与文件夹（含任务数量）。
func (s *ListService) All(includeArchived bool) ([]model.List, error) {
	return s.lists.List(includeArchived, true)
}

// Create 创建清单或文件夹。
func (s *ListService) Create(in model.ListInput) (model.List, error) {
	l, err := s.lists.Create(in)
	if err != nil {
		return model.List{}, err
	}
	s.hub.ListsChanged()
	return l, nil
}

// Update 更新清单或文件夹。
func (s *ListService) Update(in model.ListInput) (model.List, error) {
	l, err := s.lists.Update(in)
	if err != nil {
		return model.List{}, err
	}
	s.hub.ListsChanged()
	return l, nil
}

// Delete 删除清单（任务回到收集箱）或文件夹（子项回到根级）。
func (s *ListService) Delete(id string) error {
	if err := s.lists.Delete(id); err != nil {
		return err
	}
	s.hub.ListsChanged()
	s.hub.TasksChanged()
	return nil
}

// ClearTasks 清空清单内的任务（进回收站），清单保留，返回清空的任务数。
func (s *ListService) ClearTasks(id string) (int, error) {
	count, err := s.lists.ClearTasks(id)
	if err != nil {
		return 0, err
	}
	s.hub.TasksChanged()
	return count, nil
}

// DeleteWithTasks 删除清单并把其中的任务一起删除（进回收站），返回删除的任务数。
func (s *ListService) DeleteWithTasks(id string) (int, error) {
	count, err := s.lists.DeleteWithTasks(id)
	if err != nil {
		return 0, err
	}
	s.hub.ListsChanged()
	s.hub.TasksChanged()
	return count, nil
}

// Reorder 保存清单拖拽顺序。
func (s *ListService) Reorder(ids []string) error {
	if err := s.lists.Reorder(ids); err != nil {
		return err
	}
	s.hub.ListsChanged()
	return nil
}

// Get 读取单个清单。
func (s *ListService) Get(id string) (model.List, error) {
	return s.lists.Get(id)
}
