package combat

import (
	"testing"

	"mcgame-server/internal/domain/skill"
	"mcgame-server/internal/domain/stats"
)

func TestPRSFinalBattleDamage(t *testing.T) {
	a := NewParticipant("attacker", "Pet", SidePlayer, false)
	d := NewParticipant("defender", "Target", SidePlayer, false)

	a.MaxHP = 100000
	d.MaxHP = 100000
	a.Level = 0
	a.Attack = 200000
	a.MagicAttack = 200000
	a.Critical = 0
	d.Dodge = 0
	d.Defense = 0
	d.MagicDefense = 0
	a.Element = 0
	d.Element = 0

	a.EffStats = shimEffStats(a)
	d.EffStats = shimEffStats(d)

	a.EffStats.Set(stats.PropFinalPhysDmgUp, 1004)
	a.EffStats.Set(stats.PropFinalMagDmgUp, 1005)
	d.EffStats.Set(stats.PropPhysDmgCut, 2)
	d.EffStats.Set(stats.PropMagDmgCut, 3)

	roll := func() float64 { return 0.5 }

	physical := &skill.SkillTemplate{
		SkillType:  skill.SkillTypePhysical,
		Multiplier: 1,
	}

	magical := &skill.SkillTemplate{
		SkillType:  skill.SkillTypeMagic,
		Multiplier: 1,
	}

	for _, tc := range []struct {
		name string
		sk   *skill.SkillTemplate
		want int
	}{
		{"physical", physical, 200398},
		{"magical", magical, 200397},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := calculateDamageWithRoll(a, d, tc.sk, roll)
			if r.Damage != tc.want {
				t.Fatalf("damage=%d want=%d", r.Damage, tc.want)
			}

			r = calculateDamageWithAccuracyWithRoll(
				a, d, tc.sk, 1, roll)

			if r.Damage != tc.want {
				t.Fatalf("accuracy damage=%d want=%d",
					r.Damage, tc.want)
			}
		})
	}
}
