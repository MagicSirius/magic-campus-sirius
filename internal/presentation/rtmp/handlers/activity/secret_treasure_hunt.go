package activity

import (
	"context"
	"fmt"

	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

// secretTreasureHuntInitialPayload mirrors the three objects required by
// SecretTreasureHuntPanel.onGetData(data, canPlayState, autoPlayState).
func secretTreasureHuntInitialPayload(state *apptreasurehunt.State) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	data := state.ToMap()
	canPlay := map[string]interface{}{
		"flag": state.CanPlay,
		"type": state.PenaltyType,
	}
	autoPlay := map[string]interface{}{
		"play": state.Play,
	}
	return data, canPlay, autoPlay
}

func (h *Handler) GetSecretTreasureHuntData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.treasureHuntSvc == nil {
		return nil, fmt.Errorf("secret treasure hunt: service unavailable")
	}
	_, charID, err := h.characterID(ctx, "getSecretTreasureHuntData")
	if err != nil {
		return nil, err
	}
	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}

	state, err := h.treasureHuntSvc.Load(requestContext, charID)
	if err != nil {
		h.logger.Error("getSecretTreasureHuntData: failed to load state",
			zap.Int64("character_id", charID), zap.Error(err))
		return nil, err
	}
	if err := state.Validate(); err != nil {
		return nil, err
	}
	// Persist the initialized state on first open so subsequent requests always
	// restore the same start position and explicit checkbox defaults.
	if err := h.treasureHuntSvc.Save(requestContext, charID, state); err != nil {
		h.logger.Error("getSecretTreasureHuntData: failed to initialize state",
			zap.Int64("character_id", charID), zap.Error(err))
		return nil, err
	}

	data, canPlay, autoPlay := secretTreasureHuntInitialPayload(state)
	h.sendActivityCallback(ctx, "onGetData", data, canPlay, autoPlay)
	h.logger.Info("getSecretTreasureHuntData: sent Secret Treasure Hunt state",
		zap.Uint32("conn_id", ctx.ConnID), zap.Int64("character_id", charID))
	return nil, nil
}
