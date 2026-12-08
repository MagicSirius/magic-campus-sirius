package treasurehunt

import (
 "crypto/rand"
 "fmt"
 "math/big"
)

// ChestReward is one unit of one item, never a currency amount.
type ChestReward struct {
 ItemID int
 Quantity int
 MaterialLevel int
}

// chestRewardPool accepts verified level-specific material IDs and the
// medium chest essence ID. It does not infer material levels from IDs.
func chestRewardPool(kind int, level4,level5 []int, essence int)([]int,error) {
 var ids []int
 switch kind {
 case 4:
  if len(level4)==0 { return nil,fmt.Errorf("treasure hunt: missing level 4 materials") }
  ids=append([]int{5298},level4...)
 case 5:
  if len(level5)==0 || essence<=0 { return nil,fmt.Errorf("treasure hunt: missing medium chest catalogue") }
  ids=append([]int{5298,essence},level5...)
 default:
  return nil,fmt.Errorf("treasure hunt: invalid chest type")
 }
 seen:=map[int]bool{}
 pool:=[]int{}
 for _,id:=range ids {
  if id<=0 { return nil,fmt.Errorf("treasure hunt: invalid chest reward") }
  if !seen[id] { seen[id]=true; pool=append(pool,id) }
 }
 return pool,nil
}

func drawChestReward(kind int,level4,level5 []int,essence int)(ChestReward,error) {
 pool,err:=chestRewardPool(kind,level4,level5,essence)
 if err!=nil { return ChestReward{},err }
 n,err:=rand.Int(rand.Reader,big.NewInt(int64(len(pool))))
 if err!=nil { return ChestReward{},err }
 return ChestReward{ItemID:pool[n.Int64()],Quantity:1},nil
}

var treasureMaterialIDs = [...]int{7,18,21,22,23,24,25,26,27,28}

// confirmedChestRewards preserves the level as part of reward identity.
func confirmedChestRewards(kind int)([]ChestReward,error) {
 pool,err:=chestRewardPool(kind,treasureMaterialIDs[:],treasureMaterialIDs[:],2335)
 if err!=nil { return nil,err }
 rewards:=make([]ChestReward,0,len(pool))
 for _,id:=range pool {
  level:=0
  if id!=5298 && id!=2335 { level=kind }
  rewards=append(rewards,ChestReward{ItemID:id,Quantity:1,MaterialLevel:level})
 }
 return rewards,nil
}

func drawConfirmedChestReward(kind int)(ChestReward,error) {
 pool,err:=confirmedChestRewards(kind)
 if err!=nil { return ChestReward{},err }
 n,err:=rand.Int(rand.Reader,big.NewInt(int64(len(pool))))
 if err!=nil { return ChestReward{},err }
 return pool[n.Int64()],nil
}
