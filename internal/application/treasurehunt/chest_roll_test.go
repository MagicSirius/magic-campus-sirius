package treasurehunt

import "testing"

func TestReservedChestReward(t *testing.T) {
 for _,cell:=range []int{8,16} {
  s:=NewState()
  s.AtGridNum=cell-1
  s.XYSZNum=2
  roll,err:=s.ReserveRoll("xy",1)
  if err!=nil || roll.Reward==nil { t.Fatalf("missing reward: %v %v",roll,err) }
  original:=*roll.Reward
  roll.Reward.ItemID=0
  restored,err:=FromMap(s.ToMap())
  if err!=nil || restored.PendingRoll.Reward==nil || *restored.PendingRoll.Reward!=original { t.Fatalf("reward not preserved: %v",err) }
  if _,err:=restored.ReserveRoll("xy",1);err==nil { t.Fatal("reroll accepted") }
 }
}
