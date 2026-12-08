package postgres

import (
 "context"
 "errors"
 "sync"
 "testing"

 "mcgame-server/internal/application/treasurehunt"
)

func TestTreasureHuntChestAtomicRollbackAndReplay(t *testing.T){
 db,ctx:=setupSecretTreasureHuntPurchaseSchema(t)
 repo:=NewStatFeatureRepository(db)
 svc:=treasurehunt.NewService(repo)
 if _,err:=db.pool.Exec(ctx,"create table player.test_chest_grants (character_id bigint not null, item_id int not null, material_level int not null, quantity int not null)");err!=nil{t.Fatal(err)}
 initial,err:=repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State)error{
  s.AtGridNum=7;s.XYSZNum=2
  _,err:=s.ReserveRoll("xy",1);return err
 })
 if err!=nil{t.Fatal(err)}
 roll:=initial.PendingRoll
 expected:=*roll.Reward
 grant:=func(txCtx context.Context,id int64,r treasurehunt.ChestReward)error{
  if !IsInTransaction(txCtx)||r!=expected{return errors.New("invalid reward transaction")}
  _,err:=exec(txCtx,db.pool,"insert into player.test_chest_grants values ($1,$2,$3,$4)",id,r.ItemID,r.MaterialLevel,r.Quantity)
  return err
 }
 failure:=errors.New("failure after reward write")
 _,err=svc.ClaimChestAtomic(ctx,99101,roll.ID,func(txCtx context.Context,id int64,r treasurehunt.ChestReward)error{
  if err:=grant(txCtx,id,r);err!=nil{return err};return failure
 })
 if !errors.Is(err,failure){t.Fatalf("rollback: %v",err)}
 var count int
 if err:=db.pool.QueryRow(ctx,"select count(*) from player.test_chest_grants").Scan(&count);err!=nil||count!=0{t.Fatalf("rollback rows %d: %v",count,err)}
 saved,err:=repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State)error{return nil})
 if err!=nil||saved.PendingRoll==nil||*saved.PendingRoll.Reward!=expected||saved.AtGridNum!=7||saved.XYSZNum!=1{t.Fatalf("rollback state: %v %v",saved,err)}
 start:=make(chan struct{});results:=make(chan error,2);var wg sync.WaitGroup
 for j:=0;j<2;j++{wg.Add(1);go func(){defer wg.Done();<-start;_,err:=svc.ClaimChestAtomic(ctx,99101,roll.ID,grant);results<-err}()}
 close(start);wg.Wait();close(results)
 success:=0;for err:=range results{if err==nil{success++}}
 if success!=1{t.Fatalf("successful claims: %d",success)}
 if err:=db.pool.QueryRow(ctx,"select count(*) from player.test_chest_grants").Scan(&count);err!=nil||count!=1{t.Fatalf("grant rows %d: %v",count,err)}
 saved,err=repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State)error{return nil})
 if err!=nil||saved.PendingRoll!=nil||saved.AtGridNum!=8||saved.XYSZNum!=1{t.Fatalf("final state: %v %v",saved,err)}
}
