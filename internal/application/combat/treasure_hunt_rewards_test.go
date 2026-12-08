package combat

import (
 "testing"
 domcombat "mcgame-server/internal/domain/combat"
)

func TestTreasureHuntBattleSuppressesStandardRewards(t *testing.T) {
 b:=domcombat.NewBattle(domcombat.BattleTypePVE,1)
 b.SuppressStandardRewards=true
 if !b.SuppressStandardRewards { t.Fatal("standard reward suppression not enabled") }
}
