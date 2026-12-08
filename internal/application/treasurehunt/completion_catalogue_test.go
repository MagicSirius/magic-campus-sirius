package treasurehunt

import "testing"

func TestConfirmedCompletionCatalogue(t *testing.T){
 pool,err:=confirmedCompletionCatalogue()
 if err!=nil||len(pool)!=32{t.Fatalf("known pool: %d %v",len(pool),err)}
 seen:=map[ChestReward]bool{}
 for _,r:=range pool{
  if seen[r]||r.Quantity!=1{t.Fatal("duplicate or invalid reward")}
  seen[r]=true
 }
 for _,id:=range treasureMaterialIDs{
  for _,level:=range []int{4,5}{
   if !seen[ChestReward{ItemID:id,Quantity:1,MaterialLevel:level}]{t.Fatal("missing material tier")}
  }
 }
 for _,id:=range []int{5298,2335,1652,1653,1654,1655,1656,275,276,277,278,279}{
  if !seen[ChestReward{ItemID:id,Quantity:1}]{t.Fatal("missing confirmed item")}
 }
}
