package combat

import (
 "testing"
 domcombat "mcgame-server/internal/domain/combat"
)

func TestTreasureHuntResultStartsWithoutStandardRewards(t *testing.T) {
 b:=domcombat.NewBattle(domcombat.BattleTypePVE,1)
 b.SuppressStandardRewards=true
 result:=&domcombat.BattleResult{WinnerSide:domcombat.SidePlayer,ExpReward:0,MoneyReward:0,ItemRewards:[]domcombat.ItemDrop{},PetRewards:[]domcombat.PetReward{}}
 if !b.SuppressStandardRewards || result.ExpReward!=0 || result.MoneyReward!=0 || len(result.ItemRewards)!=0 || len(result.PetRewards)!=0 { t.Fatal("unexpected standard rewards") }
}
