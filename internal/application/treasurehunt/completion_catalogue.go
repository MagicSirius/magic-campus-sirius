package treasurehunt

// confirmedCompletionCatalogue returns the known subset only.
// Superior gems and the final chest's own material tier remain unverified.
// Do not expose this subset as the complete live reward pool.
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
