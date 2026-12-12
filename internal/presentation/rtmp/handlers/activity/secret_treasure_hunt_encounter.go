package activity

import (
	"context"
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	apptreasurehunt "mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) startTreasureHuntEncounter(
	rpc *rtmp.RPCContext,
	ctx context.Context,
	charID int64,
	state *apptreasurehunt.State,
	event int,
) error {
	if rpc.Connection == nil ||
		h.combatService == nil ||
		h.characterRepo == nil ||
		h.gameData == nil ||
		state == nil ||
		state.PendingRoll == nil {
		return fmt.Errorf("treasure hunt: encounter unavailable")
	}

	roll := state.PendingRoll

	if roll.BattleID != "" ||
		rpc.Connection.GetBattleID() != "" {
		return fmt.Errorf("treasure hunt: encounter already assigned")
	}

	creatures := map[int]int{
		7:  1780,
		8:  1781,
		9:  1786,
		10: 1791,
	}

	creatureID, ok := creatures[event]
	if !ok {
		return fmt.Errorf("treasure hunt: invalid encounter")
	}

	creature := h.gameData.GetCreature(creatureID)
	if creature == nil {
		return fmt.Errorf("treasure hunt: creature unavailable")
	}

	char, err := h.characterRepo.FindByID(ctx, charID)
	if err != nil {
		return err
	}

	if char == nil {
		return fmt.Errorf("treasure hunt: character unavailable")
	}

	enemy := appcombat.CalculateCreatureStats(
		creature, int(char.Level),
	)

	enemy.ID = creatureID
	enemy.Exp = 0
	enemy.ExpMulti = 0

	battle, err := h.combatService.StartTreasureHuntBattle(
		ctx,
		charID,
		0,
		rpc.Connection.GetChannelID(),
		roll.ID,
		event,
		[]appcombat.NPCTemplateData{enemy},
		rpc.Connection.IsPlayerInFront(),
	)

	if err != nil {
		return err
	}

	_, err = h.treasureHuntSvc.BindEncounterBattleAtomic(
		ctx, charID, roll.ID, battle.ID, event,
	)

	if err != nil {
		battle.Cancel()
		return err
	}

	battle.AddWatcher(rpc.Connection)
	rpc.Connection.SetBattleID(battle.ID)

	if h.battleService != nil {
		h.battleService.SetTurnDeadline(
			battle.ID,
			fmt.Sprintf("%d", charID),
			rpc.Connection,
		)
	}

	sendBossDailyBattleStartCallbacks(
		rpc, charID, battle.Participants, h.logger,
	)

	dto := battle.ToDTO()

	return rpc.Connection.SendCallback(
		"onBattleStart",
		map[string]interface{}{
			"battleFieldId": battle.BattleFieldID,
			"cList":         dto["cList"],
			"guest":         false,
			"sneakFlag":     0,
			"bossFlag":      false,
			"airBattle":     false,
		},
	)
}
