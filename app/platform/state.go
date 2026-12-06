package platform

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// windowState 是持久化的窗口几何状态。
type windowState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
	Valid     bool `json:"valid"`
}

// stateStore 负责窗口状态的读写与防线保护。
type stateStore struct {
	path string
	mu   sync.Mutex
}

func newStateStore(dir string) *stateStore {
	return &stateStore{path: filepath.Join(dir, "window-state.json")}
}

func (s *stateStore) load() windowState {
	s.mu.Lock()
	defer s.mu.Unlock()
	var st windowState
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		return windowState{}
	}
	return st
}

func (s *stateStore) save(st windowState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0o755)
	_ = os.WriteFile(s.path, raw, 0o600)
}

// visibleOnAnyScreen 判断窗口矩形是否与任一显示器有足够交集。
func visibleOnAnyScreen(app *application.App, x, y, w, h int) bool {
	screens := app.Screen.GetAll()
	if len(screens) == 0 {
		return true
	}
	for _, sc := range screens {
		b := sc.Bounds
		ix := maxInt(x, b.X)
		iy := maxInt(y, b.Y)
		ax := minInt(x+w, b.X+b.Width)
		ay := minInt(y+h, b.Y+b.Height)
		if ax-ix >= 120 && ay-iy >= 80 {
			return true
		}
	}
	return false
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
