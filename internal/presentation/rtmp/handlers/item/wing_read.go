package item

import (
	"strconv"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

// wingPropertyInt reads numeric properties written by the legacy Flash-compatible
// equipment serializer. Persisted JSONB values may be decoded as several Go types.
func wingPropertyInt(properties map[string]interface{}, key string) int {
	if properties == nil {
		return 0
	}
	switch value := properties[key].(type) {
	case int:
		return value
	case int32:
		return int(value)
	case int64:
		return int(value)
	case float32:
		return int(value)
	case float64:
		return int(value)
	case string:
		parsed, err := strconv.Atoi(value)
		if err == nil {
			return parsed
		}
	}
	return 0
}

// GetFeatherData returns the persisted feather/socket state expected by the
// original Flash panel. It does not mutate equipment or inventory.
func (h *Handler) GetFeatherData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	itemID, ok := parseFlexibleInt64(args[0])
	if !ok || itemID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	wing, err := h.itemService.GetItemByID(ctx.Context, characterID, itemID)
	if err != nil || wing == nil || !wing.IsEquipment() {
		return nil, nil
	}
	template := h.itemService.GetEquipmentTemplate(wing.TemplateID)
	if template == nil || int(template.Kind) != 13 {
		return nil, nil
	}

	color := wingPropertyInt(wing.Properties, "color")
	if color == 0 {
		color = domainitem.EquipmentDisplayColorFromColorCode(wing.ColorCode)
	}
	result := map[string]interface{}{
		"id":      wing.ID,
		"tid":     wing.TemplateID,
		"color":   color,
		"holeNum": wingPropertyInt(wing.Properties, "holeNum"),
		"binded":  boolToWingInt(wing.IsBound),
	}
	for slot := 1; slot <= 10; slot++ {
		key := "t" + strconv.Itoa(slot)
		result[key] = wingPropertyInt(wing.Properties, key)
	}
	return result, nil
}

func boolToWingInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
