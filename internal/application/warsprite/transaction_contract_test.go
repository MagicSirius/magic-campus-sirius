package warsprite

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/application/activity"
	domainchar "mcgame-server/internal/domain/character"
	domainwsp "mcgame-server/internal/domain/warsprite"
)

type failingDiamondGrant struct { err error; spent int64 }

func (g *failingDiamondGrant) ChangePMExp(_ context.Context, _ int64, delta int64) (*activity.PMExpChange, error) {
	g.spent = delta
	return nil, g.err
}

func TestTransactionContractDiamondFailure(t *testing.T) {
	char := &domainchar.Character{ID: 7, Gold: 5000}
	svc, repo, _ := newSvc(t, char)
	failure := errors.New("diamond grant failed")
	grant := &failingDiamondGrant{err: failure}
	svc.SetPMExperienceService(grant)
	svc.SetTransactionRunner(func(ctx context.Context, id int64, fn func(context.Context) error) error {
		if id != 7 { t.Fatalf("wrong character: %d", id) }
		oldGold, oldState := char.Gold, repo.state
		err := fn(ctx)
		if err != nil { char.Gold, repo.state = oldGold, oldState }
		return err
	})
	result, err := svc.Upgrade(context.Background(), 7, domainwsp.KindWarSprite, 1, true)
	if result != nil || !errors.Is(err, failure) || grant.spent != 350 || char.Gold != 5000 || repo.state != nil {
		t.Fatalf("unexpected transaction outcome: result=%v err=%v spent=%d gold=%d state=%v", result, err, grant.spent, char.Gold, repo.state)
	}
}

func TestTransactionContractCommitFailure(t *testing.T) {
	char := &domainchar.Character{ID: 7, WarSprite: 350}
	svc, repo, _ := newSvc(t, char)
	failure := errors.New("commit failed")
	svc.SetTransactionRunner(func(ctx context.Context, _ int64, fn func(context.Context) error) error {
		oldBalance, oldState := char.WarSprite, repo.state
		if err := fn(ctx); err != nil { return err }
		char.WarSprite, repo.state = oldBalance, oldState
		return failure
	})
	result, err := svc.Upgrade(context.Background(), 7, domainwsp.KindWarSprite, 1, false)
	if result != nil || !errors.Is(err, failure) || char.WarSprite != 350 || repo.state != nil {
		t.Fatalf("unexpected commit failure outcome: result=%v err=%v", result, err)
	}
}
