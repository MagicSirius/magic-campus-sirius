package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	wingHoleMaterialTemplateID = 2907
	wingHoleMaximumSockets = 5
)

// AddWingHole implements the Flash RPC addWingHole(wingSlotID, materialSlotID).
// It follows the confirmed costs: 1, 5, 25, 125, 625 diamond feathers and
// 50,000 silver per socket. The current inventory/currency repositories do
// not expose a shared transaction, so this handler deliberately does not
// consume or charge until that atomic operation is available.
func (h *Handler) AddWingHole(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	wingID, ok := parseFlexibleInt64(args[0])
	if !ok || wingID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	materialID, ok := parseFlexibleInt64(args[1])
	if !ok || materialID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	wing, err := h.itemService.GetItemByID(ctx.Context, characterID, wingID)
	if err != nil || wing == nil || wing.ItemType != domainitem.ItemTypeEquipment {
		return map[string]interface{}{"flag": false}, nil
	}
	tpl := h.itemService.GetEquipmentTemplate(wing.TemplateID)
	if tpl == nil || int(tpl.Kind) != 13 || !wing.IsBound {
		return map[string]interface{}{"flag": false}, nil
	}
	opened := appitem.GetDrilledHoleCount(wing.Properties)
	if opened >= wingHoleMaximumSockets {
		return map[string]interface{}{"flag": false}, nil
	}
	cost, err := appitem.ResolveNextWingHoleCost(opened)
	if err != nil {
		return map[string]interface{}{"flag": false}, nil
	}
	material, err := h.itemService.GetItemByID(ctx.Context, characterID, materialID)
	if err != nil || material == nil || material.TemplateID != wingHoleMaterialTemplateID ||
		material.StackCount < cost.Feathers {
		return map[string]interface{}{"flag": false}, nil
	}
	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil || !charHasMoney(char, cost.Silver) {
		return map[string]interface{}{"flag": false}, nil
	}

	// Fail closed until inventory + currency + wing update can be committed
	// atomically. This prevents partial charges or material loss.
	h.logger.Warn("AddWingHole blocked: atomic wallet/inventory/equipment transaction not yet available",
		zap.Int64("character_id", characterID), zap.Int64("wing_id", wingID),
		zap.Int("socket", cost.NextHole), zap.Int("feathers", cost.Feathers),
		zap.Int64("silver", cost.Silver))
	return map[string]interface{}{"flag": false}, nil
}
