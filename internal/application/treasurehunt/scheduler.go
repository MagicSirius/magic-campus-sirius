package treasurehunt

import (
	"context"
	"fmt"
	"time"
)

type PeriodFinalizer interface {
	FinalizeExpiredTreasureHuntPeriods(
		context.Context,
		time.Time,
	) error
}

type Scheduler struct {
	recoverResults func(context.Context) error

	reconcile func(context.Context) error

	repo     PeriodFinalizer
	interval time.Duration
	onError  func(error)
}

func NewScheduler(
	repo PeriodFinalizer,
	interval time.Duration,
	onError func(error),
) *Scheduler {
	if interval <= 0 {
		interval = time.Minute
	}

	return &Scheduler{
		repo:     repo,
		interval: interval,
		onError:  onError,
	}
}

func (s *Scheduler) WithEncounterRecovery(
	recoverResults func(context.Context) error,
) *Scheduler {
	s.recoverResults = recoverResults
	return s
}

func (s *Scheduler) WithReconciler(
	reconcile func(context.Context) error,
) *Scheduler {
	s.reconcile = reconcile
	return s
}

func (s *Scheduler) Tick(
	ctx context.Context,
	now time.Time,
) error {
	if s == nil || s.repo == nil {
		return fmt.Errorf(
			"treasure hunt: scheduler unavailable",
		)
	}

	if s.recoverResults != nil {
		if err := s.recoverResults(ctx); err != nil {
			return fmt.Errorf(
				"treasure hunt: encounter recovery failed: %w",
				err,
			)
		}
	}

	if err := s.repo.FinalizeExpiredTreasureHuntPeriods(ctx, now); err != nil {
		return err
	}

	if s.reconcile != nil {
		return s.reconcile(ctx)
	}

	return nil
}

func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	execute := func() {
		if err := s.Tick(ctx, time.Now()); err != nil {
			if s.onError != nil {
				s.onError(err)
			}
		}
	}

	if ctx.Err() != nil {
		return
	}

	execute()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			execute()
		}
	}
}
