package character

import (
	"testing"

	"mcgame-server/internal/domain/stats"
)

func TestEffectivePreservesFractionalCombatBonuses(t *testing.T) {
	c := &Character{
		FinalPraDef:       2.75,
		FinalPraMagDef:    0.5,
		FinalResiDefy:     1.25,
		FinalResiCritical: 0.75,
		FinalEnhPhyHurt:   3.5,
		FinalEnhMagicHurt: 0.25,
		FinalReduceHurt1:  4,
		FinalReduceHurt2:  2,
	}
	for i := 0; i < 2; i++ {
		got := c.Effective()
		for prop, want := range map[stats.PropID]int64{
			stats.PropDefy:           27,
			stats.PropMagDefy:        5,
			stats.PropResistDefy:     12,
			stats.PropResistCrit:     7,
			stats.PropFinalPhysDmgUp: stats.PerMille + 35,
			stats.PropFinalMagDmgUp:  stats.PerMille + 2,
			stats.PropPhysDmgCut:     40,
			stats.PropMagDmgCut:      20,
		} {
			if value := got.Get(prop); value != want {
				t.Errorf("prop %v: got %d, want %d", prop, value, want)
			}
		}
	}
}
