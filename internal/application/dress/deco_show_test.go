package dress

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"mcgame-server/internal/application/activity"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type relicTestGameData struct {
	stubDecoHoleGameData
	shows map[int]*models.DecoShowTemplate
}

func (s *relicTestGameData) GetDecoShow(id int) *models.DecoShowTemplate {
	return s.shows[id]
}

type relicTestVIP struct {
	total int64
}

func (s *relicTestVIP) ChangePMExp(
	ctx context.Context,
	charID int64,
	delta int64,
) (*activity.PMExpChange, error) {
	s.total += delta
	return &activity.PMExpChange{}, nil
}

func TestRelicActivationAndEquipment(t *testing.T) {
	ctx := context.Background()

	char := domainchar.NewCharacter(uuid.New(), "RelicTest", 1, 0)
	char.ID = 2001
	char.Gold = 1000

	svc, repo := newDecoHoleSvc(char, nil, nil, 1)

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

	vip := &relicTestVIP{}
	svc.SetPMExperienceService(vip)

	svc.SetTransactionRunner(func(
		ctx context.Context,
		id int64,
		fn func(context.Context) error,
	) error {
		return fn(ctx)
	})

	if _, err := svc.ChangeDecoShow(ctx, char.ID, 1, 1, "equip"); err == nil {
		t.Fatal("equipped inactive relic")
	}

	if _, err := svc.ActivateDecoShow(ctx, char.ID, 1, 2); err == nil {
		t.Fatal("accepted incorrect position")
	}

	result, err := svc.ActivateDecoShow(ctx, char.ID, 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	if result.SpentGold != 188 || repo.char.Gold != 812 || vip.total != 188 {
		t.Fatal("incorrect gold or VIP experience")
	}

	result, err = svc.ActivateDecoShow(ctx, char.ID, 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	if result.SpentGold != 0 || repo.char.Gold != 812 || vip.total != 188 {
		t.Fatal("duplicate activation charged gold")
	}

	state, err := svc.ChangeDecoShow(ctx, char.ID, 1, 1, "equip")
	if err != nil {
		t.Fatal(err)
	}

	if state.Positions[1].Did != 1 || state.Positions[1].IsShow != 1 {
		t.Fatal("equipment failed")
	}

	state, err = svc.ChangeDecoShow(ctx, char.ID, 0, 1, "hide")
	if err != nil {
		t.Fatal(err)
	}

	if state.Positions[1].Did != 1 || state.Positions[1].IsShow != 0 {
		t.Fatal("hide failed")
	}

	state, err = svc.ChangeDecoShow(ctx, char.ID, 0, 1, "show")
	if err != nil {
		t.Fatal(err)
	}

	if state.Positions[1].IsShow != 1 {
		t.Fatal("show failed")
	}

	state, err = svc.ChangeDecoShow(ctx, char.ID, 1, 1, "unequip")
	if err != nil {
		t.Fatal(err)
	}

	shows, err := decoActivatedShows(state.Positions[1])
	if err != nil {
		t.Fatal(err)
	}

	if state.Positions[1].Did != 0 || shows["1"] != 1 {
		t.Fatal("unequip removed permanent activation")
	}
}
