package treasurehunt

import (
 "context"
 "sync"
 "testing"
)

func TestResolveMovementAtomic(t *testing.T){
 for _,tc:=range []struct{origin,steps,dest int;allowed bool}{{1,1,2,true},{7,1,8,false},{101,6,103,true}}{
  s:=NewState();s.AtGridNum=tc.origin;s.XYSZNum=2
  roll,err:=s.ReserveRoll("xy",tc.steps);if err!=nil{t.Fatal(err)}
  repo:=&chestTestRepo{state:s};svc:=NewService(repo);ctx:=context.Background()
  if _,err:=svc.ResolveMovementAtomic(ctx,1,"wrong");err==nil{t.Fatal("accepted stale token")}
  repo.failCommit=true
  if _,err:=svc.ResolveMovementAtomic(ctx,1,roll.ID);err==nil{t.Fatal("accepted failed commit")}
  if repo.state.AtGridNum!=tc.origin||repo.state.PendingRoll==nil{t.Fatal("lost pending movement")}
  repo.failCommit=false
  var wg sync.WaitGroup;results:=make(chan bool,2)
  for j:=0;j<2;j++{wg.Add(1);go func(){defer wg.Done();_,err:=svc.ResolveMovementAtomic(ctx,1,roll.ID);results<-err==nil}()}
  wg.Wait();close(results);success:=0;for ok:=range results{if ok{success++}}
  if !tc.allowed{if success!=0||repo.state.PendingRoll==nil{t.Fatal("unsupported cell consumed")};continue}
  if success!=1||repo.state.AtGridNum!=tc.dest||repo.state.PendingRoll!=nil||repo.state.XYSZNum!=1{t.Fatal("incorrect settlement")}
  if tc.dest==103&&(repo.state.CompletionReward==nil||repo.state.CompletionID!=roll.ID){t.Fatal("missing final reward")}
 }
}
