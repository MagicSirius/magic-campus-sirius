package pet

import (
	"context"
	"encoding/json"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func petQualityResetGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	manager := newPetSkillBookGameData(t)
	records := []json.RawMessage{
		json.RawMessage(`{"id":1870,"name":"Phẩm Chất Hồi Đơn","type":507,"use_type":4,"prop_type":4,"propl_num":1}`),
	}
	if err := manager.GetCache().LoadTable(models.TableItemTemplate, records); err != nil {
		t.Fatalf("LoadTable(TBL_ITEM_TEMPLATE) error = %v", err)
	}
	return manager
}

func TestResetPetQualityKeepsFlashColorTierAndConsumesOneItem(t *testing.T) {
	petRepo := &openSkillPetRepo{
		pets: map[int64]*domainpet.Pet{
			900: {
				ID:          900,
				CharacterID: 1,
				TemplateID:  1001,
				Level:       20,
				GrowRate:    1.5,
				GrowRateAdd: 0.075,
				CreatureData: map[string]interface{}{
					"id":       1001,
					"classIds": 3,
					"qLevel":   3,
				},
				Property: map[string]interface{}{},
			},
		},
	}
	itemRepo := &bookSkillItemRepo{
		items: map[int64]*domainitem.Item{
			901: {ID: 901, CharacterID: 1, TemplateID: 1870, StackCount: 2},
		},
	}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(petQualityResetGameData(t))

	result, err := service.ResetPetQuality(context.Background(), 1, 900, 901)
	if err != nil {
		t.Fatalf("ResetPetQuality() error = %v", err)
	}
	if domainpet.ColorByGrowRate(result.Before) != domainpet.ColorByGrowRate(result.After) {
		t.Fatalf("color tier changed: before=%v after=%v", result.Before, result.After)
	}
	if result.Before == result.After {
		t.Fatalf("grow rate did not reroll: %v", result.After)
	}
	if result.Pet.GrowRate != result.After {
		t.Fatalf("pet grow rate = %v, want %v", result.Pet.GrowRate, result.After)
	}
	if result.Pet.GrowRateAdd != 0.075 {
		t.Fatalf("grow rate bonus changed to %v, want 0.075", result.Pet.GrowRateAdd)
	}
	if result.RemainingStack != 1 || itemRepo.items[901].StackCount != 1 {
		t.Fatalf("remaining stack = %d, stored stack = %d, want 1", result.RemainingStack, itemRepo.items[901].StackCount)
	}
}

func TestResetPetQualityRejectsWrongItemWithoutConsuming(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		900: {ID: 900, CharacterID: 1, TemplateID: 1001, GrowRate: 1.5, CreatureData: map[string]interface{}{"id": 1001}},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 1871, StackCount: 1},
	}}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(petQualityResetGameData(t))

	if _, err := service.ResetPetQuality(context.Background(), 1, 900, 901); err == nil {
		t.Fatal("ResetPetQuality() error = nil, want invalid item")
	}
	if itemRepo.items[901].StackCount != 1 {
		t.Fatalf("invalid item was consumed; stack = %d, want 1", itemRepo.items[901].StackCount)
	}
}

func TestRandomGrowRateInSameColorPreservesEveryTier(t *testing.T) {
	for _, current := range []float64{0.8, 1.0, 1.2, 1.5, 1.8, 2.04, 2.5} {
		next, err := randomGrowRateInSameColor(current)
		if err != nil {
			t.Fatalf("randomGrowRateInSameColor(%v) error = %v", current, err)
		}
		if domainpet.ColorByGrowRate(current) != domainpet.ColorByGrowRate(next) {
			t.Fatalf("tier changed for %v -> %v", current, next)
		}
	}
}

func TestResetPetQualityRejectsFlashMaxThresholdWithoutConsuming(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		900: {ID: 900, CharacterID: 1, TemplateID: 1001, GrowRate: 1.3, CreatureData: map[string]interface{}{"id": 1001}},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 1870, StackCount: 1},
	}}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(petQualityResetGameData(t))

	if _, err := service.ResetPetQuality(context.Background(), 1, 900, 901); err == nil {
		t.Fatal("ResetPetQuality() error = nil, want max-quality rejection")
	}
	if itemRepo.items[901].StackCount != 1 {
		t.Fatalf("max-quality rejection consumed item; stack = %d, want 1", itemRepo.items[901].StackCount)
	}
}
