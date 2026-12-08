package treasurehunt

import (
 "crypto/rand"
 "math/big"
)

// confirmedCompletionCatalogue contains the 32 operator-approved rewards.
func confirmedCompletionCatalogue() ([]ChestReward,error) {
 seen:=map[ChestReward]bool{}
 pool:=[]ChestReward{}
 add:=func(r ChestReward){
  if !seen[r]{seen[r]=true;pool=append(pool,r)}
 }
 for _,kind:=range []int{4,5}{
  rewards,err:=confirmedChestRewards(kind)
  if err!=nil{return nil,err}
  for _,r:=range rewards{add(r)}
 }
 for _,id:=range confirmedCompletionRewards{
  material:=false
  for _,mid:=range treasureMaterialIDs{if id==mid{material=true;break}}
  if !material{add(ChestReward{ItemID:id,Quantity:1})}
 }
 return pool,nil
}

func validCompletionReward(r ChestReward) bool {
 pool,err:=confirmedCompletionCatalogue();if err!=nil{return false}
 for _,v:=range pool{if v==r{return true}}
 return false
}
func drawFinalReward()(ChestReward,error){
 pool,err:=confirmedCompletionCatalogue();if err!=nil{return ChestReward{},err}
 n,err:=rand.Int(rand.Reader,big.NewInt(int64(len(pool))));if err!=nil{return ChestReward{},err}
 return pool[n.Int64()],nil
}
