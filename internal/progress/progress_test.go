package progress

import (
	"testing"
	"time"
)

func TestParseMonth(t *testing.T) {
	today := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "2026-12-01", false},
		{"2026-10", "2026-10-01", false},
		{"2026-13", "", true},
		{"2026-1", "", true},
		{"October", "", true},
	}
	for _, tt := range tests {
		got, err := ParseMonth(tt.in, today)
		if tt.wantErr {
			if err == nil {
				t.Errorf("%q: want error", tt.in)
			}
			continue
		}
		if err != nil || got.Format("2006-01-02") != tt.want {
			t.Errorf("%q: got %v, %v", tt.in, got, err)
		}
	}
}
