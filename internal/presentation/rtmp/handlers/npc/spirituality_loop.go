// Open-sourced by BaoLT

package npc

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

// startSpiritualityLoop starts loop 7 from the dedicated NPC menu and pushes
// the same callbacks as the generic takeLoop RPC. The 929 NPC's legacy menu
// bypasses the generic loop panel, so its action must bridge into the loop
// service explicitly.
func (h *Handler) startSpiritualityLoop(ctx *rtmp.RPCContext, characterID int64) {
	if h.questService == nil {
		ctx.Connection.SendCallback("onTakeLoop", map[string]interface{}{"flag": false})
		return
	}

	state, qp, err := h.questService.TakeLoop(ctx.Context, characterID, 7)
	if err != nil || state == nil || qp == nil {
		if err != nil {
			h.logger.Warn("Spirituality loop start rejected",
				zap.Int64("character_id", characterID), zap.Error(err))
		}
		ctx.Connection.SendCallback("onTakeLoop", map[string]interface{}{"flag": false})
		return
	}

	if err := ctx.Connection.SendCallback("onTakeLoop", map[string]interface{}{
		"flag": true,
		"d":    state.ToClientDTO(),
	}); err != nil {
		h.logger.Error("Failed to send onTakeLoop callback from NPC 929", zap.Error(err))
	}

	activeQuests, _ := h.questService.GetActiveQuests(ctx.Context, characterID)
	enrichedDTO := h.questService.EnrichQuestDTO(ctx.Context, qp)
	payload := make(map[string]interface{}, len(enrichedDTO)+4)
	for key, value := range enrichedDTO {
		payload[key] = value
	}
	payload["qid"] = strconv.Itoa(qp.QuestID)
	payload["st"] = enrichedDTO["state"]
	payload["d"] = enrichedDTO
	payload["qn"] = len(activeQuests)
	if err := ctx.Connection.SendCallback("onAddChaQuest", payload); err != nil {
		h.logger.Error("Failed to send Spirituality quest callback from NPC 929", zap.Error(err))
	}

	// The first round may be one of the five Thượng Cổ Ma Thần boss tasks.
	// Push its map-presence NPC immediately when the player is already on map 200.
	if h.gameData == nil {
		return
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	for _, boss := range h.questService.ActiveLoopBossForScene(ctx.Context, characterID, mapID) {
		npcTpl := h.gameData.GetNPC(boss.NpcID)
		if npcTpl == nil {
			continue
		}
		bossPayload := map[string]interface{}{
			"id":      boss.NpcID,
			"nid":     boss.NpcID,
			"name":    boss.Name,
			"resCode": boss.ResCode,
			"v":       int(npcTpl.V),
			"posX":    boss.PosX,
			"posY":    boss.PosY,
		}
		if err := ctx.Connection.SendCallback("onBossOn", bossPayload); err != nil {
			h.logger.Error("Failed to spawn Spirituality loop boss from NPC 929",
				zap.Int64("character_id", characterID), zap.Int("npc_id", boss.NpcID), zap.Error(err))
		}
	}

	h.logger.Info("Spirituality loop started from NPC 929",
		zap.Int64("character_id", characterID),
		zap.Int("quest_id", qp.QuestID),
		zap.Int("loop_id", 7),
		zap.String("message", fmt.Sprintf("round task %d", qp.QuestID)))
}
