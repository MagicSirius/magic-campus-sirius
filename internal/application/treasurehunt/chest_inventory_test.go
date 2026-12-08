package treasurehunt

import (
 "context"
 "errors"
 "sync"
 "testing"

 domainitem "mcgame-server/internal/domain/item"
)

type chestTestRepo struct {
 featureStateRepository
 mu sync.Mutex
 state *State
 failCommit bool
}
func (r *chestTestRepo) MutateTreasureHuntCompletion(ctx context.Context,id int64,fn func(context.Context,*State)error)(*State,error){
 r.mu.Lock();defer r.mu.Unlock()
 next,err:=FromMap(r.state.ToMap());if err!=nil{return nil,err}
 if err=fn(ctx,next);err!=nil{return nil,err}
 if r.failCommit{return nil,errors.New("commit failed")}
 r.state=next
 return next,nil
}
type chestTestInventory struct {
 reward ChestReward
 bound bool
 calls int
 fail bool
}
func (i *chestTestInventory) GrantTreasureMaterial(_ context.Context,_ int64,id,level int,bound bool)(*domainitem.Item,error){
 i.reward=ChestReward{ItemID:id,Quantity:1,MaterialLevel:level};i.bound=bound;i.calls++
 if i.fail{return nil,errors.New("inventory full")}
 return &domainitem.Item{},nil
}
func (i *chestTestInventory) AddItemToSlot(_ context.Context,_ int64,id int,_ domainitem.ItemType,qty int,bound bool,_ domainitem.SlotType)(*domainitem.Item,error){
 i.reward=ChestReward{ItemID:id,Quantity:qty};i.bound=bound;i.calls++
 if i.fail{return nil,errors.New("inventory full")}
 return &domainitem.Item{},nil
}
func TestChestInventoryClaims(t *testing.T){
 for _,kind:=range []int{4,5}{
  pool,err:=confirmedChestRewards(kind);if err!=nil{t.Fatal(err)}
  for _,reward:=range pool{
   s:=NewState();s.AtGridNum=7;if kind==5{s.AtGridNum=15};s.XYSZNum=1
   roll,err:=s.ReserveRoll("xy",1);if err!=nil{t.Fatal(err)}
   s.PendingRoll.Reward=&reward
   repo:=&chestTestRepo{state:s}
   svc:=NewService(repo)
   inv:=&chestTestInventory{fail:true}
   if _,it,err:=svc.ClaimChestInventory(context.Background(),1,roll.ID,inv);err==nil||it!=nil{t.Fatal("failed grant returned item")}
   if repo.state.PendingRoll==nil||*repo.state.PendingRoll.Reward!=reward{t.Fatal("lost reward")}
   inv.fail=false;repo.failCommit=true
   if _,it,err:=svc.ClaimChestInventory(context.Background(),1,roll.ID,inv);err==nil||it!=nil{t.Fatal("failed commit returned item")}
   repo.failCommit=false
   var wg sync.WaitGroup
   results:=make(chan bool,2)
   for j:=0;j<2;j++{wg.Add(1);go func(){defer wg.Done();_,it,err:=svc.ClaimChestInventory(context.Background(),1,roll.ID,inv);results<-err==nil&&it!=nil}()}
   wg.Wait();close(results)
   successes:=0;for ok:=range results{if ok{successes++}}
   if successes!=1||inv.calls!=3||inv.reward!=reward||inv.bound!=(reward.ItemID==5298)||repo.state.PendingRoll!=nil{t.Fatal("incorrect grant or replay")}
  }
 }
}
