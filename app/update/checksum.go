package update

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// fetchBytes 下载小型文本资源（校验清单/签名），限制 1MB。
func fetchBytes(client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "TodoFlow")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载失败: %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
}

// verifyChecksum 下载 SHA256SUMS.txt 并校验目标文件。
// 若构建配置了签名公钥，必须先验证清单签名，再信任清单中的哈希。
func verifyChecksum(client *http.Client, sumURL, sigURL, filePath, fileName string) error {
	sums, err := fetchBytes(client, sumURL)
	if err != nil {
		return fmt.Errorf("下载校验清单失败: %w", err)
	}
	if SignatureAvailable() {
		if sigURL == "" {
			return fmt.Errorf("发布缺少 SHA256SUMS.txt.sig，已拒绝安装")
		}
		signature, err := fetchBytes(client, sigURL)
		if err != nil {
			return fmt.Errorf("下载签名失败: %w", err)
		}
		if err := VerifyDetached(string(sums), string(signature)); err != nil {
			return err
		}
	}
	expected := ""
	scanner := bufio.NewScanner(bytes.NewReader(sums))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name == fileName {
			expected = strings.ToLower(fields[0])
			break
		}
	}
	if expected == "" {
		return fmt.Errorf("校验清单中未找到 %s", fileName)
	}
	actual, err := sha256File(filePath)
	if err != nil {
		return err
	}
	if actual != expected {
		return fmt.Errorf("文件校验失败：期望 %s，实际 %s", expected, actual)
	}
	return nil
}

func sha256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
