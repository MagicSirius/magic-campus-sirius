package combat

import (
	"testing"

	"mcgame-server/internal/domain/stats"
)

func TestStatusEffectManagerAppliesSkillBuffPercentAndFlatModifiers(t *testing.T) {
	participant := NewParticipant("player-1", "Sirius", SidePlayer, false)
	participant.MaxHP = 1000
	participant.MaxMP = 300
	participant.Attack = 200
	participant.MagicAttack = 150
	participant.Defense = 100
	participant.MagicDefense = 80
	participant.Speed = 60
	participant.Hit = 90
	participant.Dodge = 20
	participant.EffStats = stats.NewEffectiveStats()
	participant.EffStats.Set(stats.PropHP, 1000)
	participant.EffStats.Set(stats.PropPhysAtk, 200)
	participant.EffStats.Set(stats.PropPhysDef, 100)
	participant.EffStats.Set(stats.PropSpeed, 60)

	manager := NewStatusEffectManager()
	manager.AddEffect(participant.ID, &StatusEffect{
		Type: StatusNormal, Duration: 3, BuffID: 2101,
		StatModifiers: []BuffStatModifier{
			{PropID: 4, Value: -25, Percent: true},
			{PropID: 6, Value: 10, Percent: true},
			{PropID: 11, Value: -5},
		},
	})
	manager.AddEffect(participant.ID, &StatusEffect{
		Type: StatusNormal, Duration: 2, BuffID: 2102,
		StatModifiers: []BuffStatModifier{
			{PropID: 4, Value: 10, Percent: true},
		},
	})

	effective := manager.ApplyStatModifiers(participant)
	if effective.Attack != 170 {
		t.Fatalf("effective attack = %d, want 170 (combined -15%%)", effective.Attack)
	}
	if effective.Defense != 110 {
		t.Fatalf("effective defense = %d, want 110 (+10%%)", effective.Defense)
	}
	if effective.Speed != 55 {
		t.Fatalf("effective speed = %d, want 55 (-5 flat)", effective.Speed)
	}
	if effective.EffStats.Get(stats.PropPhysAtk) != 170 {
		t.Fatalf("per-mille attack = %d, want 170", effective.EffStats.Get(stats.PropPhysAtk))
	}
	if effective.EffStats.Get(stats.PropPhysDef) != 110 {
		t.Fatalf("per-mille defense = %d, want 110", effective.EffStats.Get(stats.PropPhysDef))
	}
	if participant.Attack != 200 || participant.Defense != 100 || participant.Speed != 60 {
		t.Fatalf("base participant was mutated: attack=%d defense=%d speed=%d", participant.Attack, participant.Defense, participant.Speed)
	}
}

func TestStatusEffectManagerKeepsDifferentStatBuffIDsSeparate(t *testing.T) {
	manager := NewStatusEffectManager()
	manager.AddEffect("player-1", &StatusEffect{Type: StatusNormal, Duration: 2, BuffID: 101, StatModifiers: []BuffStatModifier{{PropID: 4, Value: 10, Percent: true}}})
	manager.AddEffect("player-1", &StatusEffect{Type: StatusNormal, Duration: 2, BuffID: 102, StatModifiers: []BuffStatModifier{{PropID: 5, Value: 20, Percent: true}}})
	if got := len(manager.GetEffects("player-1")); got != 2 {
		t.Fatalf("active stat-only buff count = %d, want 2", got)
	}
}
