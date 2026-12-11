package activity

import (
	"context"
	"fmt"
	appactivity "mcgame-server/internal/application/activity"
	"time"

	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

// secretTreasureHuntInitialPayload mirrors the three objects required by
// SecretTreasureHuntPanel.onGetData(data, canPlayState, autoPlayState).
func secretTreasureHuntInitialPayload(state *apptreasurehunt.State) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	data := state.ToMap()
	delete(data, "sthHelpRequest")
	delete(data, "sthPenaltyId")
	delete(data, "sthPenaltyExpiresAt")
	delete(data, "sthPendingRoll")
	delete(data, "sthCompletionId")
	delete(data, "sthCompletionReward")
	if secretTreasureHuntEnabled() &&
		!secretTreasureHuntTestModeEnabled() &&
		state.CompletionID != "" &&
		state.CompletionReward != nil {
		data["completion"] = map[string]interface{}{"id": state.CompletionID, "itemId": state.CompletionReward.ItemID, "materialLevel": state.CompletionReward.MaterialLevel}
	}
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
	if !secretTreasureHuntEnabled() &&
		!secretTreasureHuntTestModeEnabled() {
		return nil, fmt.Errorf("A Aventura Secreta está fechada")
	}

	if ctx == nil {
		return nil, fmt.Errorf("secret treasure hunt: invalid context")
	}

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

	// Test mode keeps movement disabled, but the real daily inventory must
	// still be initialized and persisted so players can verify dice purchases.
	state, err := h.treasureHuntSvc.LoadDaily(requestContext, charID, time.Now())
	if err == nil && secretTreasureHuntTestModeEnabled() {
		state = secretTreasureHuntPanelTestState(state)
	}
	if err != nil {
		h.logger.Error("getSecretTreasureHuntData: failed to load state",
			zap.Int64("character_id", charID), zap.Error(err))
		return nil, err
	}

	recoveryOnly := !treasureCompletionGameplayEnabled() &&
		!secretTreasureHuntTestModeEnabled()

	if recoveryOnly &&
		state.PendingRoll == nil &&
		state.CompletionID == "" {
		return nil, fmt.Errorf("A Aventura Secreta está fechada")
	}

	data, canPlay, autoPlay := secretTreasureHuntInitialPayload(state)

	if recoveryOnly {
		canPlay["flag"] = false
		autoPlay["play"] = false
	}
	h.sendActivityCallback(ctx, "onGetData", data, canPlay, autoPlay)
	if treasureCompletionGameplayEnabled() && !secretTreasureHuntTestModeEnabled() {
		h.scheduleSTHPenalty(ctx, charID, state)
	}
	h.logger.Info("getSecretTreasureHuntData: sent Secret Treasure Hunt state",
		zap.Uint32("conn_id", ctx.ConnID), zap.Int64("character_id", charID))
	return nil, nil
}

// SetSTHIfCheck persists the client's normal/special-die auto-buy preference.
func (h *Handler) SetSTHIfCheck(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.treasureHuntSvc == nil {
		return nil, fmt.Errorf("secret treasure hunt: service unavailable")
	}
	_, charID, err := h.characterID(ctx, "setSTHIfCheck")
	if err != nil {
		return nil, err
	}
	if len(args) < 2 {
		return nil, fmt.Errorf("setSTHIfCheck: expected die type and checkbox value")
	}
	dieType, ok := parseIntArg(args[0])
	if !ok || (dieType != 1 && dieType != 2) {
		return nil, fmt.Errorf("setSTHIfCheck: invalid die type")
	}
	enabled, ok := parseSTHCheckboxValue(args[1])
	if !ok {
		return nil, fmt.Errorf("setSTHIfCheck: invalid checkbox value")
	}

	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}
	state, err := h.treasureHuntSvc.SetAutoBuyPreference(requestContext, charID, dieType, enabled)
	if err != nil {
		h.logger.Error("setSTHIfCheck: failed to persist checkbox preference",
			zap.Int64("character_id", charID), zap.Int("die_type", dieType), zap.Error(err))
		return nil, err
	}
	h.sendActivityCallback(ctx, "onSetSecTreaHuntIfCheck", map[string]interface{}{
		"pt": state.Check["pt"],
		"xy": state.Check["xy"],
	})
	return nil, nil
}

func parseSTHCheckboxValue(value interface{}) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case int:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	case int32:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	case int64:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	case float64:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	case string:
		if v == "0" {
			return false, true
		}
		if v == "1" {
			return true, true
		}
	}
	return false, false
}

// BuySecTreaHuntSZ buys normal or special dice. Gold debit, dice balance and
// Diamond EXP are committed together by the PostgreSQL repository.
func (h *Handler) BuySecTreaHuntSZ(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if !treasureCompletionGameplayEnabled() {
		return nil, fmt.Errorf("A Aventura Secreta esta fechada")
	}

	if ctx == nil {
		return nil, fmt.Errorf("secret treasure hunt: invalid context")
	}

	if h.treasureHuntSvc == nil || h.premiumService == nil {
		return nil, fmt.Errorf("secret treasure hunt: purchase services unavailable")
	}
	_, charID, err := h.characterID(ctx, "buySecTreaHuntSZ")
	if err != nil {
		return nil, err
	}
	if len(args) < 2 {
		return nil, fmt.Errorf("buySecTreaHuntSZ: expected die type and quantity")
	}
	dieType, ok := parseIntArg(args[0])
	if !ok || (dieType != 1 && dieType != 2) {
		return nil, fmt.Errorf("buySecTreaHuntSZ: invalid die type")
	}
	quantity, ok := parseIntArg(args[1])
	if !ok || quantity < 1 || quantity > apptreasurehunt.MaxDicePurchases {
		return nil, fmt.Errorf("buySecTreaHuntSZ: invalid quantity")
	}

	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}
	var pmChange *appactivity.PMExpChange
	state, _, err := h.treasureHuntSvc.PurchaseDice(requestContext, charID, dieType, quantity,
		func(txCtx context.Context, characterID int64, goldSpent int64) error {
			change, grantErr := h.premiumService.ChangePMExp(txCtx, characterID, goldSpent)
			if grantErr != nil {
				return grantErr
			}
			if change == nil || change.Delta != goldSpent {
				return fmt.Errorf("secret treasure hunt: Diamond EXP grant mismatch")
			}
			pmChange = change
			return nil
		})
	if err != nil {
		h.logger.Warn("buySecTreaHuntSZ rejected", zap.Int64("character_id", charID), zap.Int("die_type", dieType), zap.Int("quantity", quantity), zap.Error(err))
		return nil, err
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSetSecTreaHuntSZnum", map[string]interface{}{
			"pt": state.PTSZNum, "xy": state.XYSZNum, "all": state.AllSZBuyNum,
			"check": map[string]bool{"pt": state.Check["pt"], "xy": state.Check["xy"]},
		})
		if pmChange != nil {
			_ = ctx.Connection.SendCallback("addOrMinusPmExp", map[string]interface{}{
				"type": 1, "pnt": pmChange.Delta, "pmLevel": pmChange.PMLevel, "nExp": pmChange.PMExp,
			})
			if pmChange.PMLevel != pmChange.PreviousPMLevel {
				_ = ctx.Connection.SendCallback("updateScenePmLevel", map[string]interface{}{
					"cid": charID, "pmLevel": pmChange.PMLevel,
				})
			}
		}
	}
	return nil, nil
}
