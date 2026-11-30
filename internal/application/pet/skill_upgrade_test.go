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

func TestUpgradePetSkillConsumesQualityBookAndUpdatesSkillSlot(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		2484410: {
			ID: 2484410, CharacterID: 1, TemplateID: 1001, Level: 1, GrowRate: 1,
			AptStrength: 10, AptAgility: 10, AptStamina: 10, AptIntelligence: 10, AptEnergy: 10,
			CreatureData: map[string]interface{}{"id": 1001, "classIds": 3, "qLevel": 3},
			Property: map[string]interface{}{"skill1": 7001},
		},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		9001: {ID: 9001, CharacterID: 1, TemplateID: 1367, SlotType: domainitem.SlotTypeBag, StackCount: 4},
	}}
	manager := gamedata.NewManager(nil, zap.NewNop())
	if err := manager.GetCache().LoadTable(models.TableCreature, []json.RawMessage{
		json.RawMessage(`{"id":1001,"name":"Test Pet","q_level":3,"class_ids":3,"apt_strength":10,"apt_agility":10,"apt_stamina":10,"apt_intelligence":10,"apt_energy":10,"grow_base":1,"element":1}`),
	}); err != nil { t.Fatal(err) }
	if err := manager.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{
		json.RawMessage(`{"id":1367,"name":"Sách Huấn Luyện Pet Cao Cấp","kind":5,"type":550,"use_type":4}`),
	}); err != nil { t.Fatal(err) }
	if err := manager.GetCache().LoadTable(models.TableSkill, []json.RawMessage{
		json.RawMessage(`{"id":7001,"name":"Pet Spell","code_name":"pet_spell","level":1,"use_env":2,"cre_kind":"3|3","buff_id":0}`),
		json.RawMessage(`{"id":7002,"name":"Pet Spell","code_name":"pet_spell","level":2,"use_env":2,"cre_kind":"3|3","buff_id":0}`),
		json.RawMessage(`{"id":7003,"name":"Pet Spell","code_name":"pet_spell","level":3,"use_env":2,"cre_kind":"3|3","buff_id":0}`),
	}); err != nil { t.Fatal(err) }

	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(manager)

	result, err := service.UpgradePetSkill(context.Background(), 1, 2484410, 1)
	if err != nil { t.Fatalf("UpgradePetSkill() error = %v", err) }
	if result.SkillID != 7002 || result.BookTemplateID != 1367 || result.BooksConsumed != 1 {
		t.Fatalf("unexpected upgrade result: %+v", result)
	}
	if got := petSkillSlotValue(petRepo.pets[2484410], 1); got != 7002 {
		t.Fatalf("stored pet skill = %d, want 7002", got)
	}
	if got := itemRepo.items[9001].StackCount; got != 3 {
		t.Fatalf("remaining book stack = %d, want 3", got)
	}

	result, err = service.UpgradePetSkill(context.Background(), 1, 2484410, 1)
	if err != nil { t.Fatalf("second UpgradePetSkill() error = %v", err) }
	if result.SkillID != 7003 || result.BooksConsumed != 3 {
		t.Fatalf("level-2 upgrade should consume three books: %+v", result)
	}
	if _, ok := itemRepo.items[9001]; ok {
		t.Fatal("book stack should be deleted after consuming all three books")
	}
}

func TestUpgradePetSkillDoesNotChangePetWithoutEnoughBooks(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		2484410: {
			ID: 2484410, CharacterID: 1, TemplateID: 1001, Level: 1, GrowRate: 1,
			AptStrength: 10, AptAgility: 10, AptStamina: 10, AptIntelligence: 10, AptEnergy: 10,
			CreatureData: map[string]interface{}{"id": 1001, "classIds": 3, "qLevel": 3},
			Property: map[string]interface{}{"skill1": 7002},
		},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		9001: {ID: 9001, CharacterID: 1, TemplateID: 1367, SlotType: domainitem.SlotTypeBag, StackCount: 2},
	}}
	manager := gamedata.NewManager(nil, zap.NewNop())
	_ = manager.GetCache().LoadTable(models.TableCreature, []json.RawMessage{
		json.RawMessage(`{"id":1001,"name":"Test Pet","q_level":3,"class_ids":3,"apt_strength":10,"apt_agility":10,"apt_stamina":10,"apt_intelligence":10,"apt_energy":10,"grow_base":1,"element":1}`),
	})
	_ = manager.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{
		json.RawMessage(`{"id":1367,"name":"Sách Huấn Luyện Pet Cao Cấp","kind":5,"type":550,"use_type":4}`),
	})
	_ = manager.GetCache().LoadTable(models.TableSkill, []json.RawMessage{
		json.RawMessage(`{"id":7002,"name":"Pet Spell","code_name":"pet_spell","level":2,"use_env":2,"cre_kind":"3|3","buff_id":0}`),
		json.RawMessage(`{"id":7003,"name":"Pet Spell","code_name":"pet_spell","level":3,"use_env":2,"cre_kind":"3|3","buff_id":0}`),
	})
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(manager)

	if _, err := service.UpgradePetSkill(context.Background(), 1, 2484410, 1); err == nil {
		t.Fatal("UpgradePetSkill() error = nil, want insufficient books")
	}
	if got := petSkillSlotValue(petRepo.pets[2484410], 1); got != 7002 {
		t.Fatalf("pet skill changed despite insufficient books: got %d, want 7002", got)
	}
	if got := itemRepo.items[9001].StackCount; got != 2 {
		t.Fatalf("book stack changed despite failed upgrade: got %d, want 2", got)
	}
}
