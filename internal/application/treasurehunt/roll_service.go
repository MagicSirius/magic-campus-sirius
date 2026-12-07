package treasurehunt

import (
 "context"
 "fmt"
 "time"
)

// ReserveRollAtomic commits the daily allowance, die debit and pending roll
// together. It is intentionally not exposed to the client until resolution exists.
func (s *Service) ReserveRollAtomic(ctx context.Context, charID int64, kind string, selected int, now time.Time) (*State,error) {
 if s == nil || s.repo == nil || charID <= 0 { return nil,fmt.Errorf("treasure hunt: invalid roll request") }
 repo,ok:=s.repo.(atomicStateRepository)
 if !ok { return nil,fmt.Errorf("treasure hunt: atomic roll repository unavailable") }
 return repo.MutateTreasureHuntState(ctx,charID,func(state *State) error {
  if err:=state.ApplyDailyReset(now); err!=nil { return err }
  _,err:=state.ReserveRoll(kind,selected)
  return err
 })
}
