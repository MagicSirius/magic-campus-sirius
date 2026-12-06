package activity

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"mcgame-server/internal/infrastructure/rtmp"
)

// GetSecretTreasureHuntData restores the character's board state and sends the
// three callback objects required by SecretTreasureHuntPanel.onGetData.
func (h *Handler) GetSecretTreasureHuntData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	characterID, _, err := h.loadActivityCharacter(ctx, "getSecretTreasureHuntData")
	if err != nil {
		return nil, err
	}
	if h.treasureHuntSvc == nil {
		return nil, fmt.Errorf("secret treasure hunt service unavailable")
	}

	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}
	state, err := h.treasureHuntSvc.Load(requestContext, characterID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("getSecretTreasureHuntData: failed to load character state", zap.Int64("character_id", characterID), zap.Error(err))
		}
		return nil, err
	}

	// The Flash client returns early unless all three callback arguments exist.
	canPlay := map[string]interface{}{
		"flag": state.CanPlay,
		"type": state.PenaltyType,
	}
	autoPlay := map[string]interface{}{
		"play": state.Play,
	}
	h.sendActivityCallback(ctx, "onGetData", state.ToMap(), canPlay, autoPlay)
	return nil, nil
}
