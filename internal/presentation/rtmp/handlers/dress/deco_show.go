package dress

import (
	appdress "mcgame-server/internal/application/dress"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) EquipDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.changeDecoShow(ctx, args, "equip")
}

func (h *Handler) EquipOffDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.changeDecoShow(ctx, args, "unequip")
}

func (h *Handler) HideDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.changeDecoShow(ctx, args, "hide")
}

func (h *Handler) ShowDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.changeDecoShow(ctx, args, "show")
}

func (h *Handler) changeDecoShow(
	ctx *rtmp.RPCContext,
	args []interface{},
	action string,
) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || h.decoHoleService == nil {
		return nil, nil
	}

	var id, position int64

	if action == "equip" || action == "unequip" {
		if len(args) < 2 {
			return nil, nil
		}

		id, ok = toInt64(args[0])
		if !ok || id <= 0 || id > 2147483647 {
			return nil, nil
		}

		position, ok = toInt64(args[1])
	} else {
		if len(args) < 1 {
			return nil, nil
		}

		position, ok = toInt64(args[0])
	}

	if !ok || position < 1 || position > 4 {
		return nil, nil
	}

	state, err := h.decoHoleService.ChangeDecoShow(
		ctx.Context, charID, int(id), int(position), action,
	)

	if err != nil {
		return h.handleServiceError(action, charID, err)
	}

	h.refreshCharacterBonuses(ctx, charID)

	h.pushDecoInfo(ctx, charID, state)
	h.pushDecoVisual(ctx, charID, int(position), state)
	return appdress.DecoHoleStateToWire(charID, state), nil

}

func (h *Handler) UpdateActiveDecoShow(
	ctx *rtmp.RPCContext,
	args []interface{},
) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || h.decoHoleService == nil {
		return nil, nil
	}

	state, err := h.decoHoleService.RefreshDecoShows(
		ctx.Context, charID,
	)

	if err != nil {
		return h.handleServiceError(
			"updateActiveDecoShow", charID, err,
		)
	}

	h.refreshCharacterBonuses(ctx, charID)

	h.pushDecoInfo(ctx, charID, state)
	for position := 1; position <= 4; position++ {
		h.pushDecoVisual(ctx, charID, position, state)
	}
	return appdress.DecoHoleStateToWire(charID, state), nil

}

func (h *Handler) ActiveDecoShow(
	ctx *rtmp.RPCContext,
	args []interface{},
) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || h.decoHoleService == nil || len(args) < 2 {
		return nil, nil
	}

	id, ok := toInt64(args[0])
	if !ok || id <= 0 || id > 2147483647 {
		return nil, nil
	}

	position, ok := toInt64(args[1])
	if !ok || position < 1 || position > 4 {
		return nil, nil
	}

	if ctx.Connection == nil {
		return nil, nil
	}

	if err := rtmputils.RequireSecondaryPasswordVerified(
		ctx.Connection,
	); err != nil {
		_ = ctx.Connection.SendCallback(
			"a",
			"Desbloqueie a Senha de Segurança antes de gastar Ouro.",
		)
		return nil, nil
	}

	result, err := h.decoHoleService.ActivateDecoShow(
		ctx.Context, charID, int(id), int(position),
	)

	if err != nil {
		return h.handleServiceError(
			"activeDecoShow", charID, err,
		)
	}

	if result.SpentGold > 0 {
		_ = ctx.Connection.SendCallback(
			"onAddMoney",
			float64(charID),
			"gold",
			float64(-result.SpentGold),
			float64(result.GoldAfter),
		)
	}

	if result.SpentGold > 0 {
		h.refreshCharacterBonuses(ctx, charID)
	}

	if result.SpentGold > 0 && result.VIPPayload != nil {
		_ = ctx.Connection.SendCallback(
			"addOrMinusPmExp", result.VIPPayload,
		)
	}

	h.pushDecoInfo(ctx, charID, result.State)
	return appdress.DecoHoleStateToWire(charID, result.State), nil

}

func (h *Handler) ChangeShowLvl(
	ctx *rtmp.RPCContext,
	args []interface{},
) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || h.decoHoleService == nil || len(args) < 2 {
		return nil, nil
	}

	level, ok := toInt64(args[0])
	if !ok || level < 1 || level > 3 {
		return nil, nil
	}

	position, ok := toInt64(args[1])
	if !ok || position < 1 || position > 4 {
		return nil, nil
	}

	state, err := h.decoHoleService.ChangeShowLevel(
		ctx.Context, charID, int(level), int(position),
	)

	if err != nil {
		return h.handleServiceError("changeShowLvl", charID, err)
	}

	h.pushDecoInfo(ctx, charID, state)
	h.pushDecoVisual(ctx, charID, int(position), state)
	return appdress.DecoHoleStateToWire(charID, state), nil

}

func (h *Handler) InitDecoratePanel(
	ctx *rtmp.RPCContext,
	args []interface{},
) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || h.decoHoleService == nil {
		return nil, nil
	}

	state, err := h.decoHoleService.RefreshDecoShows(
		ctx.Context, charID,
	)
	if err != nil {
		return h.handleServiceError(
			"initDecoratePanel", charID, err,
		)
	}

	wire := appdress.DecoHoleStateToWire(charID, state)
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback(
			"onInitDecoratePanel", wire,
		)
	}
	return wire, nil

}

func (h *Handler) pushDecoVisual(
	ctx *rtmp.RPCContext,
	charID int64,
	position int,
	state *appdress.DecoHoleState,
) {
	if ctx == nil || ctx.Connection == nil || state == nil {
		return
	}

	if position < 1 || position > 4 {
		return
	}

	hole := state.Positions[position]
	if hole == nil {
		return
	}

	names := []string{"", "Head", "Light", "Foot", "Bottom"}
	suffix := "Off"

	if hole.Did > 0 && hole.IsShow != 0 {
		suffix = "On"
	}

	payload := map[string]interface{}{
		"cid": float64(charID),
		"decoInfo": map[string]interface{}{
			string(rune('0' + position)): map[string]interface{}{
				"did":     float64(hole.Did),
				"showLvl": float64(hole.ShowLvl),
				"isShow":  float64(hole.IsShow),
			},
		},
	}

	method := "onDeco" + names[position] + suffix

	_ = ctx.Connection.SendCallback(method, payload)

	if h.sceneManager != nil {
		roomID, _ := ctx.Connection.GetSceneInfo()
		if roomID != 0 {
			h.sceneManager.BroadcastToConnectionScene(
				ctx.Connection,
				ctx.Connection.GetChannelID(),
				roomID,
				ctx.ConnID,
				method,
				payload,
			)
		}
	}
}

func (h *Handler) pushDecoInfo(
	ctx *rtmp.RPCContext,
	charID int64,
	state *appdress.DecoHoleState,
) {
	if ctx == nil || ctx.Connection == nil || state == nil {
		return
	}

	_ = ctx.Connection.SendCallback(
		"onUpdateDecoInfo",
		appdress.DecoHoleStateToWire(charID, state),
	)
}
