package item

import (
	cryptorand "crypto/rand"
	"math/big"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	wingStarMaterialTemplateID = appitem.WingStarMaterialTemplateID
	wingStarMaxLevel = appitem.WingStarMaximumLevel
	wingStarMaterialsPerAttempt = appitem.WingStarMaterialsPerAttempt
)

func secureWingStarRoll() (int, error) {
	n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(100))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}

// AddWingStar implements the Flash client's addWingStar RPC.
// The official guide requires five Lông Vũ Thăng Tinh per attempt.
// Args: client material-count field (must be 5), wing instance ID,
// feather stack instance ID, and optional target star level (0 = one attempt).
func (h *Handler) AddWingStar(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 3 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	materialCount, ok := parseFlexibleInt64(args[0])
	if !ok || materialCount != wingStarMaterialsPerAttempt {
		return nil, pkgerrors.ErrInvalidArgs
	}
	wingID, ok := parseFlexibleInt64(args[1])
	if !ok || wingID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	materialID, ok := parseFlexibleInt64(args[2])
	if !ok || materialID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	targetLevel := int64(0)
	if len(args) > 3 {
		targetLevel, ok = parseFlexibleInt64(args[3])
		if !ok || targetLevel < 0 || targetLevel > wingStarMaxLevel {
			return nil, pkgerrors.ErrInvalidArgs
		}
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	wing, err := h.itemService.GetItemByID(ctx.Context, characterID, wingID)
	if err != nil || wing == nil || wing.ItemType != domainitem.ItemTypeEquipment {
		return nil, nil
	}
	wingTemplate := h.itemService.GetEquipmentTemplate(wing.TemplateID)
	if wingTemplate == nil || int(wingTemplate.Kind) != 13 {
		return nil, nil
	}
	material, err := h.itemService.GetItemByID(ctx.Context, characterID, materialID)
	if err != nil || material == nil || material.TemplateID != wingStarMaterialTemplateID {
		return nil, nil
	}
	if wing.StarLevel < 0 || wing.StarLevel >= wingStarMaxLevel {
		return nil, nil
	}

	attemptLimit := 1
	if targetLevel > 0 {
		if targetLevel <= int64(wing.StarLevel) {
			return map[string]interface{}{
				"equSlotId": float64(wingID), "itemSlotId": float64(materialID),
				"num": float64(material.StackCount), "upgradeNum": wing.StarLevel, "flag": false,
			}, nil
		}
		// Auto-upgrade continues until the requested level is reached or
		// the selected material stack can no longer fund an attempt.
		attemptLimit = material.StackCount / wingStarMaterialsPerAttempt
		if attemptLimit > 100 {
			attemptLimit = 100
		}
	}

	currentLevel := wing.StarLevel
	remaining := material.StackCount
	lastSuccess := false
	materialDeleted := false
	var lastMaterial *domainitem.Item
	var updatedWing *domainitem.Item

	for attempt := 0; attempt < attemptLimit && currentLevel < wingStarMaxLevel; attempt++ {
		if targetLevel > 0 && int64(currentLevel) >= targetLevel {
			break
		}
		if remaining < wingStarMaterialsPerAttempt {
			break
		}
		roll, rollErr := secureWingStarRoll()
		if rollErr != nil {
			h.logger.Error("AddWingStar: secure random roll failed", zap.Error(rollErr))
			return nil, pkgerrors.ErrSystemError
		}
		outcome, resolveErr := appitem.ResolveWingStarAttempt(currentLevel, roll)
		if resolveErr != nil {
			return nil, pkgerrors.ErrInvalidInput
		}
		lastSuccess = outcome.Success

		result, upgradeErr := h.itemService.UpgradeWingStar(
			ctx.Context, characterID, wingID, materialID,
			wingStarMaterialsPerAttempt, outcome.NextLevel,
		)
		if upgradeErr != nil {
			h.logger.Error("AddWingStar: atomic upgrade failed",
				zap.Int64("character_id", characterID), zap.Int64("wing_id", wingID),
				zap.Int64("material_id", materialID), zap.Error(upgradeErr))
			if attempt == 0 {
				return rtmp.ErrorToResponse(upgradeErr), nil
			}
			break
		}
		updatedWing = result.Equipment
		lastMaterial = result.Material
		materialDeleted = result.MaterialDeleted
		if materialDeleted {
			remaining = 0
		} else {
			remaining = result.Material.StackCount
		}
		currentLevel = outcome.NextLevel
		if targetLevel == 0 || materialDeleted || remaining < wingStarMaterialsPerAttempt {
			break
		}
	}

	if updatedWing == nil {
		return map[string]interface{}{
			"equSlotId": float64(wingID), "itemSlotId": float64(materialID),
			"num": float64(remaining), "upgradeNum": currentLevel, "flag": false,
		}, nil
	}
	if materialDeleted {
		_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(lastMaterial.ID), float64(lastMaterial.CalculateSID()))
	} else if lastMaterial != nil {
		_ = ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(lastMaterial))
	}
	_ = ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(updatedWing))
	h.refreshEquippedItemStats(ctx, characterID, updatedWing)

	return map[string]interface{}{
		"equSlotId": float64(wingID),
		"itemSlotId": float64(materialID),
		"num": float64(remaining),
		"upgradeNum": currentLevel,
		"flag": lastSuccess,
	}, nil
}
