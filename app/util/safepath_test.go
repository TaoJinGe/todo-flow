package util

import (
	"path/filepath"
	"testing"
)

func TestSafeJoin(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "task", "a.txt")
	if got, err := SafeJoin(root, inside); err != nil || got != inside {
		t.Fatalf("inside path rejected: %q %v", got, err)
	}
	cases := []string{
		filepath.Join(root, "..", "escape.txt"),
		filepath.Join(root, "task", "..", "..", "escape.txt"),
		`C:\Windows\System32\calc.exe`,
		`\\server\share\payload.exe`,
	}
	for _, candidate := range cases {
		if _, err := SafeJoin(root, candidate); err == nil {
			t.Fatalf("expected rejection for %q", candidate)
		}
	}
}

func TestIsSafeID(t *testing.T) {
	for _, id := range []string{"", ".", "..", `a\b`, "a/b", `C:evil`, "../x"} {
		if IsSafeID(id) {
			t.Fatalf("expected unsafe id %q", id)
		}
	}
	if !IsSafeID("2b10bd8c-3e61-4df3-b0ce-819bb0f03385") {
		t.Fatal("uuid should be safe")
	}
}
