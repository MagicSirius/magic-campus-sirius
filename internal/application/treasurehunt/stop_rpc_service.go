package treasurehunt

import ("context"; "fmt"; domainitem "mcgame-server/internal/domain/item")

type StopResult struct { Event int; Value int; Granted *domainitem.Item }

// ResolveStopCallbackAtomic captures the event and its result under the same lock.
func (s *Service) ResolveStopCallbackAtomic(ctx context.Context, charID int64, inventory chestInventory) (*State, StopResult, error) {
 var result StopResult
 if s == nil || s.repo == nil || charID <= 0 { return nil,result,fmt.Errorf("treasure hunt: invalid stop") }
 repo,ok:=s.repo.(completionRepository)
 if !ok { return nil,result,fmt.Errorf("treasure hunt: atomic stop unavailable") }
 state,err:=repo.MutateTreasureHuntCompletion(ctx,charID,func(txCtx context.Context,state *State) error {
  result=StopResult{}
  r:=state.PendingRoll
  if r==nil { return nil }
  event,err:=state.CellEventID(r.Destination)
  if err!=nil{return err}
  if r.Destination==BoardCellCount {
   if err:=state.ResolveFinishRoll(r.ID);err!=nil{return err}
   result.Event=6
   result.Value=state.CompletionReward.ItemID
   return nil
  }
  if r.Reward!=nil {
   if inventory==nil || (event!=4 && event!=5){return fmt.Errorf("treasure hunt: chest inventory unavailable")}
   err:=resolveChestReward(txCtx,state,charID,r.ID,func(c context.Context,id int64,reward ChestReward)error{
    if reward.Quantity!=1{return fmt.Errorf("treasure hunt: invalid reward quantity")}
    var err error
    if reward.MaterialLevel!=0{
     result.Granted,err=inventory.GrantTreasureMaterial(c,id,reward.ItemID,reward.MaterialLevel,false)
    }else{
     if reward.ItemID!=5298 && reward.ItemID!=2335{return fmt.Errorf("treasure hunt: invalid chest item")}
     result.Granted,err=inventory.AddItemToSlot(c,id,reward.ItemID,domainitem.ItemTypeConsumable,1,reward.ItemID==5298,domainitem.SlotTypeBag)
    }
    if err!=nil{return err}
    if result.Granted==nil{return fmt.Errorf("treasure hunt: missing granted item")}
    result.Value=reward.ItemID
    return nil
   })
   if err!=nil{return err}
   result.Event=event
   return nil
  }
  if err:=resolveSupportedStop(state);err!=nil{return err}
  switch event {
  case 3: result.Event=3
  case 11: result=StopResult{Event:9,Value:state.AtGridNum}
  case 15: result=StopResult{Event:13,Value:state.AtGridNum}
  case 16,17,18,19: result.Event=event-2
  default: return fmt.Errorf("treasure hunt: unsupported callback")
  }
  return nil
 })
 if err!=nil{return nil,StopResult{},err}
 return state,result,nil
}
