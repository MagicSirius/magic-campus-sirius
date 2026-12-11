package pet

import "testing"

func TestRuneDisplayDoesNotDuplicateCombatBonuses(t *testing.T) {
	p := &Pet{
		MaxHP: 1000,
		Property: map[string]interface{}{
			"finalHit": 10,
		},
	}

	p.equipmentBonuses.AddFinal("runeHit", 2.5)

	for i := 0; i < 3; i++ {
		dto := p.ToDTO()
		prop := dto["data"].(map[string]interface{})["property"].(map[string]interface{})

		if got := petStatNumberValue(prop["finalHit"]); got != 12.5 {
			t.Fatalf("display hit = %v, want 12.5", got)
		}

		if got := petStatNumberValue(p.Property["finalHit"]); got != 10 {
			t.Fatalf("internal hit changed to %v", got)
		}
	}

	delete(p.equipmentBonuses.Final, "runeHit")

	dto := p.ToDTO()
	prop := dto["data"].(map[string]interface{})["property"].(map[string]interface{})

	if got := petStatNumberValue(prop["finalHit"]); got != 10 {
		t.Fatalf("hit after removal = %v, want 10", got)
	}
}
