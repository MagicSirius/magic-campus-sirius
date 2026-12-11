package statfeature

import (
	"math"
	"testing"

	"go.uber.org/zap"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

func TestPetDecoRuneAggregation(t *testing.T) {
	service := NewService(&testRepository{}, zap.NewNop())

	service.SetGameDataManager(loadTestManager(t,
		map[string][]map[string]interface{}{
			models.TableDecoRune: {
				{"id": 901, "kind": 2, "level": 1, "type": 1, "prop_num": 187},
				{"id": 902, "kind": 2, "level": 1, "type": 4, "prop_num": 47},
				{"id": 903, "kind": 2, "level": 1, "type": 59, "per": 1, "prop_num": 250},
				{"id": 904, "kind": 1, "level": 1, "type": 1, "prop_num": 999},
				{"id": 905, "kind": 2, "level": 1, "type": 31, "per": 1, "prop_num": 1250},
			},
		},
	))

	state := map[string]interface{}{
		"positions": map[string]interface{}{
			"1": map[string]interface{}{
				"r1":  901,
				"r2":  901,
				"r4":  902,
				"r6":  903,
				"r8":  904,
				"r10": 905,
			},
			"4": map[string]interface{}{
				"r16": 901,
			},
		},
	}

	b := domainpet.NewEquipmentStatBonuses()
	service.applyPetDecoRuneBonuses(&b, state)

	if b.Flat[1] != 374 {
		t.Fatalf("HP = %d, want 374", b.Flat[1])
	}

	if b.Flat[4] != 47 {
		t.Fatalf("Attack = %d, want 47", b.Flat[4])
	}

	if math.Abs(b.Final["reduceHurt1"]-2.5) > 0.000001 {
		t.Fatalf("Invalid physical reduction")
	}

	if math.Abs(b.Float[31]-0.125) > 0.000001 {
		t.Fatalf("Invalid critical resistance")
	}

	delete(state["positions"].(map[string]interface{}), "4")

	b = domainpet.NewEquipmentStatBonuses()
	service.applyPetDecoRuneBonuses(&b, state)

	if b.Flat[1] != 187 {
		t.Fatalf("Rune removal failed: HP = %d", b.Flat[1])
	}
}
