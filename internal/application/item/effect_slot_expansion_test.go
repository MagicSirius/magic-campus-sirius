package item

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

func TestSlotExpansionEffectHandler_CanHandleOnlyExpansionBooks(t *testing.T) {
	h := &slotExpansionEffectHandler{}
	for _, id := range []int{warehouseExpansionBookTemplateID, bagExpansionBookTemplateID, petBagExpansionBookTemplateID} {
		if !h.CanHandle(&models.ItemTemplateTemplate{ID: int64(id)}) {
			t.Fatalf("expected template %d to be handled", id)
		}
	}
	if h.CanHandle(&models.ItemTemplateTemplate{ID: 500}) {
		t.Fatal("ordinary scroll must not be handled as a slot expansion book")
	}
	if h.CanHandle(nil) {
		t.Fatal("nil template must not be handled")
	}
}

func TestSlotExpansionEffectHandler_ExpandsWarehouseAndBag(t *testing.T) {
	tests := []struct {
		name string
		id int
		char *character.Character
		wantBag int
		wantBank int
	}{
		{name: "warehouse", id: warehouseExpansionBookTemplateID, char: &character.Character{BankSlotNum: 1, BagSlotNum: 1}, wantBag: 1, wantBank: 2},
		{name: "bag", id: bagExpansionBookTemplateID, char: &character.Character{BankSlotNum: 1, BagSlotNum: 1}, wantBag: 2, wantBank: 1},
	}
	h := &slotExpansionEffectHandler{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := h.Apply(context.Background(), nil, tt.char, &domainitem.Item{TemplateID: tt.id}, &models.ItemTemplateTemplate{ID: int64(tt.id)})
			if err != nil {
				t.Fatalf("Apply() error = %v", err)
			}
			if tt.char.BagSlotNum != tt.wantBag || tt.char.BankSlotNum != tt.wantBank {
				t.Fatalf("slot counts = bag:%d bank:%d, want bag:%d bank:%d", tt.char.BagSlotNum, tt.char.BankSlotNum, tt.wantBag, tt.wantBank)
			}
			if !result.ConsumeItem {
				t.Fatal("successful expansion must consume exactly one book")
			}
			if !result.RefreshCharacterView {
				t.Fatal("successful expansion must request character view refresh")
			}
			if result.Message == "" {
				t.Fatal("successful expansion must return a confirmation message")
			}
		})
	}
}

func TestSlotExpansionEffectHandler_RejectsMaximumWithoutConsuming(t *testing.T) {
	tests := []struct {
		name string
		id int
		char *character.Character
	}{
		{name: "warehouse", id: warehouseExpansionBookTemplateID, char: &character.Character{BankSlotNum: maxWarehousePages, BagSlotNum: 1}},
		{name: "bag", id: bagExpansionBookTemplateID, char: &character.Character{BankSlotNum: 1, BagSlotNum: maxBagPages}},
	}
	h := &slotExpansionEffectHandler{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			beforeBag, beforeBank := tt.char.BagSlotNum, tt.char.BankSlotNum
			_, err := h.Apply(context.Background(), nil, tt.char, &domainitem.Item{TemplateID: tt.id}, &models.ItemTemplateTemplate{ID: int64(tt.id)})
			if !pkgerrors.Is(err, pkgerrors.ErrCannotUseItem) {
				t.Fatalf("Apply() error = %v, want ErrCannotUseItem", err)
			}
			if tt.char.BagSlotNum != beforeBag || tt.char.BankSlotNum != beforeBank {
				t.Fatal("slot counts changed after rejected expansion")
			}
		})
	}
}

func TestSlotExpansionEffectHandler_ExpandsPetInventory(t *testing.T) {
	h := &slotExpansionEffectHandler{}
	char := &character.Character{PetMaxNum: 35, PetSlots: 35}
	result, err := h.Apply(context.Background(), nil, char, &domainitem.Item{TemplateID: petBagExpansionBookTemplateID}, &models.ItemTemplateTemplate{ID: petBagExpansionBookTemplateID})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if char.PetMaxNum != 36 || char.PetSlots != 36 {
		t.Fatalf("pet slots = max:%d alias:%d, want 36/36", char.PetMaxNum, char.PetSlots)
	}
	if !result.ConsumeItem || !result.RefreshCharacterView {
		t.Fatal("successful pet slot expansion must consume the book and request a view refresh")
	}
}

func TestSlotExpansionEffectHandler_RejectsPetInventoryMaximum(t *testing.T) {
	h := &slotExpansionEffectHandler{}
	char := &character.Character{PetMaxNum: maxPetSlotsFromBook, PetSlots: maxPetSlotsFromBook}
	_, err := h.Apply(context.Background(), nil, char, &domainitem.Item{TemplateID: petBagExpansionBookTemplateID}, &models.ItemTemplateTemplate{ID: petBagExpansionBookTemplateID})
	if !pkgerrors.Is(err, pkgerrors.ErrCannotUseItem) {
		t.Fatalf("Apply() error = %v, want ErrCannotUseItem", err)
	}
	if char.PetMaxNum != maxPetSlotsFromBook {
		t.Fatalf("pet slots changed at maximum: %d", char.PetMaxNum)
	}
}

func TestSlotExpansionEffectHandler_OpensSeventhBackpackPage(t *testing.T) {
	h := &slotExpansionEffectHandler{}
	char := &character.Character{BagSlotNum: 6, BagSlots: 6 * character.SlotsPerBag}
	result, err := h.Apply(context.Background(), nil, char, &domainitem.Item{TemplateID: bagExpansionBookTemplateID}, &models.ItemTemplateTemplate{ID: bagExpansionBookTemplateID})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if char.BagSlotNum != 7 || char.MaxBagSlots() != 7*character.SlotsPerBag {
		t.Fatalf("bag pages/slots = %d/%d, want 7/%d", char.BagSlotNum, char.MaxBagSlots(), 7*character.SlotsPerBag)
	}
	if !result.ConsumeItem {
		t.Fatal("successful seventh-page expansion must consume the book")
	}
}
