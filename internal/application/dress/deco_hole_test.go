// Open-sourced by BaoLT

package dress

import (
	"context"
	"errors"
	"math/rand"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
)

type stubDecoHoleFeatureRepo struct {
	saveErr error
	state   *domainfeature.CharacterFeatureState
}

func (r *stubDecoHoleFeatureRepo) ListCharacterFeatureStates(_ context.Context, _ int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.state != nil {
		return []*domainfeature.CharacterFeatureState{r.state}, nil
	}
	return nil, nil
}

func (r *stubDecoHoleFeatureRepo) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	if r.saveErr == nil {
		r.state = state
	}
	return r.saveErr
}

type stubDecoHoleCharRepo struct {
	char        *domainchar.Character
	updateErr   error
	updateCount int
}

func (r *stubDecoHoleCharRepo) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	return r.char, nil
}

func (r *stubDecoHoleCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.updateCount++
	if r.updateErr != nil {
		return r.updateErr
	}
	r.char = c
	return nil
}

type stubDecoHoleGameData struct {
	templates map[int]*models.DecoHoleTemplate
}

func (s *stubDecoHoleGameData) GetDecoHole(id int) *models.DecoHoleTemplate {
	return s.templates[id]
}

func newDecoHoleSvc(char *domainchar.Character, templates map[int]*models.DecoHoleTemplate, updateErr error, seed int64) (*DecoHoleService, *stubDecoHoleCharRepo) {
	charRepo := &stubDecoHoleCharRepo{char: char, updateErr: updateErr}
	svc := &DecoHoleService{
		featureRepo: &stubDecoHoleFeatureRepo{},
		charRepo:    charRepo,
		gameDataMgr: &stubDecoHoleGameData{templates: templates},
		logger:      zap.NewNop(),
		rng:         rand.New(rand.NewSource(seed)),
	}
	return svc, charRepo
}

func TestDecoHoleService_SuccessfulUpgrade_DeductsCurrencyAndAdvancesState(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 2001
	char.DecoSilver = 100
	char.MoneyBind = 100

	templates := map[int]*models.DecoHoleTemplate{
		1: {ID: 1, CostNum: 10, CostSil: 20, Rate: 80, NextID: 2, Level: 1},
		2: {ID: 2, Level: 2},
	}
	svc, charRepo := newDecoHoleSvc(char, templates, nil, 0)

	result, err := svc.AddDecoHoleLevel(context.Background(), char.ID, 1)
	if err != nil {
		t.Fatalf("AddDecoHoleLevel() error = %v", err)
	}
	if result.SpentDecoSilver != 10 {
		t.Fatalf("SpentDecoSilver = %d, want 10", result.SpentDecoSilver)
	}
	if result.SpentMoneyBind != 20 || result.MoneyBindAfter != 80 {
		t.Fatalf("bound silver cost incorrect: %+v", result)
	}
	if result.DecoSilverAfter != 90 {
		t.Fatalf("DecoSilverAfter = %d, want 90", result.DecoSilverAfter)
	}
	if charRepo.updateCount != 1 {
		t.Fatalf("charRepo.Update calls = %d, want 1", charRepo.updateCount)
	}
	hole := result.State.Positions[1]
	if hole.Hid != 2 {
		t.Fatalf("hid = %d, want 2 after upgrade", hole.Hid)
	}
	if hole.ShowLvl != 1 {
		t.Fatalf("showLvl = %d, want 1 after upgrade", hole.ShowLvl)
	}
}

func TestDecoHoleService_RngFail_DeductsCurrencyDoesNotChangeHid(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 2002
	char.DecoSilver = 100
	char.MoneyBind = 100

	templates := map[int]*models.DecoHoleTemplate{
		1: {ID: 1, CostNum: 10, CostSil: 20, Rate: 80, NextID: 2, Level: 1},
		2: {ID: 2, Level: 2},
	}
	svc, charRepo := newDecoHoleSvc(char, templates, nil, 1)

	result, err := svc.AddDecoHoleLevel(context.Background(), char.ID, 1)
	if err != nil {
		t.Fatalf("AddDecoHoleLevel() error = %v", err)
	}
	if result.SpentDecoSilver != 10 {
		t.Fatalf("SpentDecoSilver = %d, want 10 on rng-fail", result.SpentDecoSilver)
	}
	if result.State.Positions[1].Hid != 1 {
		t.Fatalf("hid = %d, want 1 (unchanged on rng-fail)", result.State.Positions[1].Hid)
	}
	if charRepo.updateCount != 1 {
		t.Fatalf("charRepo.Update calls = %d, want 1 on rng-fail", charRepo.updateCount)
	}
}

func TestDecoHoleService_RngFail_PropagatesUpdateError(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 2003
	char.DecoSilver = 100
	char.MoneyBind = 100

	dbErr := errors.New("db timeout")
	templates := map[int]*models.DecoHoleTemplate{
		1: {ID: 1, CostNum: 10, CostSil: 20, Rate: 80, NextID: 2, Level: 1},
		2: {ID: 2, Level: 2},
	}
	svc, _ := newDecoHoleSvc(char, templates, dbErr, 1)

	_, err := svc.AddDecoHoleLevel(context.Background(), char.ID, 1)
	if err == nil {
		t.Fatal("expected error when charRepo.Update fails on rng-fail path, got nil")
	}
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want wrapping %v", err, dbErr)
	}
}

func TestDecoHoleService_InsufficientBalance_ReturnsErrNoUpdate(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 2004
	char.DecoSilver = 5
	char.MoneyBind = 100

	templates := map[int]*models.DecoHoleTemplate{
		1: {ID: 1, CostNum: 10, CostSil: 20, Rate: 80, NextID: 2, Level: 1},
		2: {ID: 2, Level: 2},
	}
	svc, charRepo := newDecoHoleSvc(char, templates, nil, 0)

	_, err := svc.AddDecoHoleLevel(context.Background(), char.ID, 1)
	if !errors.Is(err, ErrDecoHoleInsufficientSil) {
		t.Fatalf("error = %v, want ErrDecoHoleInsufficientSil", err)
	}
	if charRepo.updateCount != 0 {
		t.Fatalf("charRepo.Update calls = %d, want 0 on insufficient balance", charRepo.updateCount)
	}
}

func TestDecoHoleService_MaxLevel_ReturnsUnchangedNoDeduction(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 2005
	char.DecoSilver = 100
	char.MoneyBind = 100

	templates := map[int]*models.DecoHoleTemplate{
		1: {ID: 1, CostNum: 10, CostSil: 20, Rate: 80, NextID: 0, Level: 99},
	}
	svc, charRepo := newDecoHoleSvc(char, templates, nil, 0)

	result, err := svc.AddDecoHoleLevel(context.Background(), char.ID, 1)
	if err != nil {
		t.Fatalf("AddDecoHoleLevel() error = %v; want nil at max level", err)
	}
	if result.SpentDecoSilver != 0 {
		t.Fatalf("SpentDecoSilver = %d, want 0 at max level", result.SpentDecoSilver)
	}
	if char.DecoSilver != 100 {
		t.Fatalf("DecoSilver = %d, want 100 unchanged at max level", char.DecoSilver)
	}
	if charRepo.updateCount != 0 {
		t.Fatalf("charRepo.Update calls = %d, want 0 at max level", charRepo.updateCount)
	}
}

func TestDecoHoleService_InsufficientBoundSilver(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 2006
	char.DecoSilver = 100
	char.MoneyBind = 19
	svc, repo := newDecoHoleSvc(char, map[int]*models.DecoHoleTemplate{
		1: {ID: 1, CostNum: 10, CostSil: 20, Rate: 100, NextID: 2, Level: 1},
		2: {ID: 2, Level: 2},
	}, nil, 0)
	_, err := svc.AddDecoHoleLevel(context.Background(), char.ID, 1)
	if !errors.Is(err, ErrDecoHoleInsufficientSil) || repo.updateCount != 0 || char.DecoSilver != 100 || char.MoneyBind != 19 {
		t.Fatalf("insufficient bound silver must not charge: %v", err)
	}
}

func TestDecoHoleService_TransactionRollsBackOnStateError(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 2007
	char.DecoSilver = 100
	char.MoneyBind = 100
	svc, repo := newDecoHoleSvc(char, map[int]*models.DecoHoleTemplate{
		1: {ID: 1, CostNum: 10, CostSil: 20, Rate: 100, NextID: 2, Level: 1},
		2: {ID: 2, Level: 2},
	}, nil, 0)
	saveErr := errors.New("state write failed")
	svc.featureRepo = &stubDecoHoleFeatureRepo{saveErr: saveErr}
	called := false
	svc.SetTransactionRunner(func(ctx context.Context, id int64, fn func(context.Context) error) error {
		called = true
		if id != char.ID {
			t.Fatalf("wrong transaction character: %d", id)
		}
		before := *repo.char
		err := fn(ctx)
		if err != nil {
			*repo.char = before
		}
		return err
	})
	result, err := svc.AddDecoHoleLevel(context.Background(), char.ID, 1)
	if !called || !errors.Is(err, saveErr) || result != nil {
		t.Fatalf("expected transaction failure, got result=%v err=%v", result, err)
	}
	if repo.updateCount != 1 || repo.char.DecoSilver != 100 || repo.char.MoneyBind != 100 {
		t.Fatal("simulated rollback did not restore both balances")
	}
}

func TestDecoHoleTenTimes(t *testing.T) {
	for _, tc := range []struct {
		name         string
		vip          int
		expired      bool
		balance      int64
		rate         int
		startLevel   int
		wantAttempts int
		wantError    bool
	}{
		{"ten successes", 3, false, 1000, 100, 1, 10, false},
		{"ten failures", 3, false, 1000, 0, 1, 10, false},
		{"partial balance", 3, false, 45, 100, 1, 2, false},
		{"max level", 3, false, 1000, 100, 49, 1, false},
		{"vip two", 2, false, 1000, 100, 1, 0, true},
		{"expired vip", 3, true, 1000, 100, 1, 0, true},
		{"no funds", 3, false, 19, 100, 1, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
			char.ID = 2010
			char.VIPType = tc.vip
			expiry := time.Now().Add(time.Hour)
			if tc.expired {
				expiry = time.Now().Add(-time.Hour)
			}
			char.VIPExpiresAt = &expiry
			char.DecoSilver = 1000
			char.MoneyBind = tc.balance
			templates := map[int]*models.DecoHoleTemplate{}
			for level := tc.startLevel; level <= 50; level++ {
				id := level - tc.startLevel + 1
				templates[id] = &models.DecoHoleTemplate{ID: int64(id), Level: float64(level), NextID: float64(id + 1), CostNum: 10, CostSil: 20, Rate: float64(tc.rate)}
			}
			svc, repo := newDecoHoleSvc(char, templates, nil, 0)
			svc.SetTransactionRunner(func(ctx context.Context, _ int64, fn func(context.Context) error) error { return fn(ctx) })
			result, err := svc.AddDecoHoleLevelTenTimes(context.Background(), char.ID, 1)
			if (err != nil) != tc.wantError {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.updateCount != tc.wantAttempts || char.DecoSilver != 1000-10*tc.wantAttempts || char.MoneyBind != tc.balance-int64(20*tc.wantAttempts) {
				t.Fatal("incorrect attempts or balances")
			}
			if tc.wantError {
				return
			}
			if result.SpentDecoSilver != int64(10*tc.wantAttempts) || result.SpentMoneyBind != int64(20*tc.wantAttempts) {
				t.Fatal("incorrect aggregate costs")
			}
			wantID := int64(1)
			if tc.rate == 100 {
				wantID += int64(tc.wantAttempts)
			}
			if result.State.Positions[1].Hid != wantID {
				t.Fatal("incorrect final hole")
			}
		})
	}
}

func (s *stubDecoHoleGameData) GetDecoRune(id int) *models.DecoRuneTemplate {
	return &models.DecoRuneTemplate{}
}
