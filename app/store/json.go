package store

import (
	"encoding/json"
)

// marshalJSON 是同步负载序列化的统一入口。
func marshalJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// jsonUnmarshal 是解析 JSON 字段的统一入口。
func jsonUnmarshal(raw string, v any) error {
	return json.Unmarshal([]byte(raw), v)
}
