package treasurehunt

import (
 "context"
 "fmt"
)

// ResolveMovementAtomic settles ordinary paths and final arrival only.
// Other cell effects must be handled by their own transactional operations.
func (s *Service) ResolveMovementAtomic(ctx context.Context,charID int64,rollID string)(*State,error){
 if s==nil||s.repo==nil||charID<=0||rollID==""{return nil,fmt.Errorf("treasure hunt: invalid movement")}
 repo,ok:=s.repo.(completionRepository)
 if !ok{return nil,fmt.Errorf("treasure hunt: atomic movement unavailable")}
 return repo.MutateTreasureHuntCompletion(ctx,charID,func(_ context.Context,state *State)error{
  if err:=state.Validate();err!=nil{return err}
  r:=state.PendingRoll
  if r==nil||r.ID!=rollID{return fmt.Errorf("treasure hunt: stale movement")}
  if r.Destination==BoardCellCount{return state.ResolveFinishRoll(rollID)}
  return state.ResolvePathRoll(rollID,3)
 })
}
