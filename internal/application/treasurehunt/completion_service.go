package treasurehunt

import (
 "context"
 "fmt"
)

type completionRepository interface {
 MutateTreasureHuntCompletion(context.Context,int64,func(context.Context,*State) error)(*State,error)
}

// ClaimCompletionAtomic requires a trusted server-side reward grant using
// the supplied transaction context. No client RPC is registered.
func (s *Service) ClaimCompletionAtomic(ctx context.Context,charID int64,completionID string,grant func(context.Context,int64) error)(*State,error) {
 if s==nil || s.repo==nil || charID<=0 || completionID=="" || grant==nil { return nil,fmt.Errorf("treasure hunt: invalid completion request") }
 repo,ok:=s.repo.(completionRepository)
 if !ok { return nil,fmt.Errorf("treasure hunt: atomic completion repository unavailable") }
 return repo.MutateTreasureHuntCompletion(ctx,charID,func(txCtx context.Context,state *State) error {
  if err:=state.Validate(); err!=nil { return err }
  if state.CompletionID!=completionID || state.AtGridNum!=BoardCellCount || state.PendingRoll!=nil { return fmt.Errorf("treasure hunt: stale completion") }
  if err:=grant(txCtx,charID); err!=nil { return err }
  return state.resetAfterCompletionReward(completionID)
 })
}
