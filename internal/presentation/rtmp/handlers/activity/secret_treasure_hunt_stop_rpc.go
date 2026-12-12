package activity

import (
	"context"
	"fmt"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) AfterSTHPlayerStop(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if !secretTreasureHuntEnabled() || secretTreasureHuntTestModeEnabled() {
		return nil, fmt.Errorf("secret treasure hunt: movement disabled")
	}
	if ctx == nil || h.treasureHuntSvc == nil || len(args) != 0 {
		return nil, fmt.Errorf("secret treasure hunt: invalid stop request")
	}
	_, charID, err := h.characterID(ctx, "afterSTHPlayerStop")
	if err != nil {
		return nil, err
	}
	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}
	state, result, err := h.treasureHuntSvc.ResolveStopCallbackAtomic(requestContext, charID, h.itemService, h.characterRepo)
	if err != nil {
		return nil, err
	}

	if result.Event == 0 && state != nil &&
		state.PendingRoll == nil {

		data, canPlay, autoPlay :=
			secretTreasureHuntInitialPayload(state)

		h.sendActivityCallback(
			ctx, "onGetData", data, canPlay, autoPlay,
		)

		if state.PenaltyType != 0 {
			h.scheduleSTHPenalty(ctx, charID, state)
		}

		return nil, nil
	}

	if result.Encounter {
		return nil, h.startTreasureHuntEncounter(
			ctx, requestContext, charID, state, result.Event,
		)
	}

	if result.Granted != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onAddCharactorSlot", result.Granted.ToDTO())
	}
	if result.Character != nil && ctx.Connection != nil {
		if result.Event == 10 {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": result.Character.MoneyBind})
		} else if result.Event == 12 {
			utils.SendExpAndLevelUpCallbacks(ctx.Connection, result.Character, int64(result.Value), result.LeveledUp)
		}
	}
	if result.Event == 6 {
		data, canPlay, autoPlay := secretTreasureHuntInitialPayload(state)
		h.sendActivityCallback(ctx, "onGetData", data, canPlay, autoPlay)
		return nil, nil
	}
	if result.Event >= 14 && result.Event <= 17 {
		h.sendActivityCallback(ctx, "onSetSecTreaHuntCanPlay", false, result.Event)
		h.scheduleSTHPenalty(ctx, charID, state)
	} else if result.Event != 0 {
		h.sendActivityCallback(ctx, "onSetSecTreaHuntPlayStop", result.Event, result.Value)
	}
	return nil, nil
}
