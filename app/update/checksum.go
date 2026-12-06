package update

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// verifyChecksum 下载 SHA256SUMS.txt 并校验目标文件。
// 若清单中没有该文件，则返回错误（不放过未校验的安装包）。
func verifyChecksum(client *http.Client, sumURL, filePath, fileName string) error {
	req, err := http.NewRequest(http.MethodGet, sumURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "TodoFlow")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载校验清单失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载校验清单失败: %s", resp.Status)
	}
	expected := ""
	scanner := bufio.NewScanner(io.LimitReader(resp.Body, 1024*1024))
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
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
