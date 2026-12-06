package activity

import (
    "context"
    "fmt"

    "mcgame-server/internal/infrastructure/rtmp"

    "go.uber.org/zap"
)

type secretTreasureHuntRankingReader interface {
    GetSecretTreasureHuntScoreRank(context.Context) ([]map[string]interface{}, error)
    GetSecretTreasureHuntSpeedRank(context.Context) ([]map[string]interface{}, error)
}

func (h *Handler) secretTreasureHuntRankingContext(ctx *rtmp.RPCContext) context.Context {
    if ctx != nil && ctx.Context != nil {
        return ctx.Context
    }
    return context.Background()
}

// GetSTHScoreRank returns only the latest finalized score leaderboard.
// The callback payload is the array consumed by SecretTreasureHuntPanel.scoreRank.
func (h *Handler) GetSTHScoreRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
    reader, ok := h.statFeatureRepo.(secretTreasureHuntRankingReader)
    if !ok || reader == nil {
        return nil, fmt.Errorf("secret treasure hunt: ranking repository unavailable")
    }
    entries, err := reader.GetSecretTreasureHuntScoreRank(h.secretTreasureHuntRankingContext(ctx))
    if err != nil {
        h.logger.Error("getSTHScoreRank: failed to load finalized ranking",
            zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
        return nil, err
    }
    h.sendActivityCallback(ctx, "onGetSTHScoreRank", entries)
    return nil, nil
}

// GetSTHSpeedRank returns only the latest finalized speed leaderboard.
// The callback payload is the array consumed by SecretTreasureHuntPanel.speedRank.
func (h *Handler) GetSTHSpeedRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
    reader, ok := h.statFeatureRepo.(secretTreasureHuntRankingReader)
    if !ok || reader == nil {
        return nil, fmt.Errorf("secret treasure hunt: ranking repository unavailable")
    }
    entries, err := reader.GetSecretTreasureHuntSpeedRank(h.secretTreasureHuntRankingContext(ctx))
    if err != nil {
        h.logger.Error("getSTHSpeedRank: failed to load finalized ranking",
            zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
        return nil, err
    }
    h.sendActivityCallback(ctx, "onGetSTHSpeedRank", entries)
    return nil, nil
}
