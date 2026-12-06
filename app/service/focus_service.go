package service

import (
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// FocusService 是专注会话的绑定服务。
type FocusService struct {
	focus *store.FocusStore
}

// NewFocusService 创建专注服务。
func NewFocusService(focus *store.FocusStore) *FocusService {
	return &FocusService{focus: focus}
}

// Save 保存一次专注记录。
func (s *FocusService) Save(in model.FocusSession) (model.FocusSession, error) {
	return s.focus.Save(in)
}

// List 返回日期范围内的专注记录。
func (s *FocusService) List(from, to string) ([]model.FocusSession, error) {
	return s.focus.List(from, to)
}

// Delete 删除专注记录。
func (s *FocusService) Delete(id string) error {
	return s.focus.Delete(id)
}
