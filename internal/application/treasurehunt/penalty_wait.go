package treasurehunt

import (
 "context"
 "fmt"
 "time"
)

// WaitPenaltyExpiry waits within the caller's session lifetime.
// The caller owns cancellation and notification; no detached goroutine is created.
func (s *Service) WaitPenaltyExpiry(ctx context.Context, charID int64, expectedID, expiresAt string) (*State, bool, error) {
 if ctx == nil || expectedID == "" || charID <= 0 {
  return nil, false, fmt.Errorf("treasure hunt: invalid penalty wait")
 }
 deadline, err := time.Parse(time.RFC3339Nano, expiresAt)
 if err != nil { return nil, false, err }
 if err := waitPenaltyDeadline(ctx, deadline); err != nil { return nil, false, err }
 return s.ExpirePenaltyAtomic(ctx, charID, expectedID, time.Now())
}

func waitPenaltyDeadline(ctx context.Context, deadline time.Time) error {
 if err := ctx.Err(); err != nil { return err }
 timer := time.NewTimer(time.Until(deadline))
 defer timer.Stop()
 select {
 case <-ctx.Done():
  return ctx.Err()
 case <-timer.C:
  return ctx.Err()
 }
}
