package combat

import "testing"

func TestApplySkillBuffUsesBuffTargetAndAppliesPercentStats(t *testing.T) {
	actor := NewParticipant("actor", "Caster", SidePlayer, false)
	actor.Attack = 100
	target := NewParticipant("target", "Ally", SidePlayer, false)
	target.Attack = 200

	manager := NewStatusEffectManager()
	processor := &TurnProcessor{statusManager: manager}
	info := &SkillInfo{
		BuffID:         9201,
		BuffRate:       1,
		BuffDuration:   3,
		BuffState:      StatusNormal,
		BuffTargetType: 2,
		BuffProperties: []BuffStatModifier{
			{PropID: 4, Value: 25, Percent: true},
		},
	}
	processor.applySkillBuff(actor, []*Participant{target}, info)

	actorWithBuff := processor.participantWithStatusBonuses(actor)
	targetWithBuff := processor.participantWithStatusBonuses(target)
	if actorWithBuff.Attack != 125 {
		t.Fatalf("caster attack with self-targeted buff = %d, want 125", actorWithBuff.Attack)
	}
	if targetWithBuff.Attack != 200 {
		t.Fatalf("selected target attack = %d, want unchanged 200", targetWithBuff.Attack)
	}
	if len(manager.GetEffects(actor.ID)) != 1 || len(manager.GetEffects(target.ID)) != 0 {
		t.Fatalf("buff targets: caster=%d target=%d, want caster=1 target=0", len(manager.GetEffects(actor.ID)), len(manager.GetEffects(target.ID)))
	}
}

func TestApplySkillBuffSupportsStatOnlyBuffWithoutCrowdControlState(t *testing.T) {
	actor := NewParticipant("actor", "Caster", SidePlayer, false)
	target := NewParticipant("target", "Enemy", SideEnemy, true)
	target.Defense = 100
	processor := &TurnProcessor{statusManager: NewStatusEffectManager()}
	info := &SkillInfo{
		BuffID: 9202, BuffRate: 1, BuffDuration: 2, BuffState: StatusNormal,
		BuffTargetType: 1,
		BuffProperties: []BuffStatModifier{
			{PropID: 6, Value: -30, Percent: true},
		},
	}
	processor.applySkillBuff(actor, []*Participant{target}, info)
	effective := processor.participantWithStatusBonuses(target)
	if effective.Defense != 70 {
		t.Fatalf("target defense with stat-only debuff = %d, want 70", effective.Defense)
	}
}
