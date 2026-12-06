// Package sync 实现桌面端与服务端之间的增量同步。
package sync

import "encoding/json"

// Mutation 是一条待推送的本地变更。
type Mutation struct {
	MutationID string          `json:"mutationId"`
	Entity     string          `json:"entity"`
	EntityID   string          `json:"entityId"`
	Op         string          `json:"op"`
	Payload    json.RawMessage `json:"payload"`
	UpdatedAt  string          `json:"updatedAt"`
}

// PushRequest 是推送请求体。
type PushRequest struct {
	DeviceID  string     `json:"deviceId"`
	Mutations []Mutation `json:"mutations"`
}

// PushResult 是单条变更的处理结果。
type PushResult struct {
	MutationID    string          `json:"mutationId"`
	Status        string          `json:"status"` // applied | conflict | duplicate | ignored
	Seq           int64           `json:"seq"`
	ServerPayload json.RawMessage `json:"serverPayload,omitempty"`
}

// PushResponse 是推送响应。
type PushResponse struct {
	Results []PushResult `json:"results"`
	Cursor  int64        `json:"cursor"`
}

// RemoteChange 是拉取到的一条远端变更。
type RemoteChange struct {
	Seq      int64           `json:"seq"`
	Entity   string          `json:"entity"`
	EntityID string          `json:"entityId"`
	Op       string          `json:"op"`
	Payload  json.RawMessage `json:"payload"`
}

// PullResponse 是拉取响应。
type PullResponse struct {
	Changes []RemoteChange `json:"changes"`
	Cursor  int64          `json:"cursor"`
	HasMore bool           `json:"hasMore"`
}

// AuthUser 是账号信息。
type AuthUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// AuthResponse 是登录/注册响应。
type AuthResponse struct {
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	User         AuthUser `json:"user"`
	DeviceID     string   `json:"deviceId"`
}

// Device 是服务端登记的设备。
type Device struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Platform   string `json:"platform"`
	CreatedAt  string `json:"createdAt"`
	LastSeenAt string `json:"lastSeenAt"`
	Revoked    bool   `json:"revoked"`
	Current    bool   `json:"current"`
}

// APIError 表示服务端返回的业务错误。
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "同步服务返回错误"
}
