package item

import (
	"context"
	"errors"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

type failingAtomicMoveRepo struct {
	*itemServiceTestRepo
	err error
}

func (r *failingAtomicMoveRepo) MoveItems(ctx context.Context, moves []domainitem.SlotMove) error {
	return r.err
}

func TestEquipItem_ReplacementLeavesBothItemsUnchangedWhenAtomicMoveFails(t *testing.T) {
	occupiedSlot := 2
	service, repo := newEquipmentValidationService(t, models.EquiptTemplateTemplate{
		ID: 4200, Position: 3, Kind: 1,
	}, &occupiedSlot)
	repo.items[200] = &domainitem.Item{
		ID: 200, CharacterID: 1, TemplateID: 4999,
		ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeEquipped, SlotIndex: occupiedSlot, StackCount: 1,
	}
	beforeExisting := *repo.items[200]
	beforeIncoming := *repo.items[100]
	service.itemRepo = &failingAtomicMoveRepo{
		itemServiceTestRepo: repo,
		err: errors.New("simulated transaction failure"),
	}

	if _, err := service.EquipItem(context.Background(), 1, 100, domainitem.EquipSlot(2)); err == nil {
		t.Fatal("EquipItem() expected atomic move failure")
	}
	if got := repo.items[200]; got.SlotType != beforeExisting.SlotType || got.SlotIndex != beforeExisting.SlotIndex {
		t.Fatalf("existing item changed after failed transaction: slot=(%d,%d)", got.SlotType, got.SlotIndex)
	}
	if got := repo.items[100]; got.SlotType != beforeIncoming.SlotType || got.SlotIndex != beforeIncoming.SlotIndex {
		t.Fatalf("incoming item changed after failed transaction: slot=(%d,%d)", got.SlotType, got.SlotIndex)
	}
}

func TestUnequipItem_LeavesEquipmentUnchangedWhenAtomicMoveFails(t *testing.T) {
	service, repo := newEquipmentValidationService(t, models.EquiptTemplateTemplate{
		ID: 4300, Position: 3, Kind: 1,
	}, nil)
	repo.items[100].SlotType = domainitem.SlotTypeEquipped
	repo.items[100].SlotIndex = 2
	before := *repo.items[100]
	service.itemRepo = &failingAtomicMoveRepo{
		itemServiceTestRepo: repo,
		err: errors.New("simulated transaction failure"),
	}

	if _, err := service.UnequipItem(context.Background(), 1, domainitem.EquipSlot(2)); err == nil {
		t.Fatal("UnequipItem() expected atomic move failure")
	}
	if got := repo.items[100]; got.SlotType != before.SlotType || got.SlotIndex != before.SlotIndex {
		t.Fatalf("equipment changed after failed unequip: slot=(%d,%d), want (%d,%d)",
			got.SlotType, got.SlotIndex, before.SlotType, before.SlotIndex)
	}
}
