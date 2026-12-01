// Open-sourced by BaoLT

package lotto

import (
	"context"
	"testing"

	domainitem "mcgame-server/internal/domain/item"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fakeGameData struct {
	byType    map[int][]*models.PlanTemplate
	items     map[int]*models.ItemTemplateTemplate
	equipment map[int]*models.EquiptTemplateTemplate
}

func (g *fakeGameData) PlansByType(t int) []*models.PlanTemplate { return g.byType[t] }
func (g *fakeGameData) GetItem(id int) *models.ItemTemplateTemplate { return g.items[id] }
func (g *fakeGameData) GetEquipment(id int) *models.EquiptTemplateTemplate { return g.equipment[id] }

type fakeChars struct {
	gold int64
}

func (c *fakeChars) FindByID(ctx context.Context, id int64) (*domainchar.Character, error) {
	return &domainchar.Character{ID: id, Gold: c.gold}, nil
}

func (c *fakeChars) Update(ctx context.Context, ch *domainchar.Character) error {
	c.gold = ch.Gold
	return nil
}

func newDrawService(gold int64) (*Service, *fakeChars) {
	svc := NewService(newFakeRepo(), zap.NewNop())
	svc.SetGameData(&fakeGameData{byType: map[int][]*models.PlanTemplate{
		1: {{ID: 101, Ti: 29, Ii: 5, N: 1, Q: 0, B: 1, R: 1.0}},
		2: {{ID: 201, Ti: 19, Ii: 900, N: 1, Q: 2, B: 0, R: 0.5}},
		3: {{ID: 301, Ti: 29, Ii: 7, N: 3, Q: 0, B: 1, R: 0.2}},
	}})
	chars := &fakeChars{gold: gold}
	svc.SetCharRepository(chars)
	return svc, chars
}

const drawChar = int64(1)

func TestDraw_FreeType1SingleUntilQuotaThenCharges(t *testing.T) {
	svc, chars := newDrawService(1000)
	ctx := context.Background()

	for i := 0; i < freeWishDailyMax; i++ {
		if _, err := svc.Draw(ctx, drawChar, 1, 1); err != nil {
			t.Fatalf("free draw %d: %v", i, err)
		}
	}
	if chars.gold != 1000 {
		t.Fatalf("gold spent during free quota: %d, want 1000", chars.gold)
	}

	if _, err := svc.Draw(ctx, drawChar, 1, 1); err != nil {
		t.Fatalf("paid draw after quota: %v", err)
	}
	if chars.gold != 1000-lottoGoldCost[1][1] {
		t.Fatalf("gold after first paid single = %d, want %d", chars.gold, 1000-lottoGoldCost[1][1])
	}

	lottoLen, _ := svc.BagLengths(ctx, drawChar)
	if lottoLen != freeWishDailyMax+1 {
		t.Fatalf("bag len = %d, want %d", lottoLen, freeWishDailyMax+1)
	}
}

func TestDraw_InvalidNumRejected(t *testing.T) {
	svc, chars := newDrawService(2000)
	if _, err := svc.Draw(context.Background(), drawChar, 2, 0); err != ErrLottoInvalidNum {
		t.Fatalf("num 0 should be ErrLottoInvalidNum, got %v", err)
	}
	if _, err := svc.Draw(context.Background(), drawChar, 2, 3); err != ErrLottoInvalidNum {
		t.Fatalf("num 3 should be ErrLottoInvalidNum, got %v", err)
	}
	if chars.gold != 2000 {
		t.Fatalf("invalid-num draw mutated gold: %d", chars.gold)
	}
}

func TestDraw_ChargesBundleAndDepositsNum(t *testing.T) {
	svc, chars := newDrawService(2000)
	ctx := context.Background()

	bag, err := svc.Draw(ctx, drawChar, 2, 10)
	if err != nil {
		t.Fatalf("Draw type2 x10: %v", err)
	}
	if len(bag) != 10 {
		t.Fatalf("x10 deposited %d entries, want 10", len(bag))
	}
	if chars.gold != 2000-lottoGoldCost[2][10] {
		t.Fatalf("gold after x10 = %d, want %d", chars.gold, 2000-lottoGoldCost[2][10])
	}
	if bag[0].(map[string]any)["ti"] != "19" {
		t.Fatalf("type2 entry ti = %v, want 19", bag[0].(map[string]any)["ti"])
	}
}

func TestDraw_InsufficientGoldDoesNotDeposit(t *testing.T) {
	svc, chars := newDrawService(10)
	ctx := context.Background()

	if _, err := svc.Draw(ctx, drawChar, 3, 1); err != ErrLottoInsufficient {
		t.Fatalf("expected ErrLottoInsufficient, got %v", err)
	}
	if chars.gold != 10 {
		t.Fatalf("gold mutated on failed draw: %d", chars.gold)
	}
	lottoLen, _ := svc.BagLengths(ctx, drawChar)
	if lottoLen != 0 {
		t.Fatalf("failed draw deposited %d entries, want 0", lottoLen)
	}
}

func TestDraw_InvalidTypeRejected(t *testing.T) {
	svc, _ := newDrawService(1000)
	ctx := context.Background()
	if _, err := svc.Draw(ctx, drawChar, 4, 1); err != ErrLottoInvalidType {
		t.Fatalf("type 4 should be ErrLottoInvalidType, got %v", err)
	}
	if _, err := svc.Draw(ctx, drawChar, 0, 1); err != ErrLottoInvalidType {
		t.Fatalf("type 0 should be ErrLottoInvalidType, got %v", err)
	}
}

func TestGetLottoData_GridByType(t *testing.T) {
	svc, _ := newDrawService(0)
	data, err := svc.GetLottoData(context.Background(), drawChar)
	if err != nil {
		t.Fatalf("GetLottoData: %v", err)
	}
	award, ok := data["lottoAward"].([]any)
	if !ok || len(award) != lottoDisplayTypes {
		t.Fatalf("lottoAward shape wrong: %#v", data["lottoAward"])
	}
	type1 := award[0].([]any)
	if len(type1) != 1 || type1[0] != int64(101) {
		t.Fatalf("type1 grid = %#v, want [101]", type1)
	}
	if _, ok := data["highestAwardArr"].([]any); !ok {
		t.Fatalf("highestAwardArr missing/wrong: %#v", data["highestAwardArr"])
	}
}

func TestAddToBag_RejectsPastCap(t *testing.T) {
	svc := NewService(newFakeRepo(), zap.NewNop())
	ctx := context.Background()
	state, _ := svc.loadState(ctx, drawChar)
	for i := 0; i < lottoBagCap; i++ {
		state.Lotto = append(state.Lotto, LottoEntry{Ti: "29", Ii: "5", N: 1, B: 1, Q: "0"})
	}
	if err := svc.saveState(ctx, drawChar, state); err != nil {
		t.Fatalf("seed full bag: %v", err)
	}
	if err := svc.AddToBag(ctx, drawChar, BagLotto, LottoEntry{Ti: "29", Ii: "5", N: 1, B: 1, Q: "0"}); err != ErrLottoBagFull {
		t.Fatalf("AddToBag past cap = %v, want ErrLottoBagFull", err)
	}
}

func TestDraw_FreeQuotaResetsOnNewDay(t *testing.T) {
	svc, chars := newDrawService(1000)
	ctx := context.Background()
	for i := 0; i < freeWishDailyMax; i++ {
		if _, err := svc.Draw(ctx, drawChar, 1, 1); err != nil {
			t.Fatalf("free draw: %v", err)
		}
	}
	state, _ := svc.loadState(ctx, drawChar)
	state.FreeWishDay = "2000-01-01"
	_ = svc.saveState(ctx, drawChar, state)

	if _, err := svc.Draw(ctx, drawChar, 1, 1); err != nil {
		t.Fatalf("draw after day rollover: %v", err)
	}
	if chars.gold != 1000 {
		t.Fatalf("quota did not reset; gold spent: %d", chars.gold)
	}
}

func TestDraw_ZeroWeightPlansAreNeverSelected(t *testing.T) {
	svc, _ := newDrawService(1000)
	svc.SetGameData(&fakeGameData{byType: map[int][]*models.PlanTemplate{
		1: {
			{ID: 100, Ti: 29, Ii: 999, N: 1, R: 0},
			{ID: 101, Ti: 29, Ii: 5, N: 1, R: 2},
		},
	}})
	for i := 0; i < 100; i++ {
		plan := svc.rollPlan(svc.gameData.PlansByType(1))
		if plan == nil || plan.ID != 101 {
			t.Fatalf("roll selected zero-weight plan: %#v", plan)
		}
	}
}

func TestDraw_AllZeroWeightsRejectedBeforeCharging(t *testing.T) {
	svc, chars := newDrawService(1000)
	svc.SetGameData(&fakeGameData{byType: map[int][]*models.PlanTemplate{
		2: {
			{ID: 201, Ti: 19, Ii: 900, N: 1, R: 0},
			{ID: 202, Ti: 19, Ii: 901, N: 1, R: -1},
		},
	}})
	if _, err := svc.Draw(context.Background(), drawChar, 2, 1); err != ErrLottoNoPool {
		t.Fatalf("all-zero-weight pool should be rejected, got %v", err)
	}
	if chars.gold != 1000 {
		t.Fatalf("gold changed for invalid pool: %d", chars.gold)
	}
	lottoLen, _ := svc.BagLengths(context.Background(), drawChar)
	if lottoLen != 0 {
		t.Fatalf("invalid pool deposited %d entries", lottoLen)
	}
}

func TestPositiveWeightPlans_RejectInvalidWeightsAndQuantities(t *testing.T) {
	got := positiveWeightPlans([]*models.PlanTemplate{
		nil,
		{ID: 1, R: 0, N: 1},
		{ID: 2, R: 2, N: 0},
		{ID: 3, R: 2, N: -1},
		{ID: 4, R: 2, N: 0.5},
		{ID: 5, R: 2, N: 1.5},
		{ID: 6, R: 0.5, N: 1},
	})
	if len(got) != 1 || got[0].ID != 6 {
		t.Fatalf("positiveWeightPlans = %#v, want only ID 6", got)
	}
}

func TestDraw_InvalidQuantitiesRejectedBeforeCharging(t *testing.T) {
	svc, chars := newDrawService(1000)
	svc.SetGameData(&fakeGameData{byType: map[int][]*models.PlanTemplate{
		2: {
			{ID: 201, Ti: 19, Ii: 900, N: 0, R: 1},
			{ID: 202, Ti: 19, Ii: 901, N: -1, R: 2},
		},
	}})
	if _, err := svc.Draw(context.Background(), drawChar, 2, 1); err != ErrLottoNoPool {
		t.Fatalf("invalid-quantity pool should be rejected, got %v", err)
	}
	if chars.gold != 1000 {
		t.Fatalf("gold changed for invalid-quantity pool: %d", chars.gold)
	}
	lottoLen, _ := svc.BagLengths(context.Background(), drawChar)
	if lottoLen != 0 {
		t.Fatalf("invalid-quantity pool deposited %d entries", lottoLen)
	}
}

func TestPlanToEntry_PreservesZeroQuantity(t *testing.T) {
	entry := planToEntry(&models.PlanTemplate{ID: 300, Ti: 29, Ii: 5, N: 0, R: 1})
	if entry.N != 0 {
		t.Fatalf("planToEntry changed zero quantity to %d", entry.N)
	}
}


func TestValidateBagGrantTemplate_RequiresExistingCanonicalTemplate(t *testing.T) {
	gameData := &fakeGameData{
		items: map[int]*models.ItemTemplateTemplate{
			5938: {},
		},
		equipment: map[int]*models.EquiptTemplateTemplate{
			1832: {},
		},
	}
	tests := []struct {
		name       string
		templateID int
		itemType   domainitem.ItemType
		wantErr    bool
	}{
		{name: "existing item", templateID: 5938, itemType: domainitem.ItemTypeConsumable},
		{name: "missing item 5939", templateID: 5939, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 5940", templateID: 5940, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 5941", templateID: 5941, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 5942", templateID: 5942, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60901", templateID: 60901, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60902", templateID: 60902, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60903", templateID: 60903, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60904", templateID: 60904, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60905", templateID: 60905, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60906", templateID: 60906, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60907", templateID: 60907, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60908", templateID: 60908, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60909", templateID: 60909, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60910", templateID: 60910, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60911", templateID: 60911, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "missing item 60912", templateID: 60912, itemType: domainitem.ItemTypeConsumable, wantErr: true},
		{name: "existing equipment", templateID: 1832, itemType: domainitem.ItemTypeEquipment},
		{name: "missing equipment 1833", templateID: 1833, itemType: domainitem.ItemTypeEquipment, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateBagGrantTemplate(gameData, tt.templateID, tt.itemType)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateBagGrantTemplate error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateBagGrantTemplate_RejectsNilGameData(t *testing.T) {
	if err := validateBagGrantTemplate(nil, 5939, domainitem.ItemTypeConsumable); err == nil {
		t.Fatal("nil game data must not allow an unverified reward template")
	}
}
