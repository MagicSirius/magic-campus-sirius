package combat

import (
	"math"
	"testing"

	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata/models"
)

func TestCalculateCreatureStatsPreservesCreatureGrowthAndAptitude(t *testing.T) {
	creature := &models.CreatureTemplate{
		ID: 2285, Name: "Buli", Life: 10000,
		GrowBase: 2.5,
		AttStrength: 2000, AttAgility: 1200, AttStamina: 2000,
		AttIntelligence: 1600, AttEnergy: 3500,
		AptStrength: 6250, AptAgility: 5000, AptStamina: 6250,
		AptIntelligence: 8750, AptEnergy: 6250,
	}

	got := CalculateCreatureStats(creature, 170)
	base := stats.BuildBaseStats(stats.Profile{
		SeedHP: 50, SeedMP: 20, SeedHit: 100, SeedSpeed: 100,
		GrowthScale: 2.5,
		Strength: 2000, AptStrength: 6250,
		Agility: 1200, AptAgility: 5000,
		Stamina: 2000, AptStamina: 6250,
		Intelligence: 1600, AptIntelligence: 8750,
		Energy: 3500, AptEnergy: 6250,
	})
	wantHP := int(float64(base.MaxHP) * stats.CreatureHPLevelMultiplier(170))

	if got.Life != wantHP {
		t.Fatalf("NPC HP = %d, want %d using base combat attributes only", got.Life, wantHP)
	}
	if got.Attack != int(float64(base.Attack)*stats.CreatureDamageLevelMultiplier(170)) {
		t.Fatalf("NPC attack = %d, want base attack scaled by level", got.Attack)
	}
}


type testMonsterTuningProvider struct {
	hp, attack, defense, magicDefense, boss float64
}

func (p testMonsterTuningProvider) MonsterStatMultipliers() (float64, float64, float64, float64, float64) {
	return p.hp, p.attack, p.defense, p.magicDefense, p.boss
}

func TestApplyMonsterTuningScalesOnlyConfiguredCombatStats(t *testing.T) {
	service := &Service{monsterTuningProvider: testMonsterTuningProvider{
		hp: 1.5, attack: 2, defense: 0.5, magicDefense: 1.25, boss: 1.5,
	}}
	base := NPCTemplateData{
		Life: 1000, Attack: 200, MagicAttack: 300, Defense: 400,
		MagicDefense: 500, Speed: 120, Hit: 110, Dodge: 20, Critical: 15,
	}

	got := service.ApplyMonsterTuning(base, false)
	if got.Life != 1500 || got.Attack != 400 || got.MagicAttack != 600 ||
		got.Defense != 200 || got.MagicDefense != 625 {
		t.Fatalf("unexpected tuned stats: %+v", got)
	}
	if got.Speed != base.Speed || got.Hit != base.Hit || got.Dodge != base.Dodge || got.Critical != base.Critical {
		t.Fatalf("non-configured stats changed: got %+v, base %+v", got, base)
	}

	boss := service.ApplyMonsterTuning(base, true)
	if boss.Life != 2250 || boss.Attack != 600 || boss.MagicAttack != 900 ||
		boss.Defense != 300 || boss.MagicDefense != 938 {
		t.Fatalf("boss multiplier was not applied on top of general multipliers: %+v", boss)
	}
}

func TestApplyMonsterTuningZeroValuesFallBackToNeutral(t *testing.T) {
	service := &Service{monsterTuningProvider: testMonsterTuningProvider{}}
	base := NPCTemplateData{Life: 1000, Attack: 200, Defense: 300, MagicDefense: 400}
	got := service.ApplyMonsterTuning(base, true)
	if got.Life != base.Life || got.Attack != base.Attack || got.Defense != base.Defense || got.MagicDefense != base.MagicDefense {
		t.Fatalf("zero config values must fall back to neutral multipliers: got %+v, want %+v", got, base)
	}
}


func TestMonsterTuningIsAppliedAfterEncounterNormalization(t *testing.T) {
	service := &Service{monsterTuningProvider: testMonsterTuningProvider{
		hp: 2, attack: 1, defense: 1, magicDefense: 1, boss: 1,
	}}
	base := NPCTemplateData{Level: 80, Life: 10000, Attack: 1000, MagicAttack: 1200}
	normalized := NormalizeEncounterTemplateForPlayer(base, 40)
	got := service.ApplyMonsterTuning(normalized, false)
	want := scaleMonsterStat(normalized.Life, 2)
	if got.Life != want {
		t.Fatalf("HP tuning must apply after normalization: got %d, want %d", got.Life, want)
	}
	if got.Attack != normalized.Attack || got.MagicAttack != normalized.MagicAttack {
		t.Fatalf("unconfigured attack tuning changed: got %+v, normalized %+v", got, normalized)
	}
}

func TestCalculateTemplateExpReward(t *testing.T) {
	tests := []struct { name string; level, exp int; expMulti float64; want int }{
		{name:"level formula with multiplier",level:30,exp:-1,expMulti:30,want:9000},
		{name:"explicit exp keeps existing multiplier behavior",level:30,exp:5000,expMulti:2,want:10000},
		{name:"default multiplier",level:30,exp:-1,expMulti:0,want:300},
		{name:"invalid multiplier defaults to one",level:30,exp:-1,expMulti:math.NaN(),want:300},
		{name:"minimum level fallback",level:0,exp:-1,expMulti:1,want:10},
	}
	for _,tt:=range tests { t.Run(tt.name,func(t *testing.T){if got:=calculateTemplateExpReward(tt.level,tt.exp,tt.expMulti);got!=tt.want{t.Fatalf("got %d want %d",got,tt.want)}}) }
}
