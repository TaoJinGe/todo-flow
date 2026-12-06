package store_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/app/model"
)

// TestLargeDatasetPerformance 建立 5000 个任务，验证列表查询与搜索在合理时间内完成。
// 仅作为性能回归基线，不写入任何用户数据。
func TestLargeDatasetPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("skip large dataset in -short")
	}
	f := newFixture(t)
	const total = 5000
	start := time.Now()
	for i := 0; i < total; i++ {
		title := fmt.Sprintf("性能任务 %d", i)
		input := model.TaskInput{Title: &title}
		if i%5 == 0 {
			due := "2026-01-" + fmt.Sprintf("%02d", (i%28)+1)
			input.DueDate = &due
		}
		if _, err := f.tasks.Create(input, false); err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
	}
	seedDuration := time.Since(start)
	if seedDuration > 60*time.Second {
		t.Fatalf("seeding too slow: %v", seedDuration)
	}

	queryStart := time.Now()
	tasks, err := f.tasks.List(model.TaskQuery{View: "all", Limit: 6000, SortBy: "due"})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	listDuration := time.Since(queryStart)
	if len(tasks) != total {
		t.Fatalf("expected %d tasks, got %d", total, len(tasks))
	}
	if listDuration > 2*time.Second {
		t.Fatalf("list query too slow: %v", listDuration)
	}

	searchStart := time.Now()
	found, err := f.tasks.KeywordSearch("性能任务 199")
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	searchDuration := time.Since(searchStart)
	if len(found) != 11 { // 199, 1990-1999
		t.Fatalf("unexpected search results: %d", len(found))
	}
	if searchDuration > 2*time.Second {
		t.Fatalf("search too slow: %v", searchDuration)
	}
	t.Logf("seed=%v list=%v search=%v tasks=%d", seedDuration, listDuration, searchDuration, len(tasks))
}
