// Open-sourced by BaoLT

package item

import (
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
)

type itemCallbackSender interface {
	SendCallback(method string, args ...interface{}) error
}

func sendUpdatedPetCallbacks(sender itemCallbackSender, pets []*domainpet.Pet) {
	if sender == nil {
		return
	}
	for _, pet := range pets {
		if pet == nil {
			continue
		}
		_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "life", strconv.Itoa(pet.Life))

		// Pet consumables can cause a level-up and recalculate derived stats.
		// Push the updated fields to the current Flash session instead of
		// requiring the player to relog to see the new pet state.
		wrapped := pet.ToDTO()
		data, ok := wrapped["data"].(map[string]interface{})
		if !ok {
			continue
		}
		for _, key := range []string{
			"level", "exp", "attLastPoint", "currentHp", "currentMp", "hpMax", "mpMax", "close", "creatureData",
			"aptStrength", "aptAgility", "aptStamina", "aptIntelligence", "aptEnergy",
			"aptStrengthEx", "aptAgilityEx", "aptStaminaEx", "aptIntelligenceEx", "aptEnergyEx",
		} {
			if value, exists := data[key]; exists {
				_ = sender.SendCallback("onUpdatePet", float64(pet.ID), key, value)
			}
		}
	}
}
