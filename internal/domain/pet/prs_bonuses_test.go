package pet

import (
	"testing"

	"mcgame-server/internal/domain/stats"
)

func TestPRSFloatPropertiesReachPetCombatStats(t *testing.T) {
	p := &Pet{Property: map[string]interface{}{
		"finalResiCritical": 0,
		"finalReduceHurt1":  0,
		"finalReduceHurt2":  0,
		"finalResiDefy":     0,
		"finalEnhPhyHurt":   0,
		"finalEnhMagicHurt": 0,
	}}
	p.SetEquipmentBonuses(EquipmentStatBonuses{
		Flat:    map[int]int{},
		Percent: map[int]int{},
		Float: map[int]float64{
			31: 25,
			61: 15,
		},
		Final: map[string]float64{
			"reduceHurt1":  0.2,
			"reduceHurt2":  0.3,
			"enhPhyHurt":   0.4,
			"enhMagicHurt": 0.5,
		},
	})
	p.applyEquipmentBonuses()

	effective := p.Effective()
	checks := map[stats.PropID]int64{
		stats.PropResistCrit:     250,
		stats.PropResistDefy:     150,
		stats.PropPhysDmgCut:     2,
		stats.PropMagDmgCut:      3,
		stats.PropFinalPhysDmgUp: stats.PerMille + 4,
		stats.PropFinalMagDmgUp:  stats.PerMille + 5,
	}
	for prop, want := range checks {
		if got := effective.Get(prop); got != want {
			t.Errorf("effective prop %d = %d, want %d", prop, got, want)
		}
	}
}
