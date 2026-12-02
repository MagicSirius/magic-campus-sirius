package npc

import (
	"testing"
	"time"

	"mcgame-server/internal/gamedata/models"
)

func TestIsChuMaDienEntryOpenUsesGameTimezone(t *testing.T) {
	tests := []struct {
		name string
		localTime string
		want bool
	}{
		{name: "opens at 13:00", localTime: "2026-12-02 13:00:00", want: true},
		{name: "open at 13:05", localTime: "2026-12-02 13:05:59", want: true},
		{name: "closed before opening", localTime: "2026-12-02 12:59:59", want: false},
		{name: "closed after window", localTime: "2026-12-02 13:06:00", want: false},
		{name: "closed later", localTime: "2026-12-02 14:00:00", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now, err := time.ParseInLocation("2006-01-02 15:04:05", tt.localTime, models.GameTimezone)
			if err != nil {
				t.Fatal(err)
			}
			if got := isChuMaDienEntryOpen(now); got != tt.want {
				t.Fatalf("isChuMaDienEntryOpen(%s) = %v, want %v", tt.localTime, got, tt.want)
			}
		})
	}
}

func TestIsChuMaDienEntryOpenConvertsToGameTimezone(t *testing.T) {
	local, err := time.ParseInLocation("2006-01-02 15:04:05", "2026-12-02 13:03:00", models.GameTimezone)
	if err != nil {
		t.Fatal(err)
	}
	utc := local.UTC()
	if got := isChuMaDienEntryOpen(utc); !got {
		t.Fatalf("expected UTC instant equivalent to 13:03 game time to be open; got closed")
	}
}
