package treasurehunt

import (
 "context"
 "errors"
 "testing"
 "time"
)

func TestWaitPenaltyDeadline(t *testing.T) {
 if err := waitPenaltyDeadline(context.Background(), time.Now().Add(-time.Second)); err != nil { t.Fatal(err) }
 ctx, cancel := context.WithCancel(context.Background())
 cancel()
 if err := waitPenaltyDeadline(ctx, time.Now().Add(time.Hour)); !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
}
