package models

import (
	"testing"
	"time"
)

func TestSiriusTimezoneMidnight(t *testing.T) {
	before := time.Date(2026, 12, 2, 2, 59, 59, 0, time.UTC)
	after := before.Add(time.Second)
	if GameTimezone.String() != "America/Maceio" {
		t.Fatal(GameTimezone)
	}
	if before.In(GameTimezone).Day() != 1 || after.In(GameTimezone).Day() != 2 || after.In(GameTimezone).Hour() != 0 {
		t.Fatal("Brazilian midnight must occur at 03:00 UTC")
	}
	if GameClientTimezoneOffset(after) != 10800000 {
		t.Fatal("incorrect Flash timezone offset")
	}
	npc := &NpcTemplate{At: "0-0|0-6|1-31|0-11|test"}
	if npc.IsActiveAt(before) || !npc.IsActiveAt(after) {
		t.Fatal("NPC schedule must follow Brazilian midnight")
	}
}
