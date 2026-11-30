// Open-sourced by BaoLT

// Awakening ("Giác Tỉnh") RPC handler. addAwakenPoint / reduceAwakenPoint reply via
// the inline Responder result {awakenPoint, awakenPointUsed, awakenDict} (the client
// routes it to onAddAwakenPoint). awakening(autoBuy) / ensureBuyAwaken() drive the
// probabilistic level-up gacha and reply via the inline Responder onAwakening with one
// of three shapes: {needGold} | {success:true, awakenLevel, awakenPoint, awakenAdd} |
// {success:false, itemNum, awakenAdd}. See internal/application/awaken/gacha.go.
package awaken

import (
	"context"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"

	appawaken "mcgame-server/internal/application/awaken"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type characterLoader interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

type Handler struct {
	service     *appawaken.Service
	logger      *zap.Logger
	itemService rtmputils.StatRefreshService
	characters  characterLoader
}

func NewHandler(service *appawaken.Service, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{service: service, logger: logger}
}

func (h *Handler) SetItemService(service rtmputils.StatRefreshService) {
	h.itemService = service
}

func (h *Handler) SetCharacterService(loader characterLoader) {
	h.characters = loader
}

func (h *Handler) pushLiveStats(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.itemService == nil || h.characters == nil {
		return
	}
	char, err := h.characters.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		h.logger.Warn("awakening: failed to reload character for live stat refresh",
			zap.Int64("char_id", charID), zap.Error(err))
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	d.Register("addAwakenPoint", h.AddPoint)
	d.Register("reduceAwakenPoint", h.ReducePoint)
	d.Register("awakening", h.Awakening)
	d.Register("ensureBuyAwaken", h.EnsureBuyAwaken)
}

func (h *Handler) Awakening(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	autoBuy := boolArg(args, 0)
	data, err := h.service.Awaken(ctx.Context, charID, autoBuy)
	if err != nil {
		h.logger.Warn("awakening failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if succeeded, _ := data["success"].(bool); succeeded {
		h.pushLiveStats(ctx, charID)
	}
	return data, nil
}

func (h *Handler) EnsureBuyAwaken(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	data, err := h.service.EnsureBuyAwaken(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("ensureBuyAwaken failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if succeeded, _ := data["success"].(bool); succeeded {
		h.pushLiveStats(ctx, charID)
	}
	return data, nil
}

func (h *Handler) AddPoint(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	skillID, ok := intArg(args, 0)
	if !ok {
		return nil, nil
	}
	data, err := h.service.AddPoint(ctx.Context, charID, skillID)
	if err != nil {
		h.logger.Warn("addAwakenPoint failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	return data, nil
}

func (h *Handler) ReducePoint(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	skillID, ok := intArg(args, 0)
	if !ok {
		return nil, nil
	}
	data, err := h.service.ReducePoint(ctx.Context, charID, skillID)
	if err != nil {
		h.logger.Warn("reduceAwakenPoint failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	return data, nil
}

func charIDFromCtx(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil || ctx.CharacterID == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func boolArg(args []interface{}, idx int) bool {
	if idx < 0 || idx >= len(args) {
		return false
	}
	switch v := args[idx].(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	case int64:
		return v != 0
	case string:
		return v == "true" || v == "1"
	}
	return false
}

func intArg(args []interface{}, idx int) (int, bool) {
	if idx < 0 || idx >= len(args) {
		return 0, false
	}
	switch v := args[idx].(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}
