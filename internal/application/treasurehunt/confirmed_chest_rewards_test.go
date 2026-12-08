package treasurehunt

import "testing"

func TestConfirmedChestRewards(t *testing.T) {
 for _,kind:=range []int{4,5} {
  pool,err:=confirmedChestRewards(kind)
  if err!=nil || len(pool)!=kind+7 { t.Fatalf("pool %d: %v %v",kind,pool,err) }
  seen:=map[int]bool{}
  for _,r:=range pool {
   if seen[r.ItemID] || r.Quantity!=1 { t.Fatal("duplicate or invalid quantity") }
   seen[r.ItemID]=true
   if r.ItemID==5298 || r.ItemID==2335 {
    if r.MaterialLevel!=0 { t.Fatal("nonmaterial has level") }
   } else if r.MaterialLevel!=kind { t.Fatal("incorrect material level") }
  }
  if !seen[5298] || seen[2335]!=(kind==5) { t.Fatal("incorrect special items") }
  for _,id:=range treasureMaterialIDs { if !seen[id] { t.Fatal("missing material") } }
 }
}
