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

func divineBeastResetGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	manager := newPetSkillBookGameData(t)
	rows := []json.RawMessage{
		json.RawMessage(`{"id":1003,"name":"Test Divine Beast","apt_strength":10,"apt_agility":10,"apt_stamina":10,"apt_intelligence":10,"apt_energy":10,"grow_base":1,"element":1,"q_level":3,"class_ids":10}`),
	}
	if err := manager.GetCache().LoadTable(models.TableCreature, rows); err != nil {
		t.Fatalf("LoadTable(TBL_CREATURE) error = %v", err)
	}
	itemRows := []json.RawMessage{
		json.RawMessage(`{"id":1526,"name":"Quy Nguyên Đơn (Thần Thú)","type":507,"use_type":4,"prop_type":1,"propl_num":1}`),
	}
	if err := manager.GetCache().LoadTable(models.TableItemTemplate, itemRows); err != nil {
		t.Fatalf("LoadTable(TBL_ITEM_TEMPLATE) error = %v", err)
	}
	return manager
}

func newDivineBeastResetService(t *testing.T, petRepo *openSkillPetRepo, itemRepo *bookSkillItemRepo) *Service {
	t.Helper()
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(divineBeastResetGameData(t))
	return service
}

func TestResetDivineBeastAttributePointsReturnsAllocatedPointsAndPreservesCultivation(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		900: {
			ID: 900, CharacterID: 1, TemplateID: 1003, Level: 20,
			AttrPoints: 40, DistributedAttrPoints: 10, MaxAttrPoints: 50,
			AptStrengthEx: 5, AptAgilityEx: 3, AptStaminaEx: 2, AptIntelligenceEx: 1, AptEnergyEx: 4,
			CreatureData: map[string]interface{}{"id": 1003, "classIds": 10},
			Property: map[string]interface{}{
				"distributedAptStrength": 2,
				"distributedAptAgility":  3,
				"distributedAptStamina":  2,
				"distributedAptIntelligence": 1,
				"distributedAptEnergy": 2,
			},
		},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 1526, StackCount: 1},
	}}
	service := newDivineBeastResetService(t, petRepo, itemRepo)

	result, err := service.ResetDivineBeastAttributePoints(context.Background(), 1, 900, 901)
	if err != nil {
		t.Fatalf("ResetDivineBeastAttributePoints() error = %v", err)
	}
	if result.ReturnedPoints != 10 || result.Pet.AttrPoints != 50 || result.Pet.DistributedAttrPoints != 0 {
		t.Fatalf("points returned/free/distributed = %d/%d/%d, want 10/50/0", result.ReturnedPoints, result.Pet.AttrPoints, result.Pet.DistributedAttrPoints)
	}
	if result.Pet.AptStrengthEx != 3 || result.Pet.AptAgilityEx != 0 || result.Pet.AptStaminaEx != 0 || result.Pet.AptIntelligenceEx != 0 || result.Pet.AptEnergyEx != 2 {
		t.Fatalf("remaining extra aptitudes = %d/%d/%d/%d/%d; cultivation bonuses must be preserved", result.Pet.AptStrengthEx, result.Pet.AptAgilityEx, result.Pet.AptStaminaEx, result.Pet.AptIntelligenceEx, result.Pet.AptEnergyEx)
	}
	for _, entry := range distributedAptitudeLedger {
		if got := result.Pet.Property[entry.key]; got != 0 {
			t.Fatalf("ledger %q = %#v, want 0", entry.key, got)
		}
	}
	if result.Pet.Property["lastPoint"] != 50 {
		t.Fatalf("property.lastPoint = %#v, want 50", result.Pet.Property["lastPoint"])
	}
	if _, ok := itemRepo.items[901]; ok {
		t.Fatal("single-use reset item should be consumed")
	}
}

func TestResetDivineBeastAttributePointsSupportsLegacyRecordWithoutExtraAptitudes(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		900: {
			ID: 900, CharacterID: 1, TemplateID: 1003, Level: 20,
			AttrPoints: 0, DistributedAttrPoints: 110,
			CreatureData: map[string]interface{}{"id": 1003, "classIds": 10},
			Property: map[string]interface{}{},
		},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 1526, StackCount: 1},
	}}
	service := newDivineBeastResetService(t, petRepo, itemRepo)

	result, err := service.ResetDivineBeastAttributePoints(context.Background(), 1, 900, 901)
	if err != nil {
		t.Fatalf("ResetDivineBeastAttributePoints() legacy error = %v", err)
	}
	if result.Pet.AttrPoints != 110 || result.Pet.DistributedAttrPoints != 0 {
		t.Fatalf("legacy free/distributed points = %d/%d, want 110/0", result.Pet.AttrPoints, result.Pet.DistributedAttrPoints)
	}
}

func TestResetDivineBeastAttributePointsRejectsAmbiguousLegacyBonusesWithoutConsuming(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		900: {
			ID: 900, CharacterID: 1, TemplateID: 1003, Level: 20,
			AttrPoints: 0, DistributedAttrPoints: 60, AptStrengthEx: 8, AptAgilityEx: 8,
			AptStaminaEx: 8, AptIntelligenceEx: 8, AptEnergyEx: 8,
			CreatureData: map[string]interface{}{"id": 1003, "classIds": 10},
			Property: map[string]interface{}{},
		},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		901: {ID: 901, CharacterID: 1, TemplateID: 1526, StackCount: 1},
	}}
	service := newDivineBeastResetService(t, petRepo, itemRepo)

	if _, err := service.ResetDivineBeastAttributePoints(context.Background(), 1, 900, 901); err == nil {
		t.Fatal("ResetDivineBeastAttributePoints() error = nil, want ambiguous legacy data rejection")
	}
	if itemRepo.items[901].StackCount != 1 {
		t.Fatalf("ambiguous legacy record consumed item; stack = %d, want 1", itemRepo.items[901].StackCount)
	}
	if petRepo.pets[900].DistributedAttrPoints != 60 || petRepo.pets[900].AptStrengthEx != 8 {
		t.Fatal("ambiguous legacy record was modified")
	}
}

func TestAllocateAttributePointsTracksPerStatAllocationForReset(t *testing.T) {
	p := &domainpet.Pet{AttrPoints: 10, Property: map[string]interface{}{}}
	if got := p.AllocateAttributePoints(2, 3, 1, 2, 2); got != 10 {
		t.Fatalf("AllocateAttributePoints() = %d, want 10", got)
	}
	if p.DistributedAttrPoints != 10 || p.AttrPoints != 0 {
		t.Fatalf("free/distributed points = %d/%d, want 0/10", p.AttrPoints, p.DistributedAttrPoints)
	}
	want := map[string]int{
		"distributedAptStrength": 2,
		"distributedAptAgility": 3,
		"distributedAptStamina": 1,
		"distributedAptIntelligence": 2,
		"distributedAptEnergy": 2,
	}
	for key, expected := range want {
		if got := p.Property[key]; got != expected {
			t.Fatalf("ledger %s = %#v, want %d", key, got, expected)
		}
	}
}

func TestResetDivineBeastAttributePointsAcceptsTrackedLedgerBelowLegacyCounter(t *testing.T) {
	petRepo := &openSkillPetRepo{pets: map[int64]*domainpet.Pet{
		102: {
			ID: 102, CharacterID: 1, TemplateID: 1003, Level: 20,
			AttrPoints: 0, DistributedAttrPoints: 220, MaxAttrPoints: 220,
			AptIntelligenceEx: 110,
			CreatureData: map[string]interface{}{"id": 1003, "classIds": 10},
			Property: map[string]interface{}{
				"distributedAptStrength": 0,
				"distributedAptAgility": 0,
				"distributedAptStamina": 0,
				"distributedAptIntelligence": 110,
				"distributedAptEnergy": 0,
			},
		},
	}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		2117: {ID: 2117, CharacterID: 1, TemplateID: 1526, StackCount: 1},
	}}
	service := newDivineBeastResetService(t, petRepo, itemRepo)

	result, err := service.ResetDivineBeastAttributePoints(context.Background(), 1, 102, 2117)
	if err != nil {
		t.Fatalf("ResetDivineBeastAttributePoints() legacy counter mismatch error = %v", err)
	}
	if result.ReturnedPoints != 220 || result.Pet.AttrPoints != 220 || result.Pet.DistributedAttrPoints != 0 {
		t.Fatalf("points returned/free/distributed = %d/%d/%d, want 220/220/0", result.ReturnedPoints, result.Pet.AttrPoints, result.Pet.DistributedAttrPoints)
	}
	if result.Pet.AptIntelligenceEx != 0 {
		t.Fatalf("apt_intelligence_ex = %d, want 0", result.Pet.AptIntelligenceEx)
	}
	if _, ok := itemRepo.items[2117]; ok {
		t.Fatal("reset item should be consumed")
	}
}
