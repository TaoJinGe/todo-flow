package platform

import "testing"

func TestOpenURLRejectsUnsafeSchemes(t *testing.T) {
	cases := []string{
		"javascript:alert(1)",
		"file:///C:/Windows/System32/calc.exe",
		"ms-settings:privacy",
		"https://",
		"https://example.com/\r\ncalc.exe",
		"",
	}
	for _, candidate := range cases {
		if err := OpenURL(candidate); err == nil {
			t.Fatalf("expected rejection for %q", candidate)
		}
	}
}

func TestOpenPathRejectsEmpty(t *testing.T) {
	if err := OpenPath("  "); err == nil {
		t.Fatal("expected empty path rejection")
	}
}
