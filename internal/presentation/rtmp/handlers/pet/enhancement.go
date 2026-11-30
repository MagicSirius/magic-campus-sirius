// Open-sourced by BaoLT

package pet

import (
	cryptorand "crypto/rand"
	"math/big"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) PetEat(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 6); err != nil {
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
	costPetID, err := parseInt64Arg(args[1])
	if err != nil {
		return nil, err
	}
	useLuckItem := parseBoolArg(args[2])
	luckNum, err := parseIntArg(args[3])
	if err != nil {
		luckNum = 0
	}
	aptValue, err := parseIntArg(args[4])
	if err != nil {
		return nil, err
	}
	aptType := domainpet.AptitudeType(aptValue)
	passHash, ok := args[5].(string)
	if !ok || passHash == "" {
		h.logger.Warn("PetEat: missing secondary password", zap.Int64("character_id", characterID))
		return map[string]interface{}{"success": false}, nil
	}

	if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
		h.logger.Warn("PetEat: secondary password verification failed", zap.Int64("character_id", characterID), zap.Error(err))
		if notifyErr := rtmputils.NotifySecondaryPasswordFailure(ctx.Connection); notifyErr != nil {
			h.logger.Error("PetEat: failed to notify client about secondary password failure", zap.Error(notifyErr))
		}
		return map[string]interface{}{"success": false}, nil
	}

	p, err := h.petService.PetEat(ctx.Context, characterID, mainPetID, costPetID, useLuckItem, luckNum, aptType)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	// Push the updated pet fields to the active Flash session immediately.
	sendPetAttributeRefresh(ctx, p)

	h.logger.Info("Pet eat completed",
		zap.Int64("character_id", characterID),
		zap.Int64("main_pet_id", mainPetID),
		zap.Int64("cost_pet_id", costPetID))

	if err := rtmputils.CacheSecondaryPassword(ctx.Connection, passHash); err != nil {
		h.logger.Error("PetEat: failed to sync client password", zap.Error(err))
	}

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDTO(),
	}, nil
}

func (h *Handler) EnsurePetEat(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return map[string]interface{}{"success": true}, nil
}

// petStarResult applies the original one-at-a-time pet star progression rules.
func petStarResult(currentStars int, success, protectionActive bool) int {
	if success {
		return currentStars + 1
	}
	if currentStars >= 8 && !protectionActive {
		return 0
	}
	return currentStars
}

// petGrowthPillMultiplier converts the item-template percentage scale
// (13 = 0.13) into the persistent pet growth coefficient. It is keyed by
// the canonical item type/property, not a single hard-coded item ID.
func petGrowthPillMultiplier(itemType, propType int, proplNum float64) (float64, bool) {
	if itemType != 507 || propType != 3 || proplNum <= 0 {
		return 0, false
	}
	return proplNum / 100, true
}

func (h *Handler) PetStar(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 || h.itemService == nil || h.gameDataManager == nil {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil || petID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	starItemID, err := parseInt64Arg(args[1])
	if err != nil || starItemID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var safeItemID int64
	if len(args) >= 3 && args[2] != nil {
		safeItemID, err = parseInt64Arg(args[2])
		if err != nil {
			return nil, pkgerrors.ErrInvalidArgs
		}
	}

	starItem, err := h.itemService.GetItemByID(ctx.Context, characterID, starItemID)
	if err != nil || starItem == nil || starItem.CharacterID != characterID ||
		starItem.SlotType != domainitem.SlotTypeBag || starItem.StackCount < 1 || starItem.TemplateID != 408 {
		return rtmp.ErrorToResponse(pkgerrors.ErrCannotUseItem), nil
	}
	starTemplate := h.gameDataManager.GetItem(starItem.TemplateID)
	if starTemplate == nil {
		return rtmp.ErrorToResponse(pkgerrors.ErrCannotUseItem), nil
	}
	growthMultiplier, isQualityPill := petGrowthPillMultiplier(
		int(starTemplate.Type), int(starTemplate.PropType), starTemplate.ProplNum,
	)
	if !isQualityPill {
		return rtmp.ErrorToResponse(pkgerrors.ErrCannotUseItem), nil
	}

	var safeItem *domainitem.Item
	if safeItemID > 0 {
		safeItem, err = h.itemService.GetItemByID(ctx.Context, characterID, safeItemID)
		if err != nil || safeItem == nil || safeItem.CharacterID != characterID ||
			safeItem.SlotType != domainitem.SlotTypeBag || safeItem.StackCount < 1 || safeItem.TemplateID != 2276 {
			return rtmp.ErrorToResponse(pkgerrors.ErrCannotUseItem), nil
		}
		safeTemplate := h.gameDataManager.GetItem(safeItem.TemplateID)
		if safeTemplate == nil || int(safeTemplate.Type) != 507 ||
			int(safeTemplate.PropType) != 6 || safeTemplate.ProplNum < 1 {
			return rtmp.ErrorToResponse(pkgerrors.ErrCannotUseItem), nil
		}
	}

	p, err := h.petService.GetPetDetail(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	if p.UpgradeNum < 0 || p.UpgradeNum >= domainpet.MaxPetStars {
		return rtmp.ErrorToResponse(pkgerrors.ErrInvalidInput), nil
	}

	// Match the original Flash client's PET_STAR_SUCCESS table. The index is
	// the star level being attempted (current stars + 1).
	successRates := [...]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30, 30, 20}
	nextStar := p.UpgradeNum + 1
	if nextStar >= len(successRates) {
		return rtmp.ErrorToResponse(pkgerrors.ErrInvalidInput), nil
	}
	roll, err := cryptorand.Int(cryptorand.Reader, big.NewInt(100))
	if err != nil {
		return nil, err
	}
	success := int(roll.Int64()) < successRates[nextStar]

	// Nội Đơn Chúc Phúc is only active for attempts to reach +9, +10,
	// +11 or +12. Merely placing it in the slot before that range must not
	// consume a charge or count as a use.
	protectionActive := safeItem != nil && nextStar >= 9 && nextStar <= 12

	previous := *p
	if success {
		// Each use advances exactly one star, never more than one level.
		p.UpgradeNum = petStarResult(p.UpgradeNum, true, protectionActive)
		p.GrowRateAdd += growthMultiplier
		p.RecalculateStats()
	} else {
		// +1 through +8 retain their current stars on failure. Attempts
		// to reach +9 through +12 reset to zero unless a protection
		// charge is active; protection preserves the stars but the
		// attempt still fails and must be repeated.
		p.UpgradeNum = petStarResult(p.UpgradeNum, false, protectionActive)
	}

	if err := h.petService.Save(ctx.Context, p); err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	if err := h.itemService.ConsumeItemByID(ctx.Context, characterID, starItemID); err != nil {
		_ = h.petService.Save(ctx.Context, &previous)
		return rtmp.ErrorToResponse(err), nil
	}
	if protectionActive {
		if err := h.itemService.ConsumeItemByID(ctx.Context, characterID, safeItemID); err != nil {
			_ = h.petService.Save(ctx.Context, &previous)
			_, _ = h.itemService.AddItemWithBind(ctx.Context, characterID, starItem.TemplateID, domainitem.ItemTypeConsumable, 1, starItem.IsBound)
			return rtmp.ErrorToResponse(err), nil
		}
	}

	remaining := func(itemID int64) int {
		if itemID <= 0 {
			return 0
		}
		item, getErr := h.itemService.GetItemByID(ctx.Context, characterID, itemID)
		if getErr != nil || item == nil {
			return 0
		}
		return item.StackCount
	}
	starSafeNum := 0
	if safeItemID > 0 {
		starSafeNum = remaining(safeItemID)
	}

	sendPetAttributeRefresh(ctx, p)
	h.logger.Info("Pet star enhancement completed",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("stars", p.UpgradeNum),
		zap.Bool("success", success),
		zap.Bool("protected", protectionActive))

	return map[string]interface{}{
		"petId":       p.ID,
		"starNum":     p.UpgradeNum,
		"growRateAdd": p.GrowRateAdd,
		"starSlotId":  starItemID,
		"num":         remaining(starItemID),
		"starSafeNum": starSafeNum,
		"flag":        success,
		"success":     true,
		"pet":         p.ToDTO(),
	}, nil
}

func (h *Handler) ContractPet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	templateID, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}

	p, err := h.petService.ContractPet(ctx.Context, characterID, templateID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet contracted",
		zap.Int64("character_id", characterID),
		zap.Int("template_id", templateID),
		zap.Int64("pet_id", p.ID))

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDTO(),
	}, nil
}

func (h *Handler) PetStarClear(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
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

	p, err := h.petService.ClearStars(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	// Push the updated pet fields to the active Flash session immediately.
	sendPetAttributeRefresh(ctx, p)

	h.logger.Info("Pet stars cleared",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID))

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDTO(),
	}, nil
}

func (h *Handler) ToPetFeather(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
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

	materialIDs := []int64{}
	if len(args) >= 2 {
		materialIDs = parseInt64SliceArg(args[1])
	}

	p, err := h.petService.FeatherUpgrade(ctx.Context, characterID, petID, materialIDs)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	// Push the updated pet fields to the active Flash session immediately.
	sendPetAttributeRefresh(ctx, p)

	h.logger.Info("Pet feather upgrade started",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID))

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDetailDTO(),
	}, nil
}

func (h *Handler) ToPetFeatherNextStep(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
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

	p, err := h.petService.FeatherNextStep(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	// Push the updated pet fields to the active Flash session immediately.
	sendPetAttributeRefresh(ctx, p)

	h.logger.Info("Pet feather upgrade completed",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID))

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDetailDTO(),
	}, nil
}

func (h *Handler) ToPetEnvolution(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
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

	p, err := h.petService.EvolvePet(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	// Push the updated pet fields to the active Flash session immediately.
	sendPetAttributeRefresh(ctx, p)

	h.logger.Info("Pet evolved",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("evolution_level", p.EvolutionLv))

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDetailDTO(),
	}, nil
}
