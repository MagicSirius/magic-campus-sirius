// Open-sourced by BaoLT

// Activity progress handlers cover diary state and ranking views.
package activity

import (
	"time"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) GetCharDiaryData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetCharDiaryData")
	if err != nil {
		return nil, err
	}

	if h.dailyActService == nil {
		h.logger.Warn("GetCharDiaryData: daily act service not wired",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID))
		return map[string]interface{}{"ad": false, "act": int64(0)}, nil
	}

	state, err := h.dailyActService.GetState(ctx.Context, characterID)
	if err != nil {
		h.logger.Error("GetCharDiaryData: failed to load state",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, pkgerrors.ErrSystemError
	}

	return state, nil
}

// GetNineBossRankByClient preserves the legacy three-part response envelope,
// but does not fabricate players when no authoritative ranking provider exists.
func (h *Handler) GetNineBossRankByClient(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetNineBossRankByClient")
	if err != nil {
		return nil, err
	}

	currentTime := int64(0)
	lastLocalTime := int64(0)
	lastCrossTime := int64(0)
	if len(args) >= 1 {
		if value, ok := parseIntArg(args[0]); ok {
			currentTime = int64(value)
		}
	}
	if len(args) >= 2 {
		if value, ok := parseIntArg(args[1]); ok {
			lastLocalTime = int64(value)
		}
	}
	if len(args) >= 3 {
		if value, ok := parseIntArg(args[2]); ok {
			lastCrossTime = int64(value)
		}
	}

	h.logger.Debug("GetNineBossRankByClient: no authoritative ranking provider configured",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int64("current_time", currentTime),
		zap.Int64("last_local_time", lastLocalTime),
		zap.Int64("last_cross_time", lastCrossTime))

	now := time.Now().UnixMilli()
	return []interface{}{
		nil,
		map[string]interface{}{
			"type": 1,
			"time": now,
			"rankObj": map[string]interface{}{},
		},
		map[string]interface{}{
			"type": 2,
			"time": now,
			"rankObj": map[string]interface{}{},
		},
	}, nil
}

// GetGuildWarRank returns an empty ranking until guild-war results can be read
// from an authoritative persisted source. Synthetic guilds are never exposed.
func (h *Handler) GetGuildWarRank(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetGuildWarRank")
	if err != nil {
		return nil, err
	}

	h.logger.Debug("GetGuildWarRank: no authoritative ranking provider configured",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	return map[string]interface{}{}, nil
}
