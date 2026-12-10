package combat

import (
	"testing"

	"mcgame-server/internal/domain/stats"
)

func TestPRSFractionalStatsSurviveStatusModifiers(t *testing.T) {
	p := NewParticipant("pet-prs", "Pet", SidePlayer, false)
	p.MaxHP = 1000
	p.EffStats = shimEffStats(p)

	expected := map[stats.PropID]int64{
		stats.PropDefy:           209,
		stats.PropResistDefy:     71,
		stats.PropResistCrit:     255,
		stats.PropPhysDmgCut:     2,
		stats.PropMagDmgCut:      3,
		stats.PropFinalPhysDmgUp: 1004,
		stats.PropFinalMagDmgUp:  1005,
	}

	for id, value := range expected {
		p.EffStats.Set(id, value)
	}

	manager := NewStatusEffectManager()

	check := func(label string, result *Participant) {
		t.Helper()
		for id, want := range expected {
			if got := result.EffStats.Get(id); got != want {
				t.Errorf("%s: prop %d = %d, want %d",
					label, id, got, want)
			}
		}
	}

	check("without buffs", manager.ApplyStatModifiers(p))

	manager.AddEffect(p.ID, &StatusEffect{
		Type:     StatusNormal,
		Duration: 3,
		BuffID:   90001,
		StatModifiers: []BuffStatModifier{
			{PropID: 4, Value: 10},
		},
	})

	check("with unrelated buff", manager.ApplyStatModifiers(p))

	manager.ClearEffects(p.ID)
	check("after clearing buffs", manager.ApplyStatModifiers(p))
	check("original participant", p)
}

func TestPRSFractionalModifiersAppliedOnce(t *testing.T) {
	p := NewParticipant("pet-buff", "Pet", SidePlayer, false)
	p.MaxHP = 1000
	p.EffStats = shimEffStats(p)

	p.EffStats.Set(stats.PropResistCrit, 255)
	p.EffStats.Set(stats.PropResistDefy, 71)
	p.EffStats.Set(stats.PropFinalPhysDmgUp, 1004)
	p.EffStats.Set(stats.PropFinalMagDmgUp, 1005)

	manager := NewStatusEffectManager()
	manager.AddEffect(p.ID, &StatusEffect{
		Type:     StatusNormal,
		Duration: 3,
		BuffID:   90002,
		StatModifiers: []BuffStatModifier{
			{PropID: 31, Value: 2},
			{PropID: 61, Value: 3},
			{PropID: 62, Value: 4},
			{PropID: 63, Value: 5},
		},
	})

	result := manager.ApplyStatModifiers(p)

	expected := map[stats.PropID]int64{
		stats.PropResistCrit:     275,
		stats.PropResistDefy:     101,
		stats.PropFinalPhysDmgUp: 1044,
		stats.PropFinalMagDmgUp:  1055,
	}

	for id, want := range expected {
		if got := result.EffStats.Get(id); got != want {
			t.Errorf("prop %d = %d, want %d", id, got, want)
		}
	}
}

func TestPRSLegacyDamageRatePrecision(t *testing.T) {
	p := NewParticipant("pet-rate", "Pet", SidePlayer, false)
	p.MaxHP = 1000
	p.EffStats = shimEffStats(p)

	p.EffStats.Set(stats.PropDefy, 209)
	p.EffStats.Set(stats.PropMagDefy, 149)
	p.EffStats.Set(stats.PropResistDefy, 71)
	p.EffStats.Set(stats.PropResistCrit, 255)
	p.EffStats.Set(stats.PropFinalPhysDmgUp, 1004)
	p.EffStats.Set(stats.PropFinalMagDmgUp, 1005)

	tests := []struct {
		id     stats.PropID
		offset int64
		want   float64
	}{
		{stats.PropDefy, 0, 0.209},
		{stats.PropMagDefy, 0, 0.149},
		{stats.PropResistDefy, 0, 0.071},
		{stats.PropResistCrit, 0, 0.255},
		{stats.PropFinalPhysDmgUp, 1000, 0.004},
		{stats.PropFinalMagDmgUp, 1000, 0.005},
	}

	for _, tc := range tests {
		got := legacyPreciseRate(p, tc.id, 0, tc.offset)
		if got != tc.want {
			t.Errorf("prop %d = %f, want %f", tc.id, got, tc.want)
		}
	}
}

func TestPRSReductionChannels(t *testing.T) {
	p := NewParticipant("pet-reduction", "Pet", SidePlayer, false)
	p.MaxHP = 1000
	p.EffStats = shimEffStats(p)

	p.EffStats.Set(stats.PropPhysDmgCut, 2)
	p.EffStats.Set(stats.PropMagDmgCut, 3)

	manager := NewStatusEffectManager()

	check := func(label string, result *Participant, physical, magical float64) {
		t.Helper()

		gotPhys := legacyPreciseReduction(result,
			stats.PropPhysDmgCut,
			stats.PropFinalPhysDmgDown, 0)

		gotMag := legacyPreciseReduction(result,
			stats.PropMagDmgCut,
			stats.PropFinalMagDmgDown, 0)

		if gotPhys != physical || gotMag != magical {
			t.Fatalf("%s: physical=%f magical=%f, want %f %f",
				label, gotPhys, gotMag, physical, magical)
		}
	}

	check("base", manager.ApplyStatModifiers(p), 0.002, 0.003)

	manager.AddEffect(p.ID, &StatusEffect{
		Type:     StatusNormal,
		Duration: 3,
		BuffID:   90003,
		StatModifiers: []BuffStatModifier{
			{PropID: 59, Value: 2},
			{PropID: 60, Value: 3},
		},
	})

	check("with buff", manager.ApplyStatModifiers(p), 0.022, 0.033)

	manager.ClearEffects(p.ID)

	check("after buff", manager.ApplyStatModifiers(p), 0.002, 0.003)
}
