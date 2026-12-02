// Open-sourced by BaoLT

// Stub handler core for placeholder RPC registrations.
package stub

import (
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	logger *zap.Logger
}

func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{logger: logger}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	methods := []string{
		"getRepeatSysMsg",
		"getHeadline",
		"closeAuction",
		"fixFlyState",
		"addMail",
		"getMail",
		"auctionSearch",
		"submitAddict",
		"callGm",
		"getLimitTimeShop",
		"product",
		"uc",
		"gtg",
		"ex",
		"gg",
		"getGuildInfo",
		"getGuildList",
		"getDailyOnlineAct",
		"getActivityInfo",
		"onlineReport",
	}

	for _, method := range methods {
		dispatcher.Register(method, h.stubHandler(method))
	}
	dispatcher.Register("inInstanceMap", h.inInstanceMap)
}

// inInstanceMap reports whether the caller is currently inside a private
// dungeon/labyrinth instance. The client uses this to decide whether solo
// world-map teleportation needs an explicit confirmation.
func (h *Handler) inInstanceMap(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return ctx.Connection != nil && ctx.Connection.GetSceneInstanceID() > 0, nil
}

func (h *Handler) stubHandler(_ string) rtmp.HandlerFunc {
	return func(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
		return nil, nil
	}
}
