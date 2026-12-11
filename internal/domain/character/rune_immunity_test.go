package character

import (
	"testing"

	"mcgame-server/internal/domain/stats"
)

func TestRuneDeathImmunePrecision(t *testing.T) {
	base := Character{
		FinalRebornRate: 2,
	}

	bonuses := NewEquipmentStatBonuses()
	bonuses.AddFloat(PropRuneDeathImmune, 0.6)

	equipped := base
	equipped.ApplyEquipmentBonuses(bonuses)

	if got := equipped.RuneDeathImmune; got != 0.6 {
		t.Fatalf("rune immunity = %v, want 0.6", got)
	}

	equippedStats := equipped.Effective()
	if got := equippedStats.Get(stats.PropDeathImmune); got != 26 {
		t.Fatalf("effective immunity = %v, want 26", got)
	}

	removed := base
	removed.ApplyEquipmentBonuses(NewEquipmentStatBonuses())

	removedStats := removed.Effective()
	if got := removedStats.Get(stats.PropDeathImmune); got != 20 {
		t.Fatalf("immunity after removal = %v, want 20", got)
	}
}
