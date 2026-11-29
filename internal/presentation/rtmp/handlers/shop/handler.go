// Open-sourced by BaoLT

// Shop handler core: dependency wiring and registration.
package shop

import (
	appactivity "mcgame-server/internal/application/activity"
	appquest "mcgame-server/internal/application/quest"
	appshop "mcgame-server/internal/application/shop"
	domainauth "mcgame-server/internal/domain/auth"
	"mcgame-server/internal/infrastructure/rtmp"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"

	"go.uber.org/zap"
)

type Handler struct {
	logger       *zap.Logger
	shopService  appshop.ShopService
	questService *appquest.Service
	questNotify  *questhandler.QuestNotifyHelper
	accountRepo  domainauth.AccountRepository
	premiumService *appactivity.PremiumService
}

func NewHandler(logger *zap.Logger, shopService appshop.ShopService) *Handler {
	return &Handler{
		logger:      logger,
		shopService: shopService,
	}
}

func (h *Handler) SetQuestService(qs *appquest.Service) {
	h.questService = qs
}

func (h *Handler) SetQuestNotifyHelper(qnh *questhandler.QuestNotifyHelper) {
	h.questNotify = qnh
}

func (h *Handler) SetAccountRepository(accountRepo domainauth.AccountRepository) {
	h.accountRepo = accountRepo
}

func (h *Handler) SetPremiumService(service *appactivity.PremiumService) {
	h.premiumService = service
}

func (h *Handler) pushPMExperience(ctx *rtmp.RPCContext, characterID int64) {
	if h == nil || h.premiumService == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	state, err := h.premiumService.GetPMState(ctx.Context, characterID)
	if err != nil || state == nil {
		h.logger.Warn("Failed to refresh VIP experience after gold spending", zap.Int64("character_id", characterID), zap.Error(err))
		return
	}
	_ = ctx.Connection.SendCallback("addOrMinusPmExp", map[string]interface{}{
		"pmLevel": state.PMLevel,
		"nExp":    state.PMExp,
	})
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getShopConfig", h.GetShopConfig)
	dispatcher.Register("getVipShopConfig", h.GetVipShopConfig)
	dispatcher.Register("getVipShopCharConfig", h.GetVipShopCharConfig)
	dispatcher.Register("getLimitShopConfig", h.GetLimitShopConfig)
	dispatcher.Register("getRemainShopConfig", h.GetRemainShopConfig)
	dispatcher.Register("buyAmountItemClient", h.BuyAmountItemClient)
	dispatcher.Register("buyItemClient", h.BuyItemClient)
	dispatcher.Register("buyVipShopItem", h.BuyVipShopItem)
	dispatcher.Register("buySystemItemClient", h.BuySystemItemClient)
	dispatcher.Register("sellItem", h.SellItem)
	dispatcher.Register("exchangeItem", h.ExchangeItem)
	dispatcher.Register("repairAll", h.RepairAll)
	dispatcher.Register("shopClosePanel", h.ShopClosePanel)
	dispatcher.Register("unlockMoney", h.UnlockMoney)
	dispatcher.Register("updateLimit", h.UpdateLimit)
	dispatcher.Register("getShopAwardStr", h.GetShopAwardStr)
	dispatcher.Register("changeMoneyType", h.ChangeMoneyType)
	dispatcher.Register("buySystemItemMulti", h.BuySystemItemMulti)
	dispatcher.Register("openShopDirect", h.OpenShopDirect)
}

func (h *Handler) checkQuestUpdates(ctx *rtmp.RPCContext, characterID int64) {
	if h.questNotify != nil {
		h.questNotify.PushQuestProgress(ctx, characterID)
	}
}
