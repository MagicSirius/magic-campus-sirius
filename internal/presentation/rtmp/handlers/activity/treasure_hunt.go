package activity

import (
	"context"
	"fmt"

	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

// GetSecretTreasureHuntData is called by the Flash panel without a responder.
// The client expects onGetData(data, canPlayState, autoPlayState) as a callback.
func (h *Handler) GetSecretTreasureHuntData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "getSecretTreasureHuntData")
	if err != nil {
		return nil, err
	}
	if h.treasureHuntSvc == nil {
		return nil, fmt.Errorf("secret treasure hunt service is not configured")
	}

	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}
	state, err := h.treasureHuntSvc.Load(requestContext, characterID)
	if err != nil {
		h.logger.Error("getSecretTreasureHuntData: failed to load state",
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, fmt.Errorf("load secret treasure hunt state: %w", err)
	}

	data, canPlayState, autoPlayState := secretTreasureHuntLoadPayload(state)
	h.sendActivityCallback(ctx, "onGetData", data, canPlayState, autoPlayState)
	h.logger.Info("getSecretTreasureHuntData: sent Flash panel state",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("position", state.AtGridNum),
		zap.Int("normal_dice", state.PTSZNum),
		zap.Int("special_dice", state.XYSZNum))
	return nil, nil
}

func secretTreasureHuntLoadPayload(state *apptreasurehunt.State) (
	map[string]interface{},
	map[string]interface{},
	map[string]interface{},
) {
	if state == nil {
		state = apptreasurehunt.NewState()
	}
	data := state.ToMap()
	canPlayState := map[string]interface{}{
		"flag": state.CanPlay,
		"type": state.PenaltyType,
	}
	autoPlayState := map[string]interface{}{
		"play": state.Play,
	}
	return data, canPlayState, autoPlayState
}
