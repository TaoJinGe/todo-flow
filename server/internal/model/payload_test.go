package model

import "testing"

func TestParsePayloadMeta(t *testing.T) {
	tests := []struct {
		name        string
		payload     string
		wantDeleted bool
		wantHard    bool
		wantErr     bool
	}{
		{name: "live entity", payload: `{"id":"1","title":"a"}`, wantDeleted: false},
		{name: "null deletedAt", payload: `{"deletedAt":null}`, wantDeleted: false},
		{name: "empty deletedAt", payload: `{"deletedAt":""}`, wantDeleted: false},
		{name: "tombstone", payload: `{"deletedAt":"2026-12-01T10:00:00Z"}`, wantDeleted: true},
		{name: "hard tombstone", payload: `{"deletedAt":"2026-12-01T10:00:00Z","hard":true}`, wantDeleted: true, wantHard: true},
		{name: "null payload", payload: `null`, wantErr: true},
		{name: "array payload", payload: `[]`, wantErr: true},
		{name: "scalar payload", payload: `"text"`, wantErr: true},
		{name: "empty payload", payload: ``, wantErr: true},
		{name: "invalid json", payload: `{"deletedAt":`, wantErr: true},
		{name: "deletedAt not string", payload: `{"deletedAt":42}`, wantErr: true},
		{name: "hard not bool", payload: `{"hard":"yes"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deleted, hard, err := ParsePayloadMeta([]byte(tt.payload))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if deleted != tt.wantDeleted || hard != tt.wantHard {
				t.Fatalf("got deleted=%v hard=%v, want deleted=%v hard=%v", deleted, hard, tt.wantDeleted, tt.wantHard)
			}
		})
	}
}
