// Open-sourced by BaoLT

// PRS RPC action implementations.
package prs

import (
	"context"
	"strconv"
	"time"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) InitPanel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return emptyPanel(), nil
	}
	started := time.Now()
	data, err := h.service.GetPanel(ctx.Context, charID)
	h.logger.Info("prs panel load", zap.Int64("char_id", charID), zap.Duration("elapsed", time.Since(started)))
	if err != nil {
		h.logger.Error("initPRSPanel failed", zap.Int64("char_id", charID), zap.Error(err))
		return emptyPanel(), nil
	}
	return data, nil
}

func (h *Handler) AddSoulTreeLvl(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	panel, err := h.service.AddSoulTreeLvl(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("addSoulTreeLvl failed", zap.Int64("char_id", charID), zap.Error(err))
		h.notifyPRSError(ctx, err)
		return nil, nil
	}
	h.pushPanelData(ctx, panel)
	h.refreshPetProperties(ctx.Context, ctx.Connection, charID)
	return nil, nil
}

func (h *Handler) ReplaceShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	showID, ok := intArg(args, 1)
	if !ok {
		return nil, nil
	}
	prsUseID, err := h.service.ReplaceShow(ctx.Context, charID, showID)
	if err != nil {
		h.logger.Warn("replacePRSShow failed", zap.Int64("char_id", charID), zap.Error(err))
		h.notifyPRSError(ctx, err)
		return nil, nil
	}
	h.pushSceneVisual(ctx.Connection, charID, prsUseID)
	h.pushPanelRefresh(ctx, charID)
	return nil, nil
}

func (h *Handler) CancelShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	prsUseID, err := h.service.CancelShow(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("cancelPRSShow failed", zap.Int64("char_id", charID), zap.Error(err))
		h.notifyPRSError(ctx, err)
		return nil, nil
	}
	h.pushSceneVisual(ctx.Connection, charID, prsUseID)
	h.pushPanelRefresh(ctx, charID)
	return nil, nil
}

func (h *Handler) ActiveShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	showID, ok := intArg(args, 1)
	if !ok {
		return nil, nil
	}
	data, err := h.service.ActiveShow(ctx.Context, charID, showID)
	if err != nil {
		h.logger.Warn("activePRSShow failed", zap.Int64("char_id", charID), zap.Error(err))
		h.notifyPRSError(ctx, err)
		return nil, nil
	}
	h.push(ctx, "updatePRSPanel", data)
	h.refreshPetProperties(ctx.Context, ctx.Connection, charID)
	return nil, nil
}

func (h *Handler) ActiveShowSpe(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	showID, ok := intArg(args, 1)
	if !ok {
		return nil, nil
	}
	data, err := h.service.ActiveShowSpe(ctx.Context, charID, showID)
	if err != nil {
		h.logger.Warn("activePRSShowSpe failed", zap.Int64("char_id", charID), zap.Error(err))
		h.notifyPRSError(ctx, err)
		return nil, nil
	}
	h.push(ctx, "updatePRSPanel", data)
	h.refreshPetProperties(ctx.Context, ctx.Connection, charID)
	return nil, nil
}

func (h *Handler) MoveChip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	fromPos, ok1 := intArg(args, 1)
	toPos, ok2 := intArg(args, 2)
	direction, ok3 := intArg(args, 3)
	if !ok1 || !ok2 || !ok3 {
		return nil, nil
	}
	state, err := h.service.MoveChip(ctx.Context, charID, fromPos, toPos, direction)
	if err != nil {
		h.logger.Warn("movePRSChip failed", zap.Int64("char_id", charID), zap.Error(err))
		h.notifyPRSError(ctx, err)
		return nil, nil
	}
	h.push(ctx, "updatePRSChipBag", state.ChipBagWire())
	h.push(ctx, "updatePRSExcBag", state.ExcBagWire())
	return nil, nil
}

func (h *Handler) ExchangeChip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	chipID, ok := intArg(args, 1)
	if !ok {
		return nil, nil
	}
	state, reward, err := h.service.ExchangeChip(ctx.Context, charID, chipID)
	if err != nil {
		h.logger.Warn("exchangePRSChip failed", zap.Int64("char_id", charID), zap.Error(err))
		h.notifyPRSError(ctx, err)
		return nil, nil
	}
	h.pushPanelRefresh(ctx, charID)
	h.push(ctx, "updatePRSChipBag", state.ChipBagWire())
	if reward != nil {
		h.push(ctx, "onGetPRSChip", map[string]interface{}{"t": reward.TableID, "id": reward.ID, "num": reward.Num})
	}
	return nil, nil
}

func (h *Handler) UpdateActiveShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	if err := h.service.UpdateActiveShow(ctx.Context, charID, expiredShowIDs(args)); err != nil {
		h.logger.Warn("updateActivePRSShow failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	panel, err := h.service.GetPanel(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("failed to refresh expired PRS forms", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	h.push(ctx, "updatePRSPanel", panel)
	if useID, ok := intArg([]interface{}{panel["useSid"]}, 0); ok {
		h.pushSceneVisual(ctx.Connection, charID, useID)
	}
	h.refreshPetProperties(ctx.Context, ctx.Connection, charID)
	return nil, nil
}

func (h *Handler) pushPanelRefresh(ctx *rtmp.RPCContext, charID int64) {
	panel, err := h.service.GetPanel(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("failed to refresh PRS panel stats", zap.Int64("char_id", charID), zap.Error(err))
		return
	}
	h.pushPanelData(ctx, panel)
}

func (h *Handler) pushPanelData(ctx *rtmp.RPCContext, panel map[string]interface{}) {
	h.push(ctx, "updatePRSPanel", panel)
	h.push(ctx, "onUPP", map[string]interface{}{
		"gold": panel["gold"],
		"realSoulStone": panel["realSoulStone"],
		"realSoulCrystal": panel["realSoulCrystal"],
		"realSoulWater": panel["realSoulWater"],
	})
}

func (h *Handler) push(ctx *rtmp.RPCContext, method string, payload interface{}) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	if err := ctx.Connection.SendCallback(method, payload); err != nil {
		h.logger.Warn("prs push failed", zap.String("method", method), zap.Error(err))
	}
}

 // RunExpiryWorker checks online characters independently of Flash callbacks.
func (h *Handler) RunExpiryWorker(ctx context.Context, server *rtmp.Server) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, id := range server.GetOnlineCharacterIDs() {
				charID, err := strconv.ParseInt(id, 10, 64)
				if err != nil || charID <= 0 { continue }
				checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				panel, err := h.service.ExpireOnlineForms(checkCtx, charID)
				cancel()
				if err != nil {
					h.logger.Warn("prs expiry worker failed", zap.Int64("char_id", charID), zap.Error(err))
					continue
				}
				if panel == nil { continue }
				h.refreshPetProperties(ctx, server.GetConnectionByCharacterID(id), charID)
				_ = server.BroadcastToCharacter(charID, "updatePRSPanel", panel)
				if useID, ok := intArg([]interface{}{panel["useSid"]}, 0); ok {
					h.pushSceneVisual(server.GetConnectionByCharacterID(id), charID, useID)
				}
			}
		}
	}
}

func (h *Handler) pushSceneVisual(conn *rtmp.Connection, charID int64, useID int) {
	if conn == nil {
		return
	}
	payload := map[string]interface{}{"cid": charID, "prsUseId": useID}
	if err := conn.SendCallback("onReplacePRSShow", payload); err != nil {
		h.logger.Warn("prs visual push failed", zap.Error(err))
	}
	if h.sceneManager == nil {
		return
	}
	if mapID, _ := conn.GetSceneInfo(); mapID > 0 {
		h.sceneManager.BroadcastToScene(conn.GetChannelID(), mapID, conn.ID, "onReplacePRSShow", payload)
	}
}

func (h *Handler) refreshPetProperties(ctx context.Context, conn *rtmp.Connection, charID int64) {
	if h.petProperties == nil || conn == nil { return }
	snapshots, err := h.petProperties.PRSPropertySnapshots(ctx, charID)
	if err != nil {
		h.logger.Warn("prs pet property refresh failed", zap.Int64("char_id", charID), zap.Error(err))
		return
	}
	for _, snapshot := range snapshots {
		if err := conn.SendCallback("onRefreshPetProp", snapshot); err != nil {
			h.logger.Warn("prs pet property callback failed", zap.Error(err))
		}
	}
}
