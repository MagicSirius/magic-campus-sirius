package treasurehunt

import (
 "context"
 "testing"
)

func TestCompletionInventoryAllRewards(t *testing.T){
 pool,err:=confirmedCompletionCatalogue();if err!=nil{t.Fatal(err)}
 for _,reward:=range pool{
  s:=NewState();s.AtGridNum=103;s.CompletionID="final";s.CompletionReward=&reward;s.XYSZNum=2;s.PTSZNum=8
  repo:=&chestTestRepo{state:s}
  svc:=NewService(repo)
  inv:=&chestTestInventory{fail:true}
  if _,it,err:=svc.ClaimCompletionInventory(context.Background(),1,"final",inv);err==nil||it!=nil{t.Fatal("failed grant accepted")}
  if repo.state.CompletionReward==nil||*repo.state.CompletionReward!=reward||repo.state.AtGridNum!=103{t.Fatal("lost pending reward")}
  inv.fail=false;repo.failCommit=true
  if _,it,err:=svc.ClaimCompletionInventory(context.Background(),1,"final",inv);err==nil||it!=nil{t.Fatal("failed commit accepted")}
  repo.failCommit=false
  final,it,err:=svc.ClaimCompletionInventory(context.Background(),1,"final",inv)
  if err!=nil||it==nil{t.Fatalf("claim: %v",err)}
  if final.AtGridNum!=1||final.CompletionReward!=nil||final.CompletionID!=""||final.XYSZNum!=2||final.PTSZNum!=8||inv.reward!=reward||inv.bound!=(reward.ItemID==5298){t.Fatal("invalid final grant")}
  if _,_,err:=svc.ClaimCompletionInventory(context.Background(),1,"final",inv);err==nil||inv.calls!=3{t.Fatal("duplicate grant")}
 }
}
