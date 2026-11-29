package combat

import (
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
