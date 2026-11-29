package pet

import (
	"context"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestSeniorFusePetsKeepsPrimaryConsumesFourMaterialsAndSetsPurple(t *testing.T) {
	repo := &contractTestPetRepo{
		pets: map[int64]*domainpet.Pet{
			1: {ID: 1, CharacterID: 77, GrowRate: 1.2, GrowRateAdd: 0.1, Property: map[string]interface{}{}},
			2: {ID: 2, CharacterID: 77, Level: 20, Property: map[string]interface{}{}},
			3: {ID: 3, CharacterID: 77, Level: 30, Property: map[string]interface{}{}},
			4: {ID: 4, CharacterID: 77, Level: 40, Property: map[string]interface{}{}},
			5: {ID: 5, CharacterID: 77, Level: 50, Property: map[string]interface{}{}},
		},
	}
	service := NewService(repo, zap.NewNop())

	result, err := service.SeniorFusePets(context.Background(), 77, 1, []int64{2, 3, 4, 5})
	if err != nil {
		t.Fatalf("SeniorFusePets() error = %v", err)
	}
	if result.ID != 1 {
		t.Fatalf("result.ID = %d, want primary pet 1", result.ID)
	}
	if result.GrowRate != 2.0 || result.GrowRateAdd != 0 {
		t.Fatalf("growth = (%v, %v), want folded purple growth (2.0, 0)", result.GrowRate, result.GrowRateAdd)
	}
	if _, err := repo.FindByID(context.Background(), 1); err != nil {
		t.Fatalf("primary pet was not preserved: %v", err)
	}
	for _, id := range []int64{2, 3, 4, 5} {
		if _, err := repo.FindByID(context.Background(), id); err == nil {
			t.Errorf("material pet %d still exists after successful fusion", id)
		}
	}
}

func TestSeniorFusePetsRejectsInvalidMaterialSelectionWithoutMutation(t *testing.T) {
	repo := &contractTestPetRepo{
		pets: map[int64]*domainpet.Pet{
			1: {ID: 1, CharacterID: 77, GrowRate: 1.2, Property: map[string]interface{}{}},
			2: {ID: 2, CharacterID: 77, Property: map[string]interface{}{}},
			3: {ID: 3, CharacterID: 77, Property: map[string]interface{}{}},
			4: {ID: 4, CharacterID: 77, Property: map[string]interface{}{}},
		},
	}
	service := NewService(repo, zap.NewNop())

	_, err := service.SeniorFusePets(context.Background(), 77, 1, []int64{2, 2, 3, 4})
	if err != pkgerrors.ErrInvalidInput {
		t.Fatalf("SeniorFusePets() error = %v, want ErrInvalidInput", err)
	}
	if len(repo.pets) != 4 {
		t.Fatalf("stored pets = %d, want all 4 pets preserved", len(repo.pets))
	}
}
