package pet

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func newSpecialFoodGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	manager := newPetSkillBookGameData(t)
	cache := manager.GetCache()

	load := func(table string, rows ...string) {
		t.Helper()
		records := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			records = append(records, json.RawMessage(row))
		}
		if err := cache.LoadTable(table, records); err != nil {
			t.Fatalf("LoadTable(%s) error = %v", table, err)
		}
	}

	load(models.TableItemTemplate,
		`{"id":2544,"name":"Quả Hạch Thần Kỳ","type":550,"use_type":2,"propl_num":3}`,
	)
	load(models.TableSkill,
		`{"id":5133,"name":"Thích Vũ","code_name":"SKILL528001","level":1,"buff_id":1747}`,
		`{"id":5144,"name":"Phản Xạ","code_name":"SKILL528501","level":1,"buff_id":1752}`,
	)
	return manager
}

func TestLearnSkillFromFoodGrantsOneAllowedSkillAndConsumesItem(t *testing.T) {
	petRepo := &openSkillPetRepo{
		pets: map[int64]*domainpet.Pet{
			900: {
				ID:          900,
				CharacterID: 1,
				TemplateID:  876,
				Level:       20,
				CreatureData: map[string]interface{}{
					"qLevel": 3,
				},
				Property: map[string]interface{}{},
			},
		},
	}
	itemRepo := &bookSkillItemRepo{
		items: map[int64]*domainitem.Item{
			901: {ID: 901, CharacterID: 1, TemplateID: 2544, StackCount: 2},
		},
	}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(newSpecialFoodGameData(t))

	result, err := service.LearnSkillFromFood(context.Background(), 1, 900, 901)
	if err != nil {
		t.Fatalf("LearnSkillFromFood() error = %v", err)
	}
	if result.SkillID != 5133 && result.SkillID != 5144 {
		t.Fatalf("LearnSkillFromFood() skillID = %d, want 5133 or 5144", result.SkillID)
	}
	if result.SlotKey != "skill1" {
		t.Fatalf("LearnSkillFromFood() slotKey = %q, want skill1", result.SlotKey)
	}
	if result.RemainingStack != 1 || itemRepo.items[901].StackCount != 1 {
		t.Fatalf("remaining stack = %d, stored stack = %d, want 1", result.RemainingStack, itemRepo.items[901].StackCount)
	}
	if petSkillSlotValue(petRepo.pets[900], 1) != result.SkillID {
		t.Fatalf("stored pet skill = %d, want %d", petSkillSlotValue(petRepo.pets[900], 1), result.SkillID)
	}
}

func TestLearnSkillFromFoodChoosesUnlearnedSkill(t *testing.T) {
	petRepo := &openSkillPetRepo{
		pets: map[int64]*domainpet.Pet{
			900: {
				ID:          900,
				CharacterID: 1,
				TemplateID:  876,
				CreatureData: map[string]interface{}{"qLevel": 3},
				Property: map[string]interface{}{"skill1": 5133},
			},
		},
	}
	itemRepo := &bookSkillItemRepo{
		items: map[int64]*domainitem.Item{
			901: {ID: 901, CharacterID: 1, TemplateID: 2544, StackCount: 1},
		},
	}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(newSpecialFoodGameData(t))

	result, err := service.LearnSkillFromFood(context.Background(), 1, 900, 901)
	if err != nil {
		t.Fatalf("LearnSkillFromFood() error = %v", err)
	}
	if result.SkillID != 5144 {
		t.Fatalf("LearnSkillFromFood() skillID = %d, want remaining unlearned skill 5144", result.SkillID)
	}
}

func TestLearnSkillFromFoodRejectsWrongPetWithoutConsumingItem(t *testing.T) {
	petRepo := &openSkillPetRepo{
		pets: map[int64]*domainpet.Pet{
			900: {
				ID:          900,
				CharacterID: 1,
				TemplateID:  903,
				CreatureData: map[string]interface{}{"qLevel": 3},
				Property: map[string]interface{}{},
			},
		},
	}
	itemRepo := &bookSkillItemRepo{
		items: map[int64]*domainitem.Item{
			901: {ID: 901, CharacterID: 1, TemplateID: 2544, StackCount: 1},
		},
	}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(newSpecialFoodGameData(t))

	_, err := service.LearnSkillFromFood(context.Background(), 1, 900, 901)
	var foodErr *PetSkillBookError
	if !errors.As(err, &foodErr) || foodErr.Failure != PetSkillBookFailureBook {
		t.Fatalf("LearnSkillFromFood() error = %v, want invalid food/pet failure", err)
	}
	if itemRepo.items[901].StackCount != 1 {
		t.Fatalf("wrong-pet use consumed food; stack = %d, want 1", itemRepo.items[901].StackCount)
	}
}

func TestLearnSkillFromFoodRejectsWhenBothSkillsAlreadyLearned(t *testing.T) {
	petRepo := &openSkillPetRepo{
		pets: map[int64]*domainpet.Pet{
			900: {
				ID:          900,
				CharacterID: 1,
				TemplateID:  876,
				CreatureData: map[string]interface{}{"qLevel": 3},
				Property: map[string]interface{}{"skill1": 5133, "skill2": 5144},
			},
		},
	}
	itemRepo := &bookSkillItemRepo{
		items: map[int64]*domainitem.Item{
			901: {ID: 901, CharacterID: 1, TemplateID: 2544, StackCount: 1},
		},
	}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(newSpecialFoodGameData(t))

	_, err := service.LearnSkillFromFood(context.Background(), 1, 900, 901)
	var foodErr *PetSkillBookError
	if !errors.As(err, &foodErr) || foodErr.Failure != PetSkillBookFailureLearn {
		t.Fatalf("LearnSkillFromFood() error = %v, want no eligible skill failure", err)
	}
	if itemRepo.items[901].StackCount != 1 {
		t.Fatalf("failed learning consumed food; stack = %d, want 1", itemRepo.items[901].StackCount)
	}
}

func TestIsPetSkillFoodItem(t *testing.T) {
	for _, id := range []int{2544, 2793, 3401, 3623, 4191, 5234, 5938, 6133, 6500, 6584, 6707, 6717, 6898} {
		if !IsPetSkillFoodItem(id) {
			t.Errorf("IsPetSkillFoodItem(%d) = false, want true", id)
		}
	}
	if IsPetSkillFoodItem(7051) {
		t.Fatal("item 7051 has no verified skill mapping and must not be guessed")
	}
	if IsPetSkillFoodItem(2543) {
		t.Fatal("unregistered item 2543 was treated as a pet skill food")
	}
}

func TestPetTemplateAllowed(t *testing.T) {
	if !petTemplateAllowed(1422, []int{876, 1422}) {
		t.Fatal("evolved pet template should be allowed")
	}
	if petTemplateAllowed(903, []int{876, 1422}) {
		t.Fatal("unrelated pet template should not be allowed")
	}
	if !errors.Is(pkgerrors.ErrNotFound, pkgerrors.ErrNotFound) {
		t.Fatal("sanity check")
	}
}
