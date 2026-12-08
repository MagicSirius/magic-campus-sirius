// Open-sourced by BaoLT

package prs

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"testing"
	"time"

	"mcgame-server/internal/application/activity"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func newCollectService(t *testing.T, char *domainchar.Character) (*Service, *fakeCharRepo) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raw := make([]json.RawMessage, 0, 10)
	for id := 1; id <= 10; id++ {
		raw = append(raw, json.RawMessage(
			`{"id":`+itoa(id)+`,"cost_crystal":`+itoa(id*200)+`,"show_id":`+itoa(id)+`}`))
	}
	if err := mgr.GetCache().LoadTable(models.TablePrsChip, raw); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	charRepo := &fakeCharRepo{chars: map[int64]*domainchar.Character{}}
	if char != nil {
		if char.Level == 0 { char.Level = 50 }
		charRepo.chars[char.ID] = char
	}
	svc := NewService(newFakeRepo(), charRepo, mgr, zap.NewNop())
	svc.SetRandSource(rand.NewSource(42))
	svc.SetNowFunc(func() time.Time { return time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC) })
	return svc, charRepo
}

type sequenceRandSource struct {
	values []int64
	index  int
}

func (s *sequenceRandSource) Seed(int64) {}

func (s *sequenceRandSource) Int63() int64 {
	if len(s.values) == 0 {
		return 0
	}
	value := s.values[s.index%len(s.values)]
	s.index++
	return value
}

func chanceRoll(value int64) int64 { return value << 32 }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func bagTotal(bag map[int]ChipSlot) int {
	total := 0
	for _, slot := range bag {
		total += slot.ChipNum
	}
	return total
}

func TestFreeCollect_ConsumesGuideAndAwardsStone(t *testing.T) {
	char := &domainchar.Character{ID: 1, RealSoulWater: 1}
	svc, charRepo := newCollectService(t, char)
	svc.SetRandSource(&sequenceRandSource{values: []int64{chanceRoll(0), chanceRoll(0)}})

	state, rewards, err := svc.FreeCollect(context.Background(), 1)
	if err != nil {
		t.Fatalf("FreeCollect: %v", err)
	}
	if charRepo.chars[1].RealSoulWater != 0 {
		t.Fatalf("collection guides = %d, want 0", charRepo.chars[1].RealSoulWater)
	}
	if charRepo.chars[1].RealSoulStone != soulStonesPerCollection {
		t.Fatalf("soul stones = %d, want %d", charRepo.chars[1].RealSoulStone, soulStonesPerCollection)
	}
	if len(rewards) != 1 || rewards[0].Num != 1 || rewards[0].TableID != 127 {
		t.Fatalf("free collection fragment reward = %+v, want one fragment", rewards)
	}
	if bagTotal(state.ChipBag) != 1 {
		t.Fatalf("chip bag total = %d, want 1", bagTotal(state.ChipBag))
	}
}

func TestFreeCollect_RejectsCharactersBelowLevel50(t *testing.T) {
	char := &domainchar.Character{ID: 1, Level: 49, RealSoulWater: 1}
	svc, charRepo := newCollectService(t, char)
	if _, _, err := svc.FreeCollect(context.Background(), 1); !errors.Is(err, ErrLevelRequirement) {
		t.Fatalf("below level 50: want ErrLevelRequirement, got %v", err)
	}
	if charRepo.chars[1].RealSoulWater != 1 || charRepo.chars[1].RealSoulStone != 0 {
		t.Fatalf("level-rejected collection changed currencies: %+v", charRepo.chars[1])
	}
}

func TestFreeCollect_RequiresCollectionGuide(t *testing.T) {
	char := &domainchar.Character{ID: 1}
	svc, charRepo := newCollectService(t, char)
	if _, _, err := svc.FreeCollect(context.Background(), 1); !errors.Is(err, ErrNoCollectionGuide) {
		t.Fatalf("want ErrNoCollectionGuide, got %v", err)
	}
	if charRepo.chars[1].RealSoulStone != 0 || charRepo.chars[1].RealSoulWater != 0 {
		t.Fatalf("failed free collection changed currencies: %+v", charRepo.chars[1])
	}
}

func TestFreeCollect_IsLimitedByGuideInventoryNotDailyCounter(t *testing.T) {
	char := &domainchar.Character{ID: 1, RealSoulWater: 6}
	svc, charRepo := newCollectService(t, char)
	svc.SetRandSource(&sequenceRandSource{values: []int64{chanceRoll(99)}})
	for i := 0; i < 6; i++ {
		if _, _, err := svc.FreeCollect(context.Background(), 1); err != nil {
			t.Fatalf("free collection %d: %v", i+1, err)
		}
	}
	if charRepo.chars[1].RealSoulWater != 0 {
		t.Fatalf("remaining guides = %d, want 0", charRepo.chars[1].RealSoulWater)
	}
	if charRepo.chars[1].RealSoulStone != 6*soulStonesPerCollection {
		t.Fatalf("soul stones = %d, want %d", charRepo.chars[1].RealSoulStone, 6*soulStonesPerCollection)
	}
	if _, _, err := svc.FreeCollect(context.Background(), 1); !errors.Is(err, ErrNoCollectionGuide) {
		t.Fatalf("seventh collection without guides: want ErrNoCollectionGuide, got %v", err)
	}
}

func TestGoldCollect_DeductsGoldAndAwardsFragmentOrCrystal(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000}
	svc, charRepo := newCollectService(t, char)
	svc.SetRandSource(&sequenceRandSource{values: []int64{chanceRoll(0), chanceRoll(0)}})

	state, rewards, err := svc.GoldCollect(context.Background(), 1)
	if err != nil {
		t.Fatalf("GoldCollect: %v", err)
	}
	if charRepo.chars[1].Gold != 1000-goldCollectCost {
		t.Fatalf("gold = %d, want %d", charRepo.chars[1].Gold, 1000-goldCollectCost)
	}
	if charRepo.chars[1].RealSoulStone != soulStonesPerCollection {
		t.Fatalf("soul stones = %d, want %d", charRepo.chars[1].RealSoulStone, soulStonesPerCollection)
	}
	if charRepo.chars[1].RealSoulCrystal != 0 {
		t.Fatalf("successful fragment draw must not grant compensation crystals, got %d", charRepo.chars[1].RealSoulCrystal)
	}
	if len(rewards) != 1 || rewards[0].Num != 1 || bagTotal(state.ChipBag) != 1 {
		t.Fatalf("successful paid draw = state %+v rewards %+v", state, rewards)
	}
}

func TestGoldCollect_MissAwards148Crystals(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000}
	svc, charRepo := newCollectService(t, char)
	svc.SetRandSource(&sequenceRandSource{values: []int64{chanceRoll(99)}})

	state, rewards, err := svc.GoldCollect(context.Background(), 1)
	if err != nil {
		t.Fatalf("GoldCollect: %v", err)
	}
	if len(rewards) != 0 || bagTotal(state.ChipBag) != 0 {
		t.Fatalf("miss should not grant a fragment: %+v", rewards)
	}
	if charRepo.chars[1].RealSoulStone != soulStonesPerCollection || charRepo.chars[1].RealSoulCrystal != soulCrystalsPerMiss {
		t.Fatalf("miss payout: stones=%d crystals=%d", charRepo.chars[1].RealSoulStone, charRepo.chars[1].RealSoulCrystal)
	}
}

func TestGoldCollectSix_GuaranteesOneAndCapsAtThree(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000}
	svc, charRepo := newCollectService(t, char)
	// Six failed 20% checks, then the guaranteed-fragment identity roll.
	misses := make([]int64, 6)
	for i := range misses { misses[i] = chanceRoll(99) }
	svc.SetRandSource(&sequenceRandSource{values: append(misses, chanceRoll(0))})

	state, rewards, err := svc.GoldCollectThree(context.Background(), 1)
	if err != nil {
		t.Fatalf("GoldCollectThree: %v", err)
	}
	if charRepo.chars[1].Gold != 1000-goldCollectSixCost {
		t.Fatalf("gold = %d, want %d", charRepo.chars[1].Gold, 1000-goldCollectSixCost)
	}
	if charRepo.chars[1].RealSoulStone != goldCollectSixQty*soulStonesPerCollection {
		t.Fatalf("soul stones = %d, want %d", charRepo.chars[1].RealSoulStone, goldCollectSixQty*soulStonesPerCollection)
	}
	if charRepo.chars[1].RealSoulCrystal != (goldCollectSixQty-1)*soulCrystalsPerMiss {
		t.Fatalf("soul crystals = %d, want %d", charRepo.chars[1].RealSoulCrystal, (goldCollectSixQty-1)*soulCrystalsPerMiss)
	}
	total := 0
	for _, reward := range rewards { total += reward.Num }
	if total != 1 || bagTotal(state.ChipBag) != 1 {
		t.Fatalf("six draws should guarantee one fragment when all checks miss: rewards=%+v bag=%+v", rewards, state.ChipBag)
	}
}

func TestGoldCollectSix_MaximumThreeFragments(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000}
	svc, charRepo := newCollectService(t, char)
	values := []int64{
		chanceRoll(0), chanceRoll(0),
		chanceRoll(0), chanceRoll(1),
		chanceRoll(0), chanceRoll(2),
		chanceRoll(99), chanceRoll(99), chanceRoll(99),
	}
	svc.SetRandSource(&sequenceRandSource{values: values})
	state, rewards, err := svc.GoldCollectThree(context.Background(), 1)
	if err != nil { t.Fatalf("GoldCollectThree: %v", err) }
	total := 0
	for _, reward := range rewards { total += reward.Num }
	if total != maxFragmentsPerSixDraw || bagTotal(state.ChipBag) != maxFragmentsPerSixDraw {
		t.Fatalf("six draws must cap at three fragments: rewards=%+v bag=%+v", rewards, state.ChipBag)
	}
	if charRepo.chars[1].RealSoulCrystal != (goldCollectSixQty-maxFragmentsPerSixDraw)*soulCrystalsPerMiss {
		t.Fatalf("crystals = %d, want %d", charRepo.chars[1].RealSoulCrystal, (goldCollectSixQty-maxFragmentsPerSixDraw)*soulCrystalsPerMiss)
	}
}

func TestGoldCollect_InsufficientGoldNoDeductNoChip(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 100}
	svc, charRepo := newCollectService(t, char)
	ctx := context.Background()

	if _, _, err := svc.GoldCollect(ctx, 1); !errors.Is(err, ErrInsufficientGold) {
		t.Fatalf("want ErrInsufficientGold, got %v", err)
	}
	if charRepo.chars[1].Gold != 100 {
		t.Fatalf("gold should be untouched, got %d", charRepo.chars[1].Gold)
	}
	state, _ := svc.loadState(ctx, 1)
	if bagTotal(state.ChipBag) != 0 {
		t.Fatalf("no chip should be granted on failure, bag=%d", bagTotal(state.ChipBag))
	}
}

func TestGoldCollect_DoesNotUseArenaPointForGold(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000, ArenaPoints: 7}
	svc, charRepo := newCollectService(t, char)
	if _, _, err := svc.GoldCollect(context.Background(), 1); err != nil {
		t.Fatalf("GoldCollect: %v", err)
	}
	if charRepo.chars[1].ArenaPoints != 7 {
		t.Fatalf("ArenaPoints must be untouched (gold!=arena), got %d", charRepo.chars[1].ArenaPoints)
	}
	if charRepo.chars[1].Gold != 1000-goldCollectCost {
		t.Fatalf("gold = %d, want %d", charRepo.chars[1].Gold, 1000-goldCollectCost)
	}
}

func TestSwapChip_ConsumesThreeDifferentFragmentsForOne(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	ctx := context.Background()
	seed := defaultState()
	seed.ExcBag[1] = ChipSlot{ChipID: 3, ChipNum: 2}
	seed.ExcBag[2] = ChipSlot{ChipID: 5, ChipNum: 1}
	seed.ExcBag[3] = ChipSlot{ChipID: 6, ChipNum: 3}
	_ = svc.saveState(ctx, 1, seed)

	state, rewards, err := svc.SwapChip(ctx, 1)
	if err != nil {
		t.Fatalf("SwapChip: %v", err)
	}
	if state.ExcBag[1].ChipNum != 1 || state.ExcBag[3].ChipNum != 2 {
		t.Fatalf("one of each distinct fragment should be consumed, got %+v", state.ExcBag)
	}
	if _, ok := state.ExcBag[2]; ok {
		t.Fatalf("single fragment stack should be removed, got %+v", state.ExcBag[2])
	}
	total := 0
	for _, r := range rewards { total += r.Num }
	if total != 1 {
		t.Fatalf("three fragments should yield one random fragment, got %d", total)
	}
	if bagTotal(state.ChipBag) != 1 {
		t.Fatalf("chipBag total = %d, want 1", bagTotal(state.ChipBag))
	}
}

func TestSwapChipTimes_ConsumesMaximumCompleteSets(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	ctx := context.Background()
	seed := defaultState()
	seed.ExcBag[1] = ChipSlot{ChipID: 3, ChipNum: 2}
	seed.ExcBag[2] = ChipSlot{ChipID: 5, ChipNum: 3}
	seed.ExcBag[3] = ChipSlot{ChipID: 6, ChipNum: 4}
	_ = svc.saveState(ctx, 1, seed)

	state, rewards, err := svc.SwapChipTimes(ctx, 1)
	if err != nil {
		t.Fatalf("SwapChipTimes: %v", err)
	}
	if state.ExcBag[2].ChipNum != 1 || state.ExcBag[3].ChipNum != 2 {
		t.Fatalf("fast exchange should consume two complete sets, got %+v", state.ExcBag)
	}
	if _, ok := state.ExcBag[1]; ok {
		t.Fatalf("first slot should be drained, got %+v", state.ExcBag[1])
	}
	total := 0
	for _, r := range rewards { total += r.Num }
	if total != 2 {
		t.Fatalf("two complete sets should yield two fragments, got %d", total)
	}
	if bagTotal(state.ChipBag) != 2 {
		t.Fatalf("chipBag total = %d, want 2", bagTotal(state.ChipBag))
	}
}

func TestSwapChip_RequiresThreeDistinctFragmentTypes(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	seed := defaultState()
	seed.ExcBag[1] = ChipSlot{ChipID: 3, ChipNum: 2}
	seed.ExcBag[2] = ChipSlot{ChipID: 3, ChipNum: 1}
	seed.ExcBag[3] = ChipSlot{ChipID: 6, ChipNum: 1}
	_ = svc.saveState(context.Background(), 1, seed)

	if _, _, err := svc.SwapChip(context.Background(), 1); !errors.Is(err, ErrInvalidSwapSet) {
		t.Fatalf("duplicate fragment types: want ErrInvalidSwapSet, got %v", err)
	}
	state, _ := svc.loadState(context.Background(), 1)
	if bagTotal(state.ExcBag) != 4 {
		t.Fatalf("invalid exchange must not consume fragments, got %+v", state.ExcBag)
	}
}

func TestSwapChip_EmptyExcBagFails(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	if _, _, err := svc.SwapChip(context.Background(), 1); !errors.Is(err, ErrInvalidSwapSet) {
		t.Fatalf("empty exc bag: want ErrInvalidSwapSet, got %v", err)
	}
}

func TestDrawChip_RespectsWeightMap(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	orig := map[int]int{}
	for k, v := range chipDrawWeights {
		orig[k] = v
	}
	t.Cleanup(func() {
		chipDrawWeights = orig
	})
	chipDrawWeights = map[int]int{4: 1}

	for i := 0; i < 200; i++ {
		id, ok := svc.drawChip()
		if !ok {
			t.Fatalf("drawChip not ok")
		}
		if id != 4 {
			t.Fatalf("weight map pins id=4, drew %d", id)
		}
	}
}

func TestDrawChip_SkipsUnloadedAndWeightedDistribution(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	orig := map[int]int{}
	for k, v := range chipDrawWeights {
		orig[k] = v
	}
	t.Cleanup(func() {
		chipDrawWeights = orig
	})
	chipDrawWeights = map[int]int{1: 1, 2: 3, 99: 100}

	counts := map[int]int{}
	const n = 20000
	for i := 0; i < n; i++ {
		id, ok := svc.drawChip()
		if !ok {
			t.Fatalf("drawChip not ok")
		}
		if id == 99 {
			t.Fatalf("id 99 is not loaded and must be skipped")
		}
		counts[id]++
	}
	if counts[1]+counts[2] != n {
		t.Fatalf("only loaded ids 1,2 expected, got %+v", counts)
	}
	ratio := float64(counts[2]) / float64(counts[1])
	if ratio < 2.4 || ratio > 3.6 {
		t.Fatalf("weight 3:1 ratio off: id2/id1 = %.2f (counts %+v)", ratio, counts)
	}
}

func TestCollect_NoChipPoolFails(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	charRepo := &fakeCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, Gold: 1000}}}
	svc := NewService(newFakeRepo(), charRepo, mgr, zap.NewNop())
	svc.SetRandSource(rand.NewSource(1))
	ctx := context.Background()

	if _, _, err := svc.FreeCollect(ctx, 1); !errors.Is(err, ErrNoChipPool) {
		t.Fatalf("free no-pool: want ErrNoChipPool, got %v", err)
	}
	if _, _, err := svc.GoldCollect(ctx, 1); !errors.Is(err, ErrNoChipPool) {
		t.Fatalf("gold no-pool: want ErrNoChipPool, got %v", err)
	}
	if charRepo.chars[1].Gold != 1000 {
		t.Fatalf("no-pool must not deduct gold, got %d", charRepo.chars[1].Gold)
	}
}

func TestGoldCollect_BagFullRollsBackNothingExtra(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 100000}
	svc, _ := newCollectService(t, char)
	svc.SetRandSource(&sequenceRandSource{values: []int64{chanceRoll(0), chanceRoll(0)}})
	ctx := context.Background()
	seed := defaultState()
	for pos := 1; pos <= maxChipBagSlots; pos++ {
		seed.ChipBag[pos] = ChipSlot{ChipID: 1000 + pos, ChipNum: 1}
	}
	_ = svc.saveState(ctx, 1, seed)

	if _, _, err := svc.GoldCollect(ctx, 1); !errors.Is(err, ErrChipBagFull) {
		t.Fatalf("want ErrChipBagFull on full bag, got %v", err)
	}
}

func TestPaidCollections_RejectBelowLevel50(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		char := &domainchar.Character{ID: 1, Level: 49, Gold: 1000}
		svc, repo := newCollectService(t, char)
		ctx := context.Background()
		collect := svc.GoldCollect
		if multiple {
			collect = svc.GoldCollectThree
		}
		if _, _, err := collect(ctx, 1); !errors.Is(err, ErrLevelRequirement) {
			t.Fatalf("multiple=%v: expected level requirement, got %v", multiple, err)
		}
		got := repo.chars[1]
		if got.Gold != 1000 || got.RealSoulStone != 0 || got.RealSoulCrystal != 0 {
			t.Fatalf("rejected collection changed currencies: %+v", got)
		}
		state, err := svc.loadState(ctx, 1)
		if err != nil || bagTotal(state.ChipBag) != 0 {
			t.Fatalf("rejected collection changed state: %v", err)
		}
	}
}

type collectPMGrantor struct {
	total int64
	calls int
}

func (g *collectPMGrantor) ChangePMExp(_ context.Context, _ int64, delta int64) (*activity.PMExpChange, error) {
	g.total += delta
	g.calls++
	return nil, nil
}

func TestCollect_DiamondExperience(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1, Gold: 1036, RealSoulWater: 1})
	grant := &collectPMGrantor{}
	svc.SetPMExperienceService(grant)
	ctx := context.Background()
	if _, _, err := svc.FreeCollect(ctx, 1); err != nil { t.Fatal(err) }
	if grant.calls != 0 { t.Fatal("free collection granted experience") }
	if _, _, err := svc.GoldCollect(ctx, 1); err != nil { t.Fatal(err) }
	if grant.total != 148 || grant.calls != 1 { t.Fatalf("single: %+v", grant) }
	if _, _, err := svc.GoldCollectThree(ctx, 1); err != nil { t.Fatal(err) }
	if grant.total != 1036 || grant.calls != 2 { t.Fatalf("multiple: %+v", grant) }
	if _, _, err := svc.GoldCollect(ctx, 1); !errors.Is(err, ErrInsufficientGold) { t.Fatal(err) }
	if grant.total != 1036 || grant.calls != 2 { t.Fatalf("failed collection: %+v", grant) }
}
