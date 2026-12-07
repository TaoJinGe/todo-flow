// Package update 实现基于 GitHub Releases 的检查更新与安全下载。
package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// RepoAPI 是固定的发布仓库地址。
const RepoAPI = "https://api.github.com/repos/TaoJinGe/todo-flow/releases/latest"

// ReleaseAsset 是发布附件。
type ReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browserUrl"`
	Size int64  `json:"size"`
}

// ReleaseInfo 是检查更新结果。
type ReleaseInfo struct {
	CurrentVersion string         `json:"currentVersion"`
	LatestVersion  string         `json:"latestVersion"`
	HasUpdate      bool           `json:"hasUpdate"`
	ReleaseURL     string         `json:"releaseUrl"`
	Notes          string         `json:"notes"`
	PublishedAt    string         `json:"publishedAt"`
	CheckedAt      string         `json:"checkedAt"`
	Assets         []ReleaseAsset `json:"assets"`
	DownloadURL    string         `json:"downloadUrl"`
	DownloadName   string         `json:"downloadName"`
}

// Checker 负责查询 GitHub Releases。
type Checker struct {
	Version string
	Client  *http.Client
}

// NewChecker 创建检查器。
func NewChecker(version string) *Checker {
	return &Checker{Version: version, Client: &http.Client{Timeout: 20 * time.Second}}
}

type githubRelease struct {
	TagName     string `json:"tag_name"`
	HTMLURL     string `json:"html_url"`
	Body        string `json:"body"`
	PublishedAt string `json:"published_at"`
	Assets      []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	} `json:"assets"`
}

// Check 查询最新版本并按当前平台挑选下载附件。
func (c *Checker) Check() (ReleaseInfo, error) {
	info := ReleaseInfo{CurrentVersion: c.Version, CheckedAt: time.Now().UTC().Format(time.RFC3339)}
	req, err := http.NewRequest(http.MethodGet, RepoAPI, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("User-Agent", "TodoFlow/"+c.Version)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := c.Client.Do(req)
	if err != nil {
		return info, fmt.Errorf("无法访问 GitHub Releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return info, fmt.Errorf("仓库尚未发布任何正式版本")
	}
	if resp.StatusCode != http.StatusOK {
		return info, fmt.Errorf("GitHub 返回 %s", resp.Status)
	}
	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4*1024*1024)).Decode(&rel); err != nil {
		return info, fmt.Errorf("解析发布信息失败: %w", err)
	}
	info.LatestVersion = strings.TrimPrefix(rel.TagName, "v")
	info.ReleaseURL = rel.HTMLURL
	info.Notes = rel.Body
	info.PublishedAt = rel.PublishedAt
	info.HasUpdate = CompareVersions(info.LatestVersion, info.CurrentVersion) > 0
	for _, a := range rel.Assets {
		info.Assets = append(info.Assets, ReleaseAsset{Name: a.Name, URL: a.BrowserDownloadURL, Size: a.Size})
	}
	if target := PickAsset(info.Assets); target != nil {
		info.DownloadURL = target.URL
		info.DownloadName = target.Name
	}
	return info, nil
}

// PickAsset 按平台与架构挑选最合适的安装包。
func PickAsset(assets []ReleaseAsset) *ReleaseAsset {
	osName := runtime.GOOS
	arch := runtime.GOARCH
	preferred := []string{}
	switch osName {
	case "windows":
		if arch == "arm64" {
			preferred = []string{"windows-arm64-setup", "windows-arm64.zip"}
		} else {
			preferred = []string{"windows-amd64-setup", "windows-amd64.zip", "windows-x64"}
		}
	case "darwin":
		preferred = []string{"darwin-universal.dmg", "darwin-universal.zip", "darwin-" + arch}
	default:
		preferred = []string{"linux-" + arch}
	}
	lower := make([]string, len(assets))
	for i, a := range assets {
		lower[i] = strings.ToLower(a.Name)
	}
	for _, key := range preferred {
		for i, name := range lower {
			if strings.Contains(name, key) && !strings.Contains(name, "sha256") {
				return &assets[i]
			}
		}
	}
	return nil
}

// CompareVersions 比较语义化版本，a > b 返回 1。
func CompareVersions(a, b string) int {
	pa := parseVersion(a)
	pb := parseVersion(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseVersion(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v = strings.SplitN(v, "-", 2)[0]
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}

// Download 下载更新附件到 updates 目录，并校验 SHA256SUMS（若发布中包含）。
func (c *Checker) Download(info ReleaseInfo, dataDir string, progress func(downloaded, total int64)) (string, error) {
	if info.DownloadURL == "" || info.DownloadName == "" {
		return "", fmt.Errorf("当前平台没有可用的安装包")
	}
	if !trustedUpdateURL(info.DownloadURL) {
		return "", fmt.Errorf("更新下载地址不受信任")
	}
	dir := filepath.Join(dataDir, "updates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(dir, filepath.Base(info.DownloadName))
	req, err := http.NewRequest(http.MethodGet, info.DownloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "TodoFlow/"+c.Version)
	resp, err := c.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败: %s", resp.Status)
	}
	out, err := os.Create(target)
	if err != nil {
		return "", err
	}
	defer out.Close()
	buf := make([]byte, 64*1024)
	var done int64
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return "", err
			}
			done += int64(n)
			if progress != nil {
				progress(done, resp.ContentLength)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}
	sumURL := ""
	sigURL := ""
	for _, a := range info.Assets {
		if strings.EqualFold(a.Name, "SHA256SUMS.txt") {
			sumURL = a.URL
		}
		if strings.EqualFold(a.Name, "SHA256SUMS.txt.sig") {
			sigURL = a.URL
		}
	}
	if sumURL == "" {
		_ = os.Remove(target)
		return "", fmt.Errorf("发布缺少 SHA256SUMS.txt，已拒绝下载安装包")
	}
	if !trustedUpdateURL(sumURL) || (sigURL != "" && !trustedUpdateURL(sigURL)) {
		_ = os.Remove(target)
		return "", fmt.Errorf("校验文件地址不受信任")
	}
	if err := verifyChecksum(c.Client, sumURL, sigURL, target, filepath.Base(target)); err != nil {
		_ = os.Remove(target)
		return "", err
	}
	return target, nil
}

// trustedUpdateURL 只允许 GitHub 官方资产与本地测试地址，禁止明文 HTTP（localhost 例外）。
func trustedUpdateURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	localhost := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if parsed.Scheme == "http" {
		if !localhost {
			return false
		}
	} else if parsed.Scheme != "https" {
		return false
	}
	if localhost {
		return true
	}
	allowed := map[string]bool{
		"github.com":                            true,
		"api.github.com":                        true,
		"objects.githubusercontent.com":         true,
		"github-releases.githubusercontent.com": true,
		"release-assets.githubusercontent.com":  true,
		"raw.githubusercontent.com":             true,
		"codeload.github.com":                   true,
	}
	return allowed[host]
}
