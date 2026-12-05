package npc

import "testing"

func TestLegendQuestBattleID_AdvancedPromotionBoss(t *testing.T) {
	if got := legendQuestBattleID(96); got != 2470 {
		t.Fatalf("legendQuestBattleID(96) = %d, want 2470", got)
	}
}
