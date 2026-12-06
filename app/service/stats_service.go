package service

import (
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// StatsService 是统计数据的绑定服务。
type StatsService struct {
	stats *store.StatsStore
}

// NewStatsService 创建统计服务。
func NewStatsService(stats *store.StatsStore) *StatsService {
	return &StatsService{stats: stats}
}

// Overview 返回统计概览。
func (s *StatsService) Overview() (model.StatsOverview, error) {
	return s.stats.Overview()
}

// Trend 返回最近 days 天的趋势数据。
func (s *StatsService) Trend(days int) ([]model.TrendPoint, error) {
	return s.stats.Trend(days)
}
