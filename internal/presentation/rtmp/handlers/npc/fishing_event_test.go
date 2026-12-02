package npc

import (
	"testing"
	"time"

	"mcgame-server/internal/gamedata/models"
)

func TestIsFishingCompetitionOpen(t *testing.T) {
	tests := []struct {
		name string
		localTime string
		want bool
	}{
		{name: "opens Sunday at 14:00", localTime: "2026-12-06 14:00:00", want: true},
		{name: "open Sunday before 15:00", localTime: "2026-12-06 14:59:59", want: true},
		{name: "closed Sunday before opening", localTime: "2026-12-06 13:59:59", want: false},
		{name: "closed Sunday at 15:00", localTime: "2026-12-06 15:00:00", want: false},
		{name: "closed Saturday", localTime: "2026-12-05 14:30:00", want: false},
		{name: "closed Monday", localTime: "2026-12-07 14:30:00", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now, err := time.ParseInLocation("2006-01-02 15:04:05", tt.localTime, models.GameTimezone)
			if err != nil {
				t.Fatal(err)
			}
			if got := isFishingCompetitionOpen(now); got != tt.want {
				t.Fatalf("isFishingCompetitionOpen(%s) = %v, want %v", tt.localTime, got, tt.want)
			}
		})
	}
}

func TestIsFishingCompetitionOpenConvertsToGameTimezone(t *testing.T) {
	local, err := time.ParseInLocation("2006-01-02 15:04:05", "2026-12-06 14:30:00", models.GameTimezone)
	if err != nil {
		t.Fatal(err)
	}
	if !isFishingCompetitionOpen(local.UTC()) {
		t.Fatal("UTC instant equivalent to Sunday 14:30 game time should be open")
	}
}
