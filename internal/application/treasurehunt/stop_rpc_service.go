package treasurehunt

import ("context"; "fmt")

type StopResult struct { Event int; Value int }

// ResolveStopCallbackAtomic captures the event and its result under the same lock.
func (s *Service) ResolveStopCallbackAtomic(ctx context.Context, charID int64) (*State, StopResult, error) {
 var result StopResult
 if s == nil || s.repo == nil || charID <= 0 { return nil,result,fmt.Errorf("treasure hunt: invalid stop") }
 repo,ok:=s.repo.(atomicStateRepository)
 if !ok { return nil,result,fmt.Errorf("treasure hunt: atomic stop unavailable") }
 state,err:=repo.MutateTreasureHuntState(ctx,charID,func(state *State) error {
  result=StopResult{}
  r:=state.PendingRoll
  if r==nil { return nil }
  event,err:=state.CellEventID(r.Destination)
  if err!=nil{return err}
  if r.Destination==BoardCellCount || r.Reward!=nil {return fmt.Errorf("treasure hunt: reward callback not wired")}
  if err:=resolveSupportedStop(state);err!=nil{return err}
  switch event {
  case 3: result.Event=3
  case 11: result=StopResult{9,state.AtGridNum}
  case 15: result=StopResult{13,state.AtGridNum}
  case 16,17,18,19: result.Event=event-2
  default: return fmt.Errorf("treasure hunt: unsupported callback")
  }
  return nil
 })
 if err!=nil{return nil,StopResult{},err}
 return state,result,nil
}
