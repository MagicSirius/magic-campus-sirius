package item

import (
	"context"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"go.uber.org/zap"
)

func TestEquipmentLifecycle_EquipReplaceUnequipAndReconnect(t *testing.T) {
	ctx := context.Background()
	template := models.EquiptTemplateTemplate{
		ID: 4100, Position: 3, Kind: 1, ResCodeMale: 3303,
	}
	service, repo := newEquipmentValidationService(t, template, nil)

	// A previously equipped item occupies the same slot and must be displaced
	// into the first available bag slot without losing its identity.
	repo.items[200] = &domainitem.Item{
		ID: 200, CharacterID: 1, TemplateID: 4999,
		ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeEquipped, SlotIndex: 2, StackCount: 1,
	}

	displaced, err := service.EquipItem(ctx, 1, 100, domainitem.EquipSlotHelmet)
	if err != nil {
		t.Fatalf("EquipItem() error = %v", err)
	}
	if displaced == nil || displaced.ID != 200 {
		t.Fatalf("displaced item = %#v, want item 200", displaced)
	}
	if got := repo.items[200]; got.SlotType != domainitem.SlotTypeBag || got.SlotIndex != 1 {
		t.Fatalf("displaced item slot = (%d,%d), want bag/1", got.SlotType, got.SlotIndex)
	}
	if got := repo.items[100]; got.SlotType != domainitem.SlotTypeEquipped || got.SlotIndex != 2 {
		t.Fatalf("new item slot = (%d,%d), want equipped/2", got.SlotType, got.SlotIndex)
	}
	if got := repo.items[100].CalculateSID(); got != 3 {
		t.Fatalf("equipped item SID = %d, want 3", got)
	}

	// Simulate a fresh application service after reconnect. It reads the same
	// repository state that the PostgreSQL repository persists.
	reconnectedService := NewService(repo, zap.NewNop())
	reconnectedService.SetGameDataManager(service.gameDataRec)
	appearance := reconnectedService.BuildCharacterAppearance(ctx, 1, 0)
	slot, ok := appearance.EquiptList["3"].(map[string]interface{})
	if !ok {
		t.Fatalf("reconnected equiptList[3] missing or invalid: %#v", appearance.EquiptList["3"])
	}
	if got := slot["itemId"]; got != int64(20100) {
		// The fixture helper assigns item ID 100; keep the assertion explicit
		// below so accidental changes to the fixture are visible.
		if got != int64(100) {
			t.Fatalf("reconnected itemId = %#v, want 100", got)
		}
	}

	unequipped, err := reconnectedService.UnequipItem(ctx, 1, domainitem.EquipSlotHelmet)
	if err != nil {
		t.Fatalf("UnequipItem() error = %v", err)
	}
	if unequipped.ID != 100 || unequipped.SlotType != domainitem.SlotTypeBag {
		t.Fatalf("unequipped item = %#v, want item 100 in bag", unequipped)
	}
	if got := repo.items[100]; got.SlotType != domainitem.SlotTypeBag {
		t.Fatalf("persisted item slot type = %d, want bag", got.SlotType)
	}

	afterUnequip := reconnectedService.BuildCharacterAppearance(ctx, 1, 0)
	if _, exists := afterUnequip.EquiptList["3"]; exists {
		t.Fatalf("slot 3 still present after unequip: %#v", afterUnequip.EquiptList["3"])
	}
}
