package platform

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// secretStore 保存同步令牌等敏感凭据。Windows 使用 DPAPI 加密。
type secretStore struct {
	path string
	mu   sync.Mutex
}

var (
	secrets   *secretStore
	secretsMu sync.Mutex
)

// InitSecrets 初始化凭据存储目录。
func InitSecrets(dataDir string) {
	secretsMu.Lock()
	defer secretsMu.Unlock()
	secrets = &secretStore{path: filepath.Join(dataDir, "secrets.json")}
}

func (s *secretStore) load() map[string]string {
	out := map[string]string{}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	return out
}

func (s *secretStore) save(values map[string]string) error {
	raw, err := json.Marshal(values)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.path, raw, 0o600)
}

// SaveSecret 加密保存一个凭据。
func SaveSecret(key, value string) error {
	secretsMu.Lock()
	store := secrets
	secretsMu.Unlock()
	if store == nil {
		return nil
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	values := store.load()
	encrypted, err := dpapiProtect([]byte(value))
	if err != nil {
		return err
	}
	if value == "" {
		delete(values, key)
	} else {
		values[key] = base64.StdEncoding.EncodeToString(encrypted)
	}
	return store.save(values)
}

// LoadSecret 读取并解密一个凭据。
func LoadSecret(key string) string {
	secretsMu.Lock()
	store := secrets
	secretsMu.Unlock()
	if store == nil {
		return ""
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	values := store.load()
	raw, ok := values[key]
	if !ok {
		return ""
	}
	encrypted, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return ""
	}
	plain, err := dpapiUnprotect(encrypted)
	if err != nil {
		return ""
	}
	return string(plain)
}

// ClearSecrets 删除全部凭据（退出登录时使用）。
func ClearSecrets() {
	secretsMu.Lock()
	store := secrets
	secretsMu.Unlock()
	if store == nil {
		return
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	_ = store.save(map[string]string{})
}
