package service

import (
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// TagService 是标签相关的绑定服务。
type TagService struct {
	tags *store.TagStore
	hub  *core.Hub
}

// NewTagService 创建标签服务。
func NewTagService(tags *store.TagStore, hub *core.Hub) *TagService {
	return &TagService{tags: tags, hub: hub}
}

// All 返回全部标签与任务数量。
func (s *TagService) All() ([]model.Tag, error) {
	return s.tags.List(true)
}

// Create 创建标签。
func (s *TagService) Create(in model.TagInput) (model.Tag, error) {
	t, err := s.tags.Create(in)
	if err != nil {
		return model.Tag{}, err
	}
	s.hub.TagsChanged()
	return t, nil
}

// Update 更新标签。
func (s *TagService) Update(in model.TagInput) (model.Tag, error) {
	t, err := s.tags.Update(in)
	if err != nil {
		return model.Tag{}, err
	}
	s.hub.TagsChanged()
	s.hub.TasksChanged()
	return t, nil
}

// Delete 删除标签。
func (s *TagService) Delete(id string) error {
	if err := s.tags.Delete(id); err != nil {
		return err
	}
	s.hub.TagsChanged()
	s.hub.TasksChanged()
	return nil
}
