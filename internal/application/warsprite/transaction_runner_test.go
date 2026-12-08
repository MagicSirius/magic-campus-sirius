package warsprite

import (
	"context"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainwsp "mcgame-server/internal/domain/warsprite"
)

func TestUpgradeUsesTransactionRunnerAndPropagatesFailure(t *testing.T) {
	char := &domainchar.Character{ID: 77, WarSprite: 350}
	svc, repo, _ := newSvc(t, char)
	calls := 0
	sentinel := errors.New("transaction commit rejected")
	svc.SetTransactionRunner(func(ctx context.Context, id int64, fn func(context.Context) error) error {
		calls++
		if id != 77 { t.Fatalf("transaction character ID = %d, want 77", id) }
		if err := fn(ctx); err != nil { return err }
		return sentinel
	})
	result, err := svc.Upgrade(context.Background(), 77, domainwsp.KindWarSprite, 1, false)
	if calls != 1 { t.Fatalf("transaction runner called %d times, want 1", calls) }
	if result != nil || !errors.Is(err, sentinel) { t.Fatalf("result=%v err=%v, want nil and commit failure", result, err) }
	if char.WarSprite != 0 || repo.state == nil {
		t.Fatalf("test runner should observe in-transaction mutation before simulating commit rejection; balance=%d state=%v", char.WarSprite, repo.state)
	}
}

func TestUpgradeTransactionRunnerNotCalledForInvalidRequest(t *testing.T) {
	char := &domainchar.Character{ID: 77, WarSprite: 350}
	svc, _, _ := newSvc(t, char)
	calls := 0
	svc.SetTransactionRunner(func(ctx context.Context, id int64, fn func(context.Context) error) error {
		calls++
		return fn(ctx)
	})
	_, err := svc.Upgrade(context.Background(), 77, domainwsp.KindWarSprite, 9, false)
	if !errors.Is(err, domainwsp.ErrInvalidIndex) { t.Fatalf("error=%v, want invalid index", err) }
	if calls != 0 { t.Fatalf("invalid request invoked transaction %d times", calls) }
}
