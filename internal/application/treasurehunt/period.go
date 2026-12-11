package treasurehunt

import (
	"fmt"
	"time"
)

type EventPeriod struct {
	Key      string
	StartsAt time.Time
	EndsAt   time.Time
}

func ActivePeriod(now time.Time, anchorDate string) (EventPeriod, bool) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return EventPeriod{}, false
	}

	anchor, err := time.ParseInLocation(
		"2006-01-02", anchorDate, loc,
	)
	if err != nil || anchor.Weekday() != time.Monday {
		return EventPeriod{}, false
	}

	now = now.In(loc)

	if now.Before(anchor) {
		return EventPeriod{}, false
	}

	start := time.Date(
		anchor.Year(), anchor.Month(),
		anchor.Day(), 0, 0, 0, 0, time.UTC,
	)

	today := time.Date(
		now.Year(), now.Month(),
		now.Day(), 0, 0, 0, 0, time.UTC,
	)

	days := int(today.Sub(start) / (24 * time.Hour))

	if days%14 >= 7 {
		return EventPeriod{}, false
	}

	begins := anchor.AddDate(0, 0, (days/14)*14)

	return EventPeriod{
		Key:      fmt.Sprintf("sth-%s", begins.Format("2006-01-02")),
		StartsAt: begins,
		EndsAt:   begins.AddDate(0, 0, 7),
	}, true
}
