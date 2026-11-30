// Open-sourced by BaoLT

package pet

import (
	"errors"
	"fmt"
	"strconv"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) PetJoin(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	// The Flash PetFuncPanel sends five scalar arguments:
	// mainPetID, materialPet1ID, materialPet2ID, materialPet3ID, materialPet4ID.
	// Do not parse args[1] as a slice: doing so silently ignored all four materials.
	if err := requireArgs(args, 5); err != nil {
		return map[string]interface{}{"flag": false}, nil
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	mainPetID, err := parseInt64Arg(args[0])
	if err != nil {
		return map[string]interface{}{"flag": false}, nil
	}
	materialPetIDs := make([]int64, 0, 4)
	for _, arg := range args[1:5] {
		id, parseErr := parseInt64Arg(arg)
		if parseErr != nil {
			return map[string]interface{}{"flag": false}, nil
		}
		materialPetIDs = append(materialPetIDs, id)
	}

	p, err := h.petService.SeniorFusePets(ctx.Context, characterID, mainPetID, materialPetIDs)
	if err != nil {
		h.logger.Warn("Pet fusion failed",
			zap.Int64("character_id", characterID),
			zap.Int64("main_pet_id", mainPetID),
			zap.Error(err))
		return map[string]interface{}{"flag": false}, nil
	}

	// Keep the existing Flash callback contract. The panel expects flag/pid/grow,
	// then refreshes the main pet and the bag after removing the four materials.
	grow := p.GrowRate + p.GrowRateAdd
	for _, materialPetID := range materialPetIDs {
		if err := ctx.Connection.SendCallback("onDelPet", float64(materialPetID)); err != nil {
			h.logger.Warn("Failed to remove fused material pet from client list",
				zap.Int64("pet_id", materialPetID), zap.Error(err))
		}
	}
	_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "growRate", grow)
	sendPetPropRefresh(ctx, p)

	h.logger.Info("Pets fused",
		zap.Int64("character_id", characterID),
		zap.Int64("main_pet_id", mainPetID),
		zap.Int("material_count", len(materialPetIDs)))

	return map[string]interface{}{
		"flag": true,
		"pid":  float64(p.ID),
		"grow": grow,
	}, nil
}

func (h *Handler) SeniorPetJoin(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	mainPetID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	materialPetIDs := parseInt64SliceArg(args[1])

	p, err := h.petService.SeniorFusePets(ctx.Context, characterID, mainPetID, materialPetIDs)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Senior pet fusion completed",
		zap.Int64("character_id", characterID),
		zap.Int64("main_pet_id", mainPetID),
		zap.Int("material_count", len(materialPetIDs)))

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDetailDTO(),
	}, nil
}

func (h *Handler) PetXd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return map[string]interface{}{"f": false}, nil
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}
	itemID, err := parseInt64Arg(args[1])
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}

	result, err := h.petService.ResetDivineBeastAttributePoints(ctx.Context, characterID, petID, itemID)
	if err != nil {
		h.logger.Warn("Divine beast attribute reset failed",
			zap.Int64("character_id", characterID),
			zap.Int64("pet_id", petID),
			zap.Int64("item_id", itemID),
			zap.Error(err))
		return map[string]interface{}{"f": false}, nil
	}

	// The Flash PetFuncPanel.onXd contract expects f and pet. The detail DTO
	// includes property.finalStrength..finalEnergy and attLastPoint.
	sendPetAttributeRefresh(ctx, result.Pet)

	h.logger.Info("Divine beast attribute points reset",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int64("item_id", itemID),
		zap.Int("returned_points", result.ReturnedPoints))

	return map[string]interface{}{
		"f":   true,
		"pet": result.Pet.ToDetailDTO(),
	}, nil
}

func (h *Handler) PetPzXsd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	itemID, err := parseIntArg(args[1])
	if err != nil {
		return nil, err
	}

	result, err := h.petService.ResetPetQuality(ctx.Context, characterID, petID, int64(itemID))
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}

	// The Flash PetFuncPanel.onPzXsd contract expects f/p/t/num/i/n/before/after.
	// Keep both the open pet panel and the bag synchronized immediately.
	sendPetAttributeRefresh(ctx, result.Pet)

	h.logger.Info("Pet quality reset performed",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("item_id", itemID),
		zap.Float64("before", result.Before),
		zap.Float64("after", result.After))

	return map[string]interface{}{
		"f":      true,
		"p":      petID,
		"t":      "growRate",
		"num":    strconv.FormatFloat(result.After, 'f', 3, 64),
		"i":      itemID,
		"n":      result.RemainingStack,
		"before": result.Before,
		"after":  result.After,
	}, nil
}

func (h *Handler) PetXsd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return map[string]interface{}{"f": false}, nil
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}
	itemID, err := parseInt64Arg(args[1])
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}

	result, err := h.petService.RerollPetAptitude(ctx.Context, characterID, petID, itemID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}

	// Match the original Flash PetFuncPanel.onXsd response contract.
	sendPetAttributeRefresh(ctx, result.Pet)

	h.logger.Info("Pet aptitude rerolled",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int64("item_id", itemID),
		zap.String("aptitude", result.AptitudeKey),
		zap.Int("before", result.Before),
		zap.Int("after", result.After))

	return map[string]interface{}{
		"f":       true,
		"p":       petID,
		"t":       result.AptitudeKey,
		"num":     strconv.Itoa(result.After),
		"i":       itemID,
		"n":       result.RemainingStack,
		"before":  result.Before,
		"after":   result.After,
		"type":    result.AptitudeKey,
		"aptHigh": result.HighOnly,
	}, nil
}

func (h *Handler) PetBook(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return map[string]interface{}{"f": apppet.PetSkillBookFailureInput}, nil
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return map[string]interface{}{"f": apppet.PetSkillBookFailureInput}, nil
	}
	skillBookItemID, err := parseInt64Arg(args[1])
	if err != nil {
		return map[string]interface{}{"f": apppet.PetSkillBookFailureInput}, nil
	}

	result, err := h.petService.LearnSkillFromBook(ctx.Context, characterID, petID, skillBookItemID)
	if err != nil {
		var bookErr *apppet.PetSkillBookError
		if errors.As(err, &bookErr) {
			response := map[string]interface{}{
				"f": bookErr.Failure,
			}
			if bookErr.Failure == apppet.PetSkillBookFailureLearn {
				response["rf"] = false
			}
			if bookErr.Remaining >= 0 {
				response["n"] = bookErr.Remaining
			}
			return response, nil
		}
		return rtmp.ErrorToResponse(err), nil
	}

	_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.Pet.ID), result.SlotKey, float64(result.SkillID))
	sendPetPropRefresh(ctx, result.Pet)

	h.logger.Info("Pet learned skill from book",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int64("skill_book_item_id", skillBookItemID),
		zap.Int("skill_id", result.SkillID),
		zap.String("slot", result.SlotKey))

	return map[string]interface{}{
		"f":  1,
		"rf": true,
		"n":  result.RemainingStack,
	}, nil
}


func (h *Handler) PetUpSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return nil, nil
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, nil
	}
	slot, err := parseIntArg(args[1])
	if err != nil {
		return nil, nil
	}
	// Flash PetPanel.upSkill adds selectedTabIndex*5 to the button index
	// (buttons are 1..5), so it sends the actual 1-based property suffix 1..15.
	// The persisted pet properties use the same skill1..skill15 suffixes.
	slot, err = validatePetSkillClientSlot(slot)
	if err != nil {
		h.logger.Warn("Pet skill upgrade received invalid client slot",
			zap.Int64("character_id", characterID),
			zap.Int64("pet_id", petID),
			zap.Int("client_slot", slot),
			zap.Error(err))
		return nil, nil
	}
	result, err := h.petService.UpgradePetSkill(ctx.Context, characterID, petID, slot)
	if err != nil {
		h.logger.Warn("Pet skill upgrade failed",
			zap.Int64("character_id", characterID),
			zap.Int64("pet_id", petID),
			zap.Int("slot", slot),
			zap.Error(err))
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.Pet.ID), result.SlotKey, float64(result.SkillID))
	sendPetPropRefresh(ctx, result.Pet)
	return nil, nil
}

func validatePetSkillClientSlot(slot int) (int, error) {
	if slot < 1 || slot > 15 {
		return 0, fmt.Errorf("pet skill client slot %d is outside 1..15", slot)
	}
	return slot, nil
}
