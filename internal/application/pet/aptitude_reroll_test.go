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

func aptitudeRerollGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	manager := newPetSkillBookGameData(t)
	rows := []json.RawMessage{
		json.RawMessage(`{"id":275,"name":"Tẩy Tủy Đan Sức Mạnh","type":507,"use_type":4,"prop_type":2,"propl_num":1}`),
		json.RawMessage(`{"id":1652,"name":"Tẩy Tủy Đan Sức Mạnh Cao Cấp","type":507,"use_type":4,"prop_type":2,"propl_num":1}`),
	}
	if err := manager.GetCache().LoadTable(models.TableItemTemplate, rows); err != nil {
		t.Fatalf("LoadTable(TBL_ITEM_TEMPLATE) error = %v", err)
	}
	return manager
}

func newAptitudeRerollPetRepo(currentStrength int) *openSkillPetRepo {
	return &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		900: {
			ID:              900,
			CharacterID:     1,
			TemplateID:      1001,
			Level:           20,
			AptStrength:     currentStrength,
			AptAgility:      10,
			AptStamina:      10,
			AptIntelligence: 10,
			AptEnergy:       10,
			GrowRate:        1,
			CreatureData: map[string]interface{}{
				"id":       1001,
				"classIds": 3,
				"qLevel":   3,
			},
			Property: map[string]interface{}{},
		},
	}}
}

func TestRerollPetAptitudeNormalItemUsesEightyToOneTwentyPercentOfTemplate(t *testing.T) {
	petRepo := newAptitudeRerollPetRepo(10)
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 275, StackCount: 2},
	}}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(aptitudeRerollGameData(t))

	result, err := service.RerollPetAptitude(context.Background(), 1, 900, 901)
	if err != nil {
		t.Fatalf("RerollPetAptitude() error = %v", err)
	}
	if result.AptitudeKey != "aptStrength" || result.HighOnly {
		t.Fatalf("result aptitude/highOnly = %q/%v, want aptStrength/false", result.AptitudeKey, result.HighOnly)
	}
	if result.After < 8 || result.After > 12 {
		t.Fatalf("normal reroll = %d, want range 8..12", result.After)
	}
	if petRepo.pets[900].AptStrength != result.After {
		t.Fatalf("persisted aptitude = %d, want %d", petRepo.pets[900].AptStrength, result.After)
	}
	if itemRepo.items[901].StackCount != 1 || result.RemainingStack != 1 {
		t.Fatalf("item stack = %d, remaining = %d, want 1", itemRepo.items[901].StackCount, result.RemainingStack)
	}
	if got := petRepo.pets[900].CreatureData["aptStrength"]; got != result.After && got != stringInt(result.After) {
		t.Fatalf("CreatureData aptStrength = %#v, want %d", got, result.After)
	}
}

func TestRerollPetAptitudeHighGradeOnlyImprovesAndPreservesValue(t *testing.T) {
	petRepo := newAptitudeRerollPetRepo(10)
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 1652, StackCount: 1},
	}}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(aptitudeRerollGameData(t))

	result, err := service.RerollPetAptitude(context.Background(), 1, 900, 901)
	if err != nil {
		t.Fatalf("RerollPetAptitude() error = %v", err)
	}
	if !result.HighOnly || result.After <= result.Before || result.After > 12 {
		t.Fatalf("high-grade reroll before/after/high = %d/%d/%v, want increase in 11..12", result.Before, result.After, result.HighOnly)
	}
	if _, ok := itemRepo.items[901]; ok {
		t.Fatal("single-use high-grade item should be deleted after success")
	}
}

func TestRerollPetAptitudeHighGradeRejectsAtMaximumWithoutConsuming(t *testing.T) {
	petRepo := newAptitudeRerollPetRepo(12)
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 1652, StackCount: 1},
	}}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(aptitudeRerollGameData(t))

	if _, err := service.RerollPetAptitude(context.Background(), 1, 900, 901); err == nil {
		t.Fatal("RerollPetAptitude() error = nil, want max aptitude rejection")
	}
	if itemRepo.items[901].StackCount != 1 {
		t.Fatalf("failed high-grade reroll consumed item; stack = %d, want 1", itemRepo.items[901].StackCount)
	}
}

func stringInt(value int) string {
	return strconv.Itoa(value)
}
