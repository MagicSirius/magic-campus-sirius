package combat

import (
	"math/rand"

	"mcgame-server/internal/domain/stats"
)

func applyLegacyDeathSave(
	attacker, defender *Participant,
	damage int,
	roll func() int,
) int {
	if attacker == nil || defender == nil ||
		!defender.IsAlive ||
		defender.CurrentHP <= 0 ||
		damage <= 0 ||
		damage < defender.CurrentHP ||
		defender.DeathImmuneUsed {
		return damage
	}

	chance := stats.ClampPM(
		defender.EffStats.Get(stats.PropDeathImmune) -
			attacker.EffStats.Get(stats.PropBreakDeathImmune),
	)

	if chance > 0 && int64(roll()) < chance {
		defender.DeathImmuneUsed = true
		return 0
	}

	return damage
}

func (tp *TurnProcessor) legacyDeathSave(
	attacker, defender *Participant,
	damage int,
) int {
	return applyLegacyDeathSave(
		attacker,
		defender,
		damage,
		func() int { return rand.Intn(1000) },
	)
}
