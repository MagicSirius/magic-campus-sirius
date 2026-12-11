package treasurehunt

import (
	"context"
	"testing"
	"time"
)

type schedulerTestRepo struct {
	calls chan time.Time
}

func (r *schedulerTestRepo) FinalizeExpiredTreasureHuntPeriods(
	ctx context.Context,
	now time.Time,
) error {
	r.calls <- now
	return nil
}

func TestSchedulerStartupAndShutdown(t *testing.T) {
	repo := &schedulerTestRepo{
		calls: make(chan time.Time, 10),
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	scheduler := NewScheduler(repo, time.Hour, nil)
	done := make(chan struct{})

	go func() {
		defer close(done)
		scheduler.Run(ctx)
	}()

	select {
	case <-repo.calls:
	case <-time.After(2 * time.Second):
		t.Fatal("startup finalization did not run")
	}

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("scheduler did not stop")
	}
}
