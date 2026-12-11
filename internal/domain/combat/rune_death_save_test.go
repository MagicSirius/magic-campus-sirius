package combat

import (
	"testing"

	"mcgame-server/internal/domain/stats"
)

func TestLegacyRuneDeathSave(t *testing.T) {
	attacker := &Participant{
		EffStats: stats.NewEffectiveStats(),
	}

	defender := &Participant{
		CurrentHP: 100,
		IsAlive:   true,
		EffStats:  stats.NewEffectiveStats(),
	}

	defender.EffStats.Set(stats.PropDeathImmune, 500)

	roll := func() int { return 100 }

	if got := applyLegacyDeathSave(
		attacker, defender, 50, roll,
	); got != 50 {
		t.Fatal("nonlethal damage changed")
	}

	if defender.DeathImmuneUsed {
		t.Fatal("immunity consumed by nonlethal hit")
	}

	if got := applyLegacyDeathSave(
		attacker, defender, 200, roll,
	); got != 0 {
		t.Fatal("lethal damage was not prevented")
	}

	if !defender.DeathImmuneUsed {
		t.Fatal("immunity was not consumed")
	}

	if got := applyLegacyDeathSave(
		attacker, defender, 200, roll,
	); got != 200 {
		t.Fatal("immunity activated twice")
	}

	defender.DeathImmuneUsed = false

	attacker.EffStats.Set(
		stats.PropBreakDeathImmune, 500,
	)

	if got := applyLegacyDeathSave(
		attacker, defender, 200, roll,
	); got != 200 {
		t.Fatal("immunity break was ignored")
	}
}
