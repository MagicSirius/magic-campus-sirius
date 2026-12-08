package character

import (
	"testing"

	"mcgame-server/internal/domain/stats"
)

func TestEffectivePreservesFractionalCombatBonuses(t *testing.T) {
	c := &Character{
		FinalPraDef: 2.75,
		FinalPraMagDef: 0.5,
		FinalResiDefy: 1.25,
		FinalResiCritical: 0.75,
		FinalEnhPhyHurt: 3.5,
		FinalEnhMagicHurt: 0.25,
		FinalReduceHurt1: 4.5,
		FinalReduceHurt2: 2,
	}
	for i := 0; i < 2; i++ {
		got := c.Effective()
		for prop, want := range map[stats.PropID]int64{
			stats.PropDefy: 27,
			stats.PropMagDefy: 5,
			stats.PropResistDefy: 12,
			stats.PropResistCrit: 7,
			stats.PropFinalPhysDmgUp: stats.PerMille + 35,
			stats.PropFinalMagDmgUp: stats.PerMille + 2,
			stats.PropPhysDmgCut: 45,
			stats.PropMagDmgCut: 20,
		} {
			if value := got.Get(prop); value != want {
				t.Errorf("prop %v: got %d, want %d", prop, value, want)
			}
		}
	}
}

func TestEffectiveFractionalRuneRatings(t *testing.T) {
	c := &Character{Hit: 20, Dodge: 30, Critical: 4}
	base := c.Effective()
	b := NewEquipmentStatBonuses()
	b.AddFloat(PropHit, 0.75)
	b.AddFloat(PropDodge, 0.25)
	b.AddFloat(PropCritical, 0.5)
	for i := 0; i < 2; i++ {
		c.ApplyEquipmentBonuses(b)
		if c.Hit != 20 || c.Dodge != 30 || c.Critical != 4 {
			t.Fatal("fractional bonuses modified base ratings")
		}
		got := c.Effective()
		for prop, want := range map[stats.PropID]int64{
			stats.PropAccuracy: 28,
			stats.PropDodge: 33,
			stats.PropCritRate: 45,
		} {
			if value := got.Get(prop); value != want {
				t.Errorf("prop %v: got %d, want %d", prop, value, want)
			}
		}
	}
	c.syncFinalFields()
	got := c.Effective()
	for _, prop := range []stats.PropID{stats.PropAccuracy, stats.PropDodge, stats.PropCritRate} {
		if got.Get(prop) != base.Get(prop) {
			t.Errorf("prop %v retained removed bonus", prop)
		}
	}
}
