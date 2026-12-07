package sync

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client 是同步服务端的 HTTP 客户端。
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// NewClient 创建客户端。
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("重定向次数过多")
				}
				if len(via) > 0 {
					if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
						return fmt.Errorf("拒绝从 HTTPS 降级重定向")
					}
					if !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
						return fmt.Errorf("拒绝跨主机重定向")
					}
				}
				return nil
			},
		},
	}
}

// ValidateServerURL 要求 https；仅本机开发地址允许 http。
func ValidateServerURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("服务器地址无效")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("服务器地址不能包含凭据、查询参数或片段")
	}
	host := strings.ToLower(parsed.Hostname())
	localhost := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if parsed.Scheme == "http" {
		if !localhost {
			return fmt.Errorf("服务器地址必须使用 HTTPS（本机开发地址除外）")
		}
		return nil
	}
	if parsed.Scheme != "https" {
		return fmt.Errorf("服务器地址必须使用 HTTPS")
	}
	return nil
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	DeviceName string `json:"deviceName"`
	Platform   string `json:"platform"`
}

func (c *Client) do(method, path, token string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "TodoFlow-Desktop")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("无法连接同步服务: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		var payload struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		if json.Unmarshal(raw, &payload) == nil {
			apiErr.Code = payload.Error
			apiErr.Message = payload.Message
			if apiErr.Message == "" {
				apiErr.Message = payload.Error
			}
		}
		return apiErr
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// Login 登录并登记设备。
func (c *Client) Login(email, password, deviceName, platform string) (AuthResponse, error) {
	var out AuthResponse
	err := c.do(http.MethodPost, "/api/auth/login", "", loginRequest{
		Email: email, Password: password, DeviceName: deviceName, Platform: platform,
	}, &out)
	return out, err
}

// Register 注册新账号。
func (c *Client) Register(email, password, deviceName, platform string) (AuthResponse, error) {
	var out AuthResponse
	err := c.do(http.MethodPost, "/api/auth/register", "", loginRequest{
		Email: email, Password: password, DeviceName: deviceName, Platform: platform,
	}, &out)
	return out, err
}

// Push 推送本地变更。
func (c *Client) Push(token string, req PushRequest) (PushResponse, error) {
	var out PushResponse
	err := c.do(http.MethodPost, "/api/sync/push", token, req, &out)
	return out, err
}

// Pull 拉取增量变更。
func (c *Client) Pull(token string, since int64, limit int) (PullResponse, error) {
	var out PullResponse
	path := fmt.Sprintf("/api/sync/pull?since=%d&limit=%d", since, limit)
	err := c.do(http.MethodGet, path, token, nil, &out)
	return out, err
}

// Devices 返回设备列表。
func (c *Client) Devices(token string) ([]Device, error) {
	var out struct {
		Devices []Device `json:"devices"`
	}
	err := c.do(http.MethodGet, "/api/devices", token, nil, &out)
	if err != nil {
		return nil, err
	}
	return out.Devices, nil
}

// Logout 吊销当前设备（服务端 POST /api/auth/logout）。
func (c *Client) Logout(token string) error {
	return c.do(http.MethodPost, "/api/auth/logout", token, nil, nil)
}

// RevokeDevice 吊销设备。
func (c *Client) RevokeDevice(token, id string) error {
	return c.do(http.MethodDelete, "/api/devices/"+id, token, nil, nil)
}

// Health 检查服务端可用性。
func (c *Client) Health() error {
	var out map[string]any
	return c.do(http.MethodGet, "/api/health", "", nil, &out)
}
