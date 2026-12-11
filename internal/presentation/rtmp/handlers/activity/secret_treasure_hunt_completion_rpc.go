package activity

import (
	"context"
	"encoding/hex"
	"fmt"

	"mcgame-server/internal/infrastructure/rtmp"
)

func treasureCompletionGameplayEnabled() bool {
	return secretTreasureHuntGameplayEnabled() &&
		!secretTreasureHuntTestModeEnabled()
}

func parseTreasureCompletionID(args []interface{}) (string, bool) {
	if len(args) != 1 {
		return "", false
	}
	id, ok := args[0].(string)
	if !ok || len(id) != 32 {
		return "", false
	}
	_, err := hex.DecodeString(id)
	return id, err == nil
}

func (h *Handler) ClaimSecretTreasureHuntCompletion(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if !secretTreasureHuntEnabled() ||
		secretTreasureHuntTestModeEnabled() {
		return nil, fmt.Errorf("secret treasure hunt: completion disabled")
	}
	if ctx == nil || h.treasureHuntSvc == nil || h.itemService == nil {
		return nil, fmt.Errorf("secret treasure hunt: completion unavailable")
	}
	_, charID, err := h.characterID(ctx, "claimSecretTreasureHuntCompletion")
	if err != nil {
		return nil, err
	}
	id, ok := parseTreasureCompletionID(args)
	if !ok {
		return nil, fmt.Errorf("secret treasure hunt: invalid completion identity")
	}
	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}
	_, it, err := h.treasureHuntSvc.ClaimCompletionInventory(requestContext, charID, id, h.itemService)
	if err != nil {
		return nil, err
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onAddCharactorSlot", it.ToDTO())
	}
	return map[string]interface{}{"ok": true, "completionId": id}, nil
}
