package update_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/update"
)

func TestDownloadRequiresChecksumAsset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("binary"))
	}))
	defer server.Close()
	checker := update.NewChecker("0.1.0")
	info := update.ReleaseInfo{DownloadURL: server.URL + "/todoflow.exe", DownloadName: "todoflow.exe"}
	if _, err := checker.Download(info, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "SHA256SUMS") {
		t.Fatalf("expected missing checksum error, got %v", err)
	}
}

func TestDownloadVerifiesChecksum(t *testing.T) {
	payload := []byte("binary")
	sum := sha256.Sum256(payload)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/SHA256SUMS.txt":
			_, _ = w.Write([]byte(hex.EncodeToString(sum[:]) + "  todoflow.exe\n"))
		default:
			_, _ = w.Write(payload)
		}
	}))
	defer server.Close()
	checker := update.NewChecker("0.1.0")
	info := update.ReleaseInfo{
		DownloadURL:  server.URL + "/todoflow.exe",
		DownloadName: "todoflow.exe",
		Assets:       []update.ReleaseAsset{{Name: "SHA256SUMS.txt", URL: server.URL + "/SHA256SUMS.txt"}},
	}
	target, err := checker.Download(info, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("downloaded file missing: %v", err)
	}
}

func TestDownloadRejectsUntrustedHost(t *testing.T) {
	checker := update.NewChecker("0.1.0")
	info := update.ReleaseInfo{DownloadURL: "https://evil.example/todoflow.exe", DownloadName: "todoflow.exe"}
	if _, err := checker.Download(info, t.TempDir(), nil); err == nil {
		t.Fatal("untrusted host should be rejected")
	}
}

func TestValidateInstallPath(t *testing.T) {
	dataDir := t.TempDir()
	updates := filepath.Join(dataDir, "updates")
	if err := os.MkdirAll(updates, 0o755); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(updates, "todoflow.exe")
	if _, err := update.ValidateInstallPath(inside, dataDir); err != nil {
		t.Fatalf("inside path rejected: %v", err)
	}
	outside := filepath.Join(dataDir, "evil.exe")
	if _, err := update.ValidateInstallPath(outside, dataDir); err == nil {
		t.Fatal("outside path should be rejected")
	}
	if _, err := update.ValidateInstallPath(filepath.Join(updates, "..", "evil.exe"), dataDir); err == nil {
		t.Fatal("traversal should be rejected")
	}
}
