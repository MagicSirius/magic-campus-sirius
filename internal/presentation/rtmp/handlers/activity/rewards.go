// Open-sourced by BaoLT

// Activity reward handlers cover online gifts and special reward distribution.
package activity

import (
	"context"
	"strconv"
	"time"

	"mcgame-server/internal/gamedata/models"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) getRewardState(charID int64) *PlayerRewardState {
	today := time.Now().In(models.GameTimezone).Format("2006-01-02")

	value, ok := h.rewardStates.Load(charID)
	if !ok {
		state := &PlayerRewardState{
			StepIndex:     0,
			StartTime:     time.Now(),
			IsClaimedDate: today,
		}
		h.rewardStates.Store(charID, state)
		return state
	}

	state := value.(*PlayerRewardState)
	if state.IsClaimedDate != today {
		state.StepIndex = 0
		state.StartTime = time.Now()
		state.IsClaimedDate = today
		h.rewardStates.Store(charID, state)
	}

	return state
}

func onlineRewardRequiredSeconds(step int) int64 {
	var total int64
	for i := 0; i <= step && i < len(onlineRewardSteps); i++ {
		total += int64(onlineRewardSteps[i].Duration)
	}
	return total
}

func (h *Handler) SendNextOnlineReward(conn *rtmp.Connection, charID int64) {
	h.rewardMu.Lock()
	defer h.rewardMu.Unlock()
	if h.sendSpecialGiftOnLogin(conn, charID) {
		return
	}
	h.sendNextOnlineRewardLocked(conn, charID)
}

// Special gifts take precedence over the normal online gift in the legacy UI.
type specialGiftOffer struct {
	characterID int64
	campaignID int64
	expiresAt time.Time
}

func (h *Handler) sendSpecialGiftOnLogin(conn *rtmp.Connection, charID int64) bool {
	if h.specialGiftRepo == nil { return false }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	campaigns, err := h.specialGiftRepo.Active(ctx, charID)
	if err != nil || len(campaigns) != 1 { return false }
	c := campaigns[0]
	reward := map[string]interface{}{
		"plan": map[string]interface{}{"ti": 29, "ii": c.ItemID, "n": c.Quantity, "b": 1},
		"sp": true, "warnType": 196,
	}
	h.specialGiftOffers.Store(conn, specialGiftOffer{charID, c.ID, c.ExpiresAt})
	if err := conn.SendCallback("onStartNewGift", 0, reward); err != nil {
		h.specialGiftOffers.Delete(conn)
		h.logger.Warn("special gift notification failed", zap.Error(err))
		return false
	}
	return true
}

func (h *Handler) sendNextOnlineRewardLocked(conn *rtmp.Connection, charID int64) {
	if h.dailyActService == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	step, err := h.dailyActService.OnlineGiftStep(ctx, charID)
	if err != nil || step < 0 || step >= len(onlineRewardSteps) { return }
	config := onlineRewardSteps[step]
	elapsed, err := h.dailyActService.GetTodayOnlineSeconds(ctx, charID)
	if err != nil {
		h.logger.Warn("online gift time unavailable", zap.Error(err))
		return
	}
	waitDurationSeconds := int(onlineRewardRequiredSeconds(step) - elapsed)
	if waitDurationSeconds < 0 {
		waitDurationSeconds = 0
	}

	boundValue := 0
	if config.IsBound {
		boundValue = 1
	}

	rewardItem := map[string]interface{}{
		"plan": map[string]interface{}{
			"ti": 29,
			"ii": config.ItemID,
			"n":  config.Quantity,
			"b":  boundValue,
		},
		"sp":       false,
		"warnType": 196,
	}

	if err := conn.SendCallback("onStartNewGift", waitDurationSeconds*1000, rewardItem); err != nil {
		h.logger.Error("SendNextOnlineReward: failed", zap.Error(err))
	}
}

func (h *Handler) AdminDistributeSPGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	// Do not advertise a gift that cannot be securely redeemed.
	return nil, pkgerrors.ErrSystemError
}

func (h *Handler) GetTodayOnlineTime(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetTodayOnlineTime")
	if err != nil {
		return nil, err
	}

	minutes := int64(0)
	if h.dailyActService != nil {
		seconds, err := h.dailyActService.GetTodayOnlineSeconds(ctx.Context, characterID)
		if err != nil {
			h.logger.Warn("GetTodayOnlineTime: failed to load state, returning zero",
				zap.Int64("character_id", characterID),
				zap.Error(err))
		} else {
			minutes = seconds / 60
		}
	}

	return map[string]interface{}{
		"t": minutes,
		"f": int64(0),
	}, nil
}

func (h *Handler) TakeNewGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("TakeNewGift called", zap.String("charID", ctx.CharacterID))

	_, characterID, err := h.characterID(ctx, "TakeNewGift")
	if err != nil {
		return nil, err
	}

	h.rewardMu.Lock()
	defer h.rewardMu.Unlock()

	if h.dailyActService == nil { return nil, pkgerrors.ErrSystemError }
	step, err := h.dailyActService.OnlineGiftStep(ctx.Context, characterID)
	if err != nil { return nil, err }
	if step < 0 || step >= len(onlineRewardSteps) {
		h.logger.Warn("TakeNewGift: no more rewards available")
		return nil, nil
	}

	config := onlineRewardSteps[step]
	if h.dailyActService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	elapsed, err := h.dailyActService.GetTodayOnlineSeconds(ctx.Context, characterID)
	if err != nil {
		return nil, err
	}
	required := onlineRewardRequiredSeconds(step)
	if elapsed < required {
		h.logger.Warn("TakeNewGift: time not reached",
			zap.Int64("needed", required),
			zap.Int64("elapsed", elapsed))
		h.sendNextOnlineRewardLocked(ctx.Connection, characterID)
		return nil, nil
	}

	rollback, reserved, err := h.dailyActService.ReserveOnlineGift(ctx.Context, characterID, step, required)
	if err != nil { return nil, err }
	if !reserved { return nil, nil }
	addedItem, addErr := h.itemService.AddItemWithBind(ctx.Context, characterID, config.ItemID, domainitem.ItemTypeConsumable, config.Quantity, true)
	if addErr != nil {
		h.logger.Error("TakeNewGift: AddItem failed", zap.Error(addErr))
		if err := rollback(); err != nil { h.logger.Error("online gift rollback failed", zap.Int64("character_id", characterID), zap.Int("step", step), zap.Error(err)) }
		return nil, nil
	}

	_ = ctx.Connection.SendCallback("onAddItem", addedItem)
	_ = ctx.Connection.SendCallback("onAddCharactorSlot", addedItem)
	_ = ctx.Connection.SendCallback("onBlueMsg", "Recompensa por tempo online resgatada com sucesso!")
	rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)

	h.sendNextOnlineRewardLocked(ctx.Connection, characterID)

	return nil, nil
}

func (h *Handler) TakeSPGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "TakeSPGift")
	if err != nil { return nil, err }
	if h.specialGiftRepo == nil || h.itemService == nil { return nil, pkgerrors.ErrSystemError }
	h.rewardMu.Lock()
	defer h.rewardMu.Unlock()
	value, ok := h.specialGiftOffers.LoadAndDelete(ctx.Connection)
	if !ok {
		_ = ctx.Connection.SendCallback("onRedMsg", "Nenhum presente especial anunciado.")
		return nil, nil
	}
	offer := value.(specialGiftOffer)
	if offer.characterID != characterID || !time.Now().Before(offer.expiresAt) {
		_ = ctx.Connection.SendCallback("onRedMsg", "O presente especial expirou.")
		h.sendNextOnlineRewardLocked(ctx.Connection, characterID)
		return nil, nil
	}
	campaign, err := h.specialGiftRepo.Reserve(ctx.Context, offer.campaignID, characterID)
	if err != nil { return nil, err }
	addedItem, err := h.itemService.AddItemWithBind(ctx.Context, characterID, campaign.ItemID, domainitem.ItemTypeConsumable, campaign.Quantity, true)
	if err != nil {
		h.logger.Error("special gift delivery pending reconciliation", zap.Int64("campaign_id", campaign.ID), zap.Int64("character_id", characterID), zap.Error(err))
		_ = ctx.Connection.SendCallback("onRedMsg", "Não foi possível entregar o presente. Contate a equipe.")
		return nil, nil
	}
	markCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ok, err := h.specialGiftRepo.MarkDelivered(markCtx, campaign.ID, characterID)
	if err != nil || !ok {
		h.logger.Error("special gift delivery confirmation pending", zap.Int64("campaign_id", campaign.ID), zap.Int64("character_id", characterID), zap.Error(err))
	}
	_ = ctx.Connection.SendCallback("onAddItem", addedItem)
	_ = ctx.Connection.SendCallback("onAddCharactorSlot", addedItem)
	_ = ctx.Connection.SendCallback("onBlueMsg", "Presente especial resgatado com sucesso!")
	rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)
	h.sendNextOnlineRewardLocked(ctx.Connection, characterID)
	return nil, nil
}

// RunSpecialGiftNotifications checks connected characters periodically.
// A successful notification is remembered for the lifetime of the connection.
func (h *Handler) RunSpecialGiftNotifications(ctx context.Context, server *rtmp.Server) {
	if h.specialGiftRepo == nil || server == nil { return }
	type notice struct { conn uint32; campaign int64 }
	sent := make(map[int64]notice)
	ticker := time.NewTicker(30*time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done(): return
		case <-ticker.C:
			seen := make(map[int64]bool)
			for _, session := range server.GetOnlineSessionSnapshots() {
				if ctx.Err() != nil { return }
				id := session.CharacterIDNum
				if id <= 0 { continue }
				seen[id] = true
				queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
				campaigns, err := h.specialGiftRepo.Active(queryCtx, id)
				cancel()
				if err != nil || len(campaigns) != 1 { continue }
				n := notice{conn: session.ConnID, campaign: campaigns[0].ID}
				if sent[id] == n { continue }
				conn := server.GetConnectionByCharacterID(strconv.FormatInt(id, 10))
				if conn == nil { continue }
				h.rewardMu.Lock()
				ok := h.sendSpecialGiftOnLogin(conn, id)
				h.rewardMu.Unlock()
				if ok { sent[id] = n }
			}
			for id := range sent { if !seen[id] { delete(sent,id) } }
			h.rewardMu.Lock()
			h.specialGiftOffers.Range(func(key, value interface{}) bool {
				offer := value.(specialGiftOffer)
				conn := key.(*rtmp.Connection)
				current := server.GetConnectionByCharacterID(strconv.FormatInt(offer.characterID, 10))
				if current != conn {
					h.specialGiftOffers.Delete(key)
				} else if !time.Now().Before(offer.expiresAt) {
					h.specialGiftOffers.Delete(key)
					h.sendNextOnlineRewardLocked(conn, offer.characterID)
				}
				return true
			})
			h.rewardMu.Unlock()
		}
	}
}
