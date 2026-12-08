package treasurehunt

import "testing"

func TestChestRewardRules(t *testing.T) {
 // Synthetic IDs test pool separation, not the live catalogue.
 small,err:=chestRewardPool(4,[]int{101,101},[]int{102},103)
 if err!=nil || len(small)!=2 || small[0]!=5298 || small[1]!=101 { t.Fatalf("small: %v %v",small,err) }
 medium,err:=chestRewardPool(5,[]int{101},[]int{102},103)
 if err!=nil || len(medium)!=3 || medium[0]!=5298 || medium[1]!=103 || medium[2]!=102 { t.Fatalf("medium: %v %v",medium,err) }
 for _,kind:=range []int{4,5} {
  for i:=0;i<50;i++ {
   reward,err:=drawChestReward(kind,[]int{101},[]int{102},103)
   if err!=nil || reward.Quantity!=1 { t.Fatalf("invalid reward: %v %v",reward,err) }
   if reward.ItemID!=5298 && (kind==4 && reward.ItemID!=101 || kind==5 && reward.ItemID!=102 && reward.ItemID!=103) { t.Fatal("wrong chest pool") }
  }
 }
 if _,err:=chestRewardPool(4,nil,nil,0); err==nil { t.Fatal("missing materials accepted") }
 if _,err:=chestRewardPool(5,nil,[]int{102},0); err==nil { t.Fatal("missing essence accepted") }
 if _,err:=chestRewardPool(6,[]int{101},[]int{102},103); err==nil { t.Fatal("wrong chest type accepted") }
}
