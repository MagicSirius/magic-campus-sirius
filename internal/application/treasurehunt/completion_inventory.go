package treasurehunt

import (
 "context"
 "fmt"

 domainitem "mcgame-server/internal/domain/item"
)

func (s *Service) ClaimCompletionInventory(ctx context.Context,charID int64,completionID string,inventory chestInventory)(*State,*domainitem.Item,error){
 if s==nil||s.repo==nil||charID<=0||completionID==""||inventory==nil{return nil,nil,fmt.Errorf("treasure hunt: invalid final inventory claim")}
 repo,ok:=s.repo.(completionRepository)
 if !ok{return nil,nil,fmt.Errorf("treasure hunt: atomic completion repository unavailable")}
 var granted *domainitem.Item
 state,err:=repo.MutateTreasureHuntCompletion(ctx,charID,func(txCtx context.Context,state *State)error{
  if err:=state.Validate();err!=nil{return err}
  if state.CompletionID!=completionID||state.AtGridNum!=BoardCellCount||state.PendingRoll!=nil||state.CompletionReward==nil{return fmt.Errorf("treasure hunt: missing or stale final reward")}
  reward:=*state.CompletionReward
  var err error
  if reward.MaterialLevel!=0{
   granted,err=inventory.GrantTreasureMaterial(txCtx,charID,reward.ItemID,reward.MaterialLevel,false)
  }else{
   granted,err=inventory.AddItemToSlot(txCtx,charID,reward.ItemID,domainitem.ItemTypeConsumable,1,reward.ItemID==5298,domainitem.SlotTypeBag)
  }
  if err!=nil{return err}
  if granted==nil{return fmt.Errorf("treasure hunt: missing granted final item")}
  return state.resetAfterCompletionReward(completionID)
 })
 if err!=nil{return nil,nil,err}
 return state,granted,nil
}
