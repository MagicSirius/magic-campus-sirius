// Open-sourced by BaoLT

// Explorer medal handlers implement the initEMPanel and levelUpEMedal RPCs.
// initEMPanel returns the full panel state [level, propMap, score, 0].
// levelUpEMedal attempts to advance the player's explorer medal level by one
// tier, checking that the cumulative EMP score meets the next tier's cost
// threshold. On max level or insufficient score an onSystemSay callback is
// emitted instead of a state update.
package activity

import (
	"errors"

	appexplorermedal "mcgame-server/internal/application/explorermedal"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) InitEMPanel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "InitEMPanel")
	if err != nil {
		return nil, err
	}

	if h.explorerMedalSvc == nil {
		h.logger.Warn("InitEMPanel: explorerMedalSvc not configured",
			zap.Uint32("conn_id", ctx.ConnID))
		return []interface{}{0, map[string]interface{}{}, 0, 0}, nil
	}

	reqCtx := ctx.Context
	level, score, err := h.explorerMedalSvc.GetState(reqCtx, characterID)
	if err != nil {
		h.logger.Warn("InitEMPanel: failed to load explorer medal state",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return []interface{}{0, map[string]interface{}{}, 0, 0}, nil
	}

	response := h.explorerMedalSvc.BuildPanelResponse(level, score)

	h.logger.Info("InitEMPanel: returning panel state",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("level", level),
		zap.Int("score", score))

	return response, nil
}

func (h *Handler) refreshExplorerMedalCharacterStats(ctx *rtmp.RPCContext, characterID int64) {
	if h == nil || h.itemService == nil || h.characterRepo == nil {
		if h != nil && h.logger != nil {
			h.logger.Warn("Explorer medal: stat refresh dependencies are not configured",
				zap.Int64("character_id", characterID))
		}
		return
	}

	char, err := h.characterRepo.FindByID(ctx.Context, characterID)
	if err != nil {
		h.logger.Warn("Explorer medal: failed to load character for stat refresh",
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return
	}
	if char == nil {
		h.logger.Warn("Explorer medal: character not found for stat refresh",
			zap.Int64("character_id", characterID))
		return
	}

	// Reuse the same live UPP refresh path used by equipment and other
	// progression systems. This rebuilds the full property payload, including
	// all cumulative explorer medal bonuses, rather than sending only currency.
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
}

func (h *Handler) LevelUpEMedal(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "LevelUpEMedal")
	if err != nil {
		return nil, err
	}

	h.logger.Info("LevelUpEMedal called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	if h.explorerMedalSvc == nil {
		h.logger.Warn("LevelUpEMedal: explorerMedalSvc not configured",
			zap.Uint32("conn_id", ctx.ConnID))
		return nil, nil
	}

	reqCtx := ctx.Context
	result, err := h.explorerMedalSvc.LevelUp(reqCtx, characterID)
	if err != nil {
		if errors.Is(err, appexplorermedal.ErrAtMaxLevel) {
			h.logger.Info("LevelUpEMedal: already at max level",
				zap.Uint32("conn_id", ctx.ConnID),
				zap.Int64("character_id", characterID))
			h.sendActivityCallback(ctx, "onSystemSay", "Đã đạt Huy Chương cao cấp nhất")
			return nil, nil
		}
		if errors.Is(err, appexplorermedal.ErrInsufficientScore) {
			h.logger.Info("LevelUpEMedal: insufficient EMP score",
				zap.Uint32("conn_id", ctx.ConnID),
				zap.Int64("character_id", characterID))
			h.sendActivityCallback(ctx, "onSystemSay", "Không đủ điểm để nâng cấp Huy Chương")
			return nil, nil
		}
		h.logger.Error("LevelUpEMedal: level up failed",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, nil
	}

	panelResponse := []interface{}{result.Level, result.PropMap, result.Score, 0}
	h.sendActivityCallback(ctx, "updateEMPanel", panelResponse)
	h.refreshExplorerMedalCharacterStats(ctx, characterID)

	h.logger.Info("LevelUpEMedal: level up successful",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("new_level", result.Level),
		zap.Int("score", result.Score))

	return nil, nil
}


// LevelUpEMedalByGold mirrors the Flash client: type 0 costs 50 unbound gold;
// type 1 costs 500 unbound gold. The session character is authoritative.
func (h *Handler) LevelUpEMedalByGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "LevelUpEMedalByGold")
	if err != nil {
		return nil, err
	}
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	mode, ok := parseIntArg(args[1])
	if !ok || (mode != 0 && mode != 1) {
		return nil, pkgerrors.ErrInvalidInput
	}
	if h.explorerMedalSvc == nil || h.characterRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}

	cost := int64(50)
	if mode == 1 {
		cost = 500
	}

	// Serialize requests handled by this process so double-clicks cannot charge
	// twice for the same medal tier.
	h.explorerMedalMu.Lock()
	defer h.explorerMedalMu.Unlock()

	level, score, err := h.explorerMedalSvc.GetState(ctx.Context, characterID)
	if err != nil {
		return nil, err
	}
	if level >= appexplorermedal.MaxMedalLevel {
		_ = ctx.Connection.SendCallback("onSystemSay", "Você já atingiu o nível máximo da Medalha de Exploração.")
		return nil, nil
	}

	char, err := h.characterRepo.FindByID(ctx.Context, characterID)
	if err != nil {
		return nil, err
	}
	if char == nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	if char.Gold < cost {
		_ = ctx.Connection.SendCallback("onSystemSay", "Ouro insuficiente para evoluir a Medalha de Exploração.")
		return nil, nil
	}

	char.Gold -= cost
	if err := h.characterRepo.Update(ctx.Context, char); err != nil {
		char.Gold += cost
		return nil, err
	}

	result, err := h.explorerMedalSvc.LevelUpByGold(ctx.Context, characterID)
	if err != nil {
		// Best-effort refund if the feature-state write failed after the gold
		// debit. The original error is preserved for logging and the caller.
		char.Gold += cost
		if refundErr := h.characterRepo.Update(ctx.Context, char); refundErr != nil {
			h.logger.Error("LevelUpEMedalByGold: refund failed",
				zap.Int64("character_id", characterID),
				zap.Int64("gold_refund", cost),
				zap.Error(refundErr))
		}
		if errors.Is(err, appexplorermedal.ErrAtMaxLevel) {
			_ = ctx.Connection.SendCallback("onSystemSay", "Você já atingiu o nível máximo da Medalha de Exploração.")
			return nil, nil
		}
		return nil, err
	}

	_ = ctx.Connection.SendCallback("updateEMPanel", []interface{}{result.Level, result.PropMap, result.Score, 0})
	h.refreshExplorerMedalCharacterStats(ctx, characterID)
	h.logger.Info("LevelUpEMedalByGold: level up successful",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("mode", mode),
		zap.Int64("gold_spent", cost),
		zap.Int("new_level", result.Level),
		zap.Int("score", score))
	return nil, nil
}
