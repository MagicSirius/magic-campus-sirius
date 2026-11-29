package pet

import "testing"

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
		Flat: map[int]int{},
		Percent: map[int]int{},
		Float: map[int]float64{
			31: 25,
			59: 1.5,
			60: 2.5,
			61: 15,
			62: 3.5,
			63: 4.5,
		},
	})
	p.applyEquipmentBonuses()

	stats := p.GetCombatStats()
	checks := map[string]int{
		"resiCritical": 25,
		"reduceHurt1":  2,
		"reduceHurt2":  2,
		"resiDefy":     15,
		"enhPhyHurt":   4,
		"enhMagicHurt": 5,
	}
	for key, want := range checks {
		if got := stats[key]; got != want {
			t.Errorf("%s = %d, want %d", key, got, want)
		}
	}
}
