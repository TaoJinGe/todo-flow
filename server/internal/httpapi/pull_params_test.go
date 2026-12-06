package httpapi

import "testing"

func TestParsePullParams(t *testing.T) {
	tests := []struct {
		name      string
		since     string
		limit     string
		wantSince int64
		wantLimit int
		wantErr   bool
	}{
		{name: "defaults", since: "", limit: "", wantSince: 0, wantLimit: 500},
		{name: "explicit values", since: "42", limit: "100", wantSince: 42, wantLimit: 100},
		{name: "limit clamped to max", since: "0", limit: "5000", wantSince: 0, wantLimit: 1000},
		{name: "negative since", since: "-1", wantErr: true},
		{name: "non numeric since", since: "abc", wantErr: true},
		{name: "zero limit", limit: "0", wantErr: true},
		{name: "negative limit", limit: "-5", wantErr: true},
		{name: "non numeric limit", limit: "many", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			since, limit, err := ParsePullParams(tt.since, tt.limit)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if since != tt.wantSince || limit != tt.wantLimit {
				t.Fatalf("got since=%d limit=%d, want since=%d limit=%d", since, limit, tt.wantSince, tt.wantLimit)
			}
		})
	}
}
