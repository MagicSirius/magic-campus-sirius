package dress

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"mcgame-server/internal/application/activity"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type failingRelicVIP struct {
	err error
}

func (s *failingRelicVIP) ChangePMExp(
	ctx context.Context,
	charID int64,
	delta int64,
) (*activity.PMExpChange, error) {
	return nil, s.err
}

func TestRelicPurchaseTransactionFailure(t *testing.T) {
	ctx := context.Background()

	char := domainchar.NewCharacter(
		uuid.New(), "RelicRollback", 1, 0,
	)
	char.ID = 2002
	char.Gold = 1000

	svc, _ := newDecoHoleSvc(char, nil, nil, 1)

	svc.gameDataMgr = &relicTestGameData{
		shows: map[int]*models.DecoShowTemplate{
			1: {
				ID:         1,
				Position:   1,
				ActiveGold: 188,
				T:          1,
			},
		},
	}

	sentinel := errors.New("VIP persistence failed")

	svc.SetPMExperienceService(
		&failingRelicVIP{err: sentinel},
	)

	calls := 0

	svc.SetTransactionRunner(func(
		ctx context.Context,
		id int64,
		fn func(context.Context) error,
	) error {
		calls++

		if id != char.ID {
			t.Fatal("incorrect transaction character")
		}

		return fn(ctx)
	})

	result, err := svc.ActivateDecoShow(
		ctx, char.ID, 1, 1,
	)

	if calls != 1 {
		t.Fatal("transaction runner not invoked")
	}

	if result != nil || !errors.Is(err, sentinel) {
		t.Fatalf("unexpected result=%v error=%v", result, err)
	}
}
