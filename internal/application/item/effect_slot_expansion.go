// Open-sourced by BaoLT

package item

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	warehouseExpansionBookTemplateID = 324
	bagExpansionBookTemplateID       = 325
	petBagExpansionBookTemplateID    = 326
	maxWarehousePages                = 5
	maxBagPages                      = 7
	maxPetSlotsFromBook              = 84
)

type slotExpansionEffectHandler struct{}

func (h *slotExpansionEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return tpl != nil && (tpl.ID == warehouseExpansionBookTemplateID || tpl.ID == bagExpansionBookTemplateID || tpl.ID == petBagExpansionBookTemplateID)
}

func (h *slotExpansionEffectHandler) Apply(_ context.Context, _ *UseContext, char *character.Character, _ *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if char == nil || tpl == nil || !h.CanHandle(tpl) {
		return nil, pkgerrors.ErrCannotUseItem
	}

	char.NormalizeSlotFields()
	result := NewEffectResult()

	switch tpl.ID {
	case warehouseExpansionBookTemplateID:
		if char.BankSlotNum >= maxWarehousePages {
			return nil, pkgerrors.ErrCannotUseItem
		}
		char.SetBankSlotNum(char.BankSlotNum + 1)
		result.Message = fmt.Sprintf("Armazém expandido: %d/%d espaços.", char.BankSlotNum, maxWarehousePages)
	case bagExpansionBookTemplateID:
		if char.BagSlotNum >= maxBagPages {
			return nil, pkgerrors.ErrCannotUseItem
		}
		char.SetBagSlotNum(char.BagSlotNum + 1)
		result.Message = fmt.Sprintf("Mochila expandida: %d/%d espaços.", char.BagSlotNum, maxBagPages)
	case petBagExpansionBookTemplateID:
		if char.PetMaxNum <= 0 {
			char.PetMaxNum = char.PetSlots
		}
		if char.PetMaxNum >= maxPetSlotsFromBook {
			return nil, pkgerrors.ErrCannotUseItem
		}
		char.PetMaxNum++
		char.PetSlots = char.PetMaxNum
		char.NormalizeSlotFields()
		result.Message = fmt.Sprintf("Espaço de mascotes expandido: %d/%d.", char.PetMaxNum, maxPetSlotsFromBook)
	}

	result.RefreshCharacterView = true
	return result, nil
}
