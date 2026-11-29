package item

import (
	"context"
	"encoding/json"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func newEquipmentValidationService(t *testing.T, template models.EquiptTemplateTemplate, existingSlot *int) (*Service, *itemServiceTestRepo) {
	t.Helper()
	repo := newItemServiceTestRepo()
	repo.items[100] = &domainitem.Item{
		ID: 100, CharacterID: 1, TemplateID: int(template.ID),
		ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag,
		SlotIndex: 0, StackCount: 1,
	}
	if existingSlot != nil {
		repo.items[200] = &domainitem.Item{
			ID: 200, CharacterID: 1, TemplateID: 9999,
			ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped,
			SlotIndex: *existingSlot, StackCount: 1,
		}
	}
	manager := gamedata.NewManager(nil, zap.NewNop())
	if err := manager.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		mustItemJSON(t, template),
	}); err != nil {
		t.Fatalf("load equipment template: %v", err)
	}
	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(manager)
	return service, repo
}

func TestEquipItem_ValidatesExplicitSlotAgainstTemplatePosition(t *testing.T) {
	tests := []struct {
		name     string
		position float64
		kind     float64
		slot     domainitem.EquipSlot
	}{
		{name: "weapon", position: 1, slot: domainitem.EquipSlotWeapon},
		{name: "flyer special slot", position: 14, slot: 13},
		{name: "magic weapon main slot", position: 15, slot: 14},
		{name: "special slot 16", position: 16, slot: 15},
		{name: "special slot 17", position: 17, slot: 16},
		{name: "special slot 18", position: 18, slot: 17},
		{name: "special slot 19", position: 19, slot: 18},
		{name: "special slot 20", position: 20, slot: 19},
		{name: "dress special slot", position: 21, slot: 20},
		{name: "wing special slot", position: 22, slot: 21},
		{name: "first ring slot", position: 8, slot: domainitem.EquipSlotRing1},
		{name: "second ring slot", position: 8, slot: domainitem.EquipSlotRing2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, repo := newEquipmentValidationService(t, models.EquiptTemplateTemplate{
				ID: 3001, Position: tc.position, Kind: tc.kind,
			}, nil)
			if _, err := service.EquipItem(context.Background(), 1, 100, tc.slot); err != nil {
				t.Fatalf("EquipItem() unexpected error: %v", err)
			}
			got := repo.items[100]
			if got.SlotType != domainitem.SlotTypeEquipped || got.SlotIndex != int(tc.slot) {
				t.Fatalf("item slot = (%d,%d), want (%d,%d)", got.SlotType, got.SlotIndex, domainitem.SlotTypeEquipped, tc.slot)
			}
		})
	}
}

func TestEquipItem_RejectsMismatchedExplicitSlotWithoutMovingItems(t *testing.T) {
	occupiedSlot := 0
	service, repo := newEquipmentValidationService(t, models.EquiptTemplateTemplate{
		ID: 3002, Position: 3, Kind: 1,
	}, &occupiedSlot)

	if _, err := service.EquipItem(context.Background(), 1, 100, domainitem.EquipSlotWeapon); !pkgerrors.Is(err, pkgerrors.ErrCannotEquip) {
		t.Fatalf("EquipItem() error = %v, want ErrCannotEquip", err)
	}
	if got := repo.items[100]; got.SlotType != domainitem.SlotTypeBag || got.SlotIndex != 0 {
		t.Fatalf("incoming item moved on rejected request: slot=(%d,%d)", got.SlotType, got.SlotIndex)
	}
	if got := repo.items[200]; got.SlotType != domainitem.SlotTypeEquipped || got.SlotIndex != occupiedSlot {
		t.Fatalf("existing equipment moved on rejected request: slot=(%d,%d)", got.SlotType, got.SlotIndex)
	}
}

func TestEquipItem_RejectsPetAndOutOfRangeTemplates(t *testing.T) {
	tests := []struct {
		name     string
		position float64
		kind     float64
	}{
		{name: "pet equipment", position: 50, kind: 9},
		{name: "position above character slots", position: 23, kind: 1},
		{name: "fractional position", position: 3.5, kind: 1},
		{name: "zero position", position: 0, kind: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, repo := newEquipmentValidationService(t, models.EquiptTemplateTemplate{
				ID: 3003, Position: tc.position, Kind: tc.kind,
			}, nil)
			if _, err := service.EquipItem(context.Background(), 1, 100, -1); !pkgerrors.Is(err, pkgerrors.ErrCannotEquip) {
				t.Fatalf("EquipItem() error = %v, want ErrCannotEquip", err)
			}
			if got := repo.items[100]; got.SlotType != domainitem.SlotTypeBag || got.SlotIndex != 0 {
				t.Fatalf("invalid item moved: slot=(%d,%d)", got.SlotType, got.SlotIndex)
			}
		})
	}
}

func TestEquipItem_AutoSelectsTemplatePositionAndSecondRingSlot(t *testing.T) {
	t.Run("special visual position", func(t *testing.T) {
		service, repo := newEquipmentValidationService(t, models.EquiptTemplateTemplate{
			ID: 3004, Position: 21, Kind: 1,
		}, nil)
		if _, err := service.EquipItem(context.Background(), 1, 100, -1); err != nil {
			t.Fatalf("EquipItem() unexpected error: %v", err)
		}
		if got := repo.items[100]; got.SlotType != domainitem.SlotTypeEquipped || got.SlotIndex != 20 {
			t.Fatalf("auto-selected slot = (%d,%d), want equipped/20", got.SlotType, got.SlotIndex)
		}
	})

	t.Run("second ring slot when first is occupied", func(t *testing.T) {
		firstRingSlot := 7
		service, repo := newEquipmentValidationService(t, models.EquiptTemplateTemplate{
			ID: 3005, Position: 8, Kind: 1,
		}, &firstRingSlot)
		if _, err := service.EquipItem(context.Background(), 1, 100, -1); err != nil {
			t.Fatalf("EquipItem() unexpected error: %v", err)
		}
		if got := repo.items[100]; got.SlotType != domainitem.SlotTypeEquipped || got.SlotIndex != 8 {
			t.Fatalf("auto-selected ring slot = (%d,%d), want equipped/8", got.SlotType, got.SlotIndex)
		}
	})
}
