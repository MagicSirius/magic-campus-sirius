package postgres

import (
 "context"
 "sync"
 "testing"

 "mcgame-server/internal/application/treasurehunt"
 domainitem "mcgame-server/internal/domain/item"
)

type finalTestInventory struct{ repo *ItemRepository }
func (i finalTestInventory) GrantTreasureMaterial(ctx context.Context,id int64,template,level int,bound bool)(*domainitem.Item,error){
 it:=domainitem.NewItem(id,template,domainitem.ItemTypeMaterial,domainitem.SlotTypeBag,0)
 it.IsBound=bound;it.ColorCode=level-1;it.Properties["level"]=level
 return it,i.repo.Create(ctx,it)
}
func (i finalTestInventory) AddItemToSlot(ctx context.Context,id int64,template int,kind domainitem.ItemType,qty int,bound bool,slot domainitem.SlotType)(*domainitem.Item,error){
 it:=domainitem.NewItem(id,template,kind,slot,0);it.IsBound=bound;it.StackCount=qty
 return it,i.repo.Create(ctx,it)
}
func TestTreasureFinalItemTransaction(t *testing.T){
 db,ctx:=setupSecretTreasureHuntPurchaseSchema(t)
 for _,sql:=range []string{
  "alter table player.character_items add column template_id integer, add column stack_count integer, add column is_bound boolean, add column color_code integer, add column properties jsonb",
  "create sequence player.test_item_seq",
  `create function player.create_character_item(bigint,integer,integer,integer,integer,integer,boolean,integer,integer,integer,integer,integer,jsonb,timestamptz,timestamptz) returns bigint language sql as $$ insert into player.character_items(id,character_id,template_id,slot_type,slot_index,stack_count,is_bound,color_code,properties,updated_at) values(nextval('player.test_item_seq'),$1,$2,$4,$5,$6,$7,$12,$13,$15) returning id $$`,
 }{if _,err:=db.pool.Exec(ctx,sql);err!=nil{t.Fatal(err)}}
 repo:=NewStatFeatureRepository(db);svc:=treasurehunt.NewService(repo)
 inv:=finalTestInventory{NewItemRepository(db)}
 _,err:=repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State)error{
  s.AtGridNum=103;s.CompletionID="final";s.CompletionReward=&treasurehunt.ChestReward{ItemID:7,Quantity:1,MaterialLevel:5};s.XYSZNum=2;return nil
 })
 if err!=nil{t.Fatal(err)}
 // Reject reset after the item INSERT to force a shared rollback.
 if _,err=db.pool.Exec(ctx,"alter table player.character_stat_features add constraint test_no_reset check ((state->>'atGridNum')::int <> 1)");err!=nil{t.Fatal(err)}
 if _,it,err:=svc.ClaimCompletionInventory(ctx,99101,"final",inv);err==nil||it!=nil{t.Fatal("failed reset returned item")}
 var count int
 if err=db.pool.QueryRow(ctx,"select count(*) from player.character_items").Scan(&count);err!=nil||count!=0{t.Fatalf("rollback count %d: %v",count,err)}
 if _,err=db.pool.Exec(ctx,"alter table player.character_stat_features drop constraint test_no_reset");err!=nil{t.Fatal(err)}
 var wg sync.WaitGroup;results:=make(chan error,2)
 for j:=0;j<2;j++{wg.Add(1);go func(){defer wg.Done();_,_,err:=svc.ClaimCompletionInventory(ctx,99101,"final",inv);results<-err}()}
 wg.Wait();close(results);success:=0;for err:=range results{if err==nil{success++}}
 if success!=1{t.Fatalf("successful claims %d",success)}
 var template,qty,level int
 if err=db.pool.QueryRow(ctx,"select count(*),min(template_id),min(stack_count),min((properties->>'level')::int) from player.character_items").Scan(&count,&template,&qty,&level);err!=nil||count!=1||template!=7||qty!=1||level!=5{t.Fatalf("invalid item %d %d %d %d: %v",count,template,qty,level,err)}
 state,err:=repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State)error{return nil})
 if err!=nil||state.AtGridNum!=1||state.XYSZNum!=2||state.CompletionReward!=nil{t.Fatalf("invalid final state %v: %v",state,err)}
}
