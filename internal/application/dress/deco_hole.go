// Open-sourced by BaoLT

// Decoration hole level-up service for the addDecoHoleLevel RPC.
// State is persisted via the generic character feature-state store under FeatureDecoHole.
// Each position (1-4) tracks the current hole template id, open level, and accumulated rune stats.
// Costs use DecoSilver (costNum) and bound silver (costSil).
package dress

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"mcgame-server/internal/application/activity"
	"strconv"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const (
	decoHolePositionMin = 1
	decoHolePositionMax = 4
)

var (
	ErrDecoHoleInvalidPosition = errors.New("deco: invalid hole position")
	ErrDecoHoleInsufficientSil = errors.New("deco: not enough decoration silver")
)

type HolePosition struct {
	ID         int64
	Cid        int64
	Did        int64
	Hid        int64
	IsShow     int
	N          int
	Position   int
	ShowLvl    int
	ActiveFlag string
	R          [16]int
}

type DecoHoleState struct {
	Positions map[int]*HolePosition
}

type featureStateRepo interface {
	ListCharacterFeatureStates(ctx context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(ctx context.Context, state *domainfeature.CharacterFeatureState) error
}

type charRepoForDeco interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type DecoHoleService struct {
	pmExpService DecoPMExperienceGrantor
	featureRepo  featureStateRepo
	charRepo     charRepoForDeco
	gameDataMgr  decoHoleGameData
	logger       *zap.Logger
	rng          *rand.Rand
	rngMu        sync.Mutex
	transaction  func(context.Context, int64, func(context.Context) error) error
}

type decoHoleGameData interface {
	GetDecoHole(id int) *models.DecoHoleTemplate
	GetDecoRune(id int) *models.DecoRuneTemplate
}

func NewDecoHoleService(
	featureRepo featureStateRepo,
	charRepo charRepoForDeco,
	gameData decoHoleGameData,
	logger *zap.Logger,
) *DecoHoleService {
	return &DecoHoleService{
		featureRepo: featureRepo,
		charRepo:    charRepo,
		gameDataMgr: gameData,
		logger:      logger,
		rng:         rand.New(rand.NewSource(randSeed())),
	}
}

func randSeed() int64 {
	return time.Now().UnixNano()
}

func (s *DecoHoleService) loadState(ctx context.Context, charID int64) (*DecoHoleState, error) {
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("deco_hole: load feature state: %w", err)
	}
	for _, st := range states {
		if st == nil || st.FeatureKey != domainfeature.FeatureDecoHole {
			continue
		}
		state := decodeDecoHoleState(charID, st.State)
		s.normalizeShowLevels(state)
		return state, nil
	}
	state := s.bootstrapState(charID)
	s.normalizeShowLevels(state)
	return state, nil
}

func (s *DecoHoleService) bootstrapState(charID int64) *DecoHoleState {
	return bootstrapStateStatic(charID)
}

func (s *DecoHoleService) saveState(ctx context.Context, charID int64, state *DecoHoleState) error {
	encoded := encodeDecoHoleState(state)
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureDecoHole,
		State:       encoded,
	})
}

type DecoHoleLevelResult struct {
	State           *DecoHoleState
	SpentDecoSilver int64
	SpentMoneyBind  int64
	MoneyBindAfter  int64
	DecoSilverAfter int64
}

func (s *DecoHoleService) SetTransactionRunner(run func(context.Context, int64, func(context.Context) error) error) {
	s.transaction = run
}

func (s *DecoHoleService) AddDecoHoleLevel(ctx context.Context, charID int64, position int) (*DecoHoleLevelResult, error) {
	if s.transaction == nil {
		return s.addDecoHoleLevel(ctx, charID, position)
	}
	var result *DecoHoleLevelResult
	err := s.transaction(ctx, charID, func(txCtx context.Context) error {
		var err error
		result, err = s.addDecoHoleLevel(txCtx, charID, position)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *DecoHoleService) addDecoHoleLevel(ctx context.Context, charID int64, position int) (*DecoHoleLevelResult, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax {
		return nil, ErrDecoHoleInvalidPosition
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("deco_hole: load character: %w", err)
	}

	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}

	hole, ok := state.Positions[position]
	if !ok {
		return nil, ErrDecoHoleInvalidPosition
	}

	tpl := s.gameDataMgr.GetDecoHole(int(hole.Hid))
	if tpl == nil {
		return &DecoHoleLevelResult{State: state}, nil
	}

	nextID := int(tpl.NextID)
	if nextID <= 0 || tpl.Level >= 50 {
		return &DecoHoleLevelResult{State: state}, nil
	}

	nextTpl := s.gameDataMgr.GetDecoHole(nextID)
	if nextTpl == nil {
		return &DecoHoleLevelResult{State: state}, nil
	}

	if nextTpl.Level != tpl.Level+1 || nextTpl.Level > 50 || (tpl.Position != 0 && int(tpl.Position) != position) || (nextTpl.Position != 0 && int(nextTpl.Position) != position) {
		return nil, fmt.Errorf("deco_hole: invalid upgrade chain")
	}
	if tpl.Rate < 0 || tpl.Rate > 100 || tpl.CostSil < 0 {
		return nil, fmt.Errorf("deco_hole: invalid upgrade configuration")
	}

	costNum := int(tpl.CostNum)
	costSil := int64(tpl.CostSil)
	if costNum < 0 || costSil < 0 {
		return nil, fmt.Errorf("deco_hole: invalid costs")
	}
	if char.DecoSilver < costNum || char.MoneyBind < costSil {
		return nil, ErrDecoHoleInsufficientSil
	}
	rate := int(tpl.Rate)
	success := true
	if rate < 100 {
		s.rngMu.Lock()
		success = s.rng.Intn(100) < rate
		s.rngMu.Unlock()
	}
	if costNum > 0 || costSil > 0 {
		char.DecoSilver -= costNum
		char.MoneyBind -= costSil
		if updateErr := s.charRepo.Update(ctx, char); updateErr != nil {
			return nil, fmt.Errorf("deco_hole: persist costs: %w", updateErr)
		}
	}
	if !success {
		return &DecoHoleLevelResult{State: state, SpentDecoSilver: int64(costNum), DecoSilverAfter: int64(char.DecoSilver), SpentMoneyBind: costSil, MoneyBindAfter: char.MoneyBind}, nil
	}

	hole.Hid = int64(nextID)
	if err := normalizeDecoRuneFlags(hole, int(nextTpl.Level)); err != nil {
		return nil, err
	}

	if hole.ShowLvl < 1 || hole.ShowLvl > maxDecoShowLevel(nextTpl.Level) {
		hole.ShowLvl = maxDecoShowLevel(nextTpl.Level)
	}

	if saveErr := s.saveState(ctx, charID, state); saveErr != nil {
		return nil, fmt.Errorf("deco_hole: persist state: %w", saveErr)
	}

	return &DecoHoleLevelResult{
		State:           state,
		SpentDecoSilver: int64(costNum),
		SpentMoneyBind:  costSil,
		MoneyBindAfter:  char.MoneyBind,
		DecoSilverAfter: int64(char.DecoSilver),
	}, nil
}

func (s *DecoHoleService) GetDecoHoleState(ctx context.Context, charID int64) (*DecoHoleState, error) {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	s.normalizeShowLevels(state)
	return state, nil
}

func DecoHoleStateToWire(charID int64, state *DecoHoleState) map[string]interface{} {
	if state == nil {
		return map[string]interface{}{}
	}
	wire := make(map[string]interface{}, len(state.Positions))
	for pos, hole := range state.Positions {
		wire[strconv.Itoa(pos)] = holeToWire(charID, hole)
	}
	return wire
}

func holeToWire(charID int64, h *HolePosition) map[string]interface{} {
	if h == nil {
		return map[string]interface{}{}
	}
	row := map[string]interface{}{
		"activeFlag": h.ActiveFlag,
		"cid":        strconv.FormatInt(charID, 10),
		"did":        strconv.FormatInt(h.Did, 10),
		"hid":        strconv.FormatInt(h.Hid, 10),
		"id":         strconv.FormatInt(h.ID, 10),
		"isShow":     strconv.Itoa(h.IsShow),
		"n":          strconv.Itoa(h.N),
		"position":   strconv.Itoa(h.Position),
		"showLvl":    strconv.Itoa(h.ShowLvl),
	}
	for i := 0; i < 16; i++ {
		row["r"+strconv.Itoa(i+1)] = strconv.Itoa(h.R[i])
	}
	return row
}

func decodeDecoHoleState(charID int64, raw map[string]interface{}) *DecoHoleState {
	state := &DecoHoleState{Positions: make(map[int]*HolePosition, decoHolePositionMax)}
	posMap, _ := raw["positions"].(map[string]interface{})
	if posMap == nil {
		return bootstrapStateStatic(charID)
	}
	for posKey, posVal := range posMap {
		posNum, err := strconv.Atoi(posKey)
		if err != nil || posNum < decoHolePositionMin || posNum > decoHolePositionMax {
			continue
		}
		m, ok := posVal.(map[string]interface{})
		if !ok {
			continue
		}
		hole := &HolePosition{Position: posNum}
		if v, ok := intFromAny(m["id"]); ok {
			hole.ID = int64(v)
		}
		if v, ok := intFromAny(m["hid"]); ok {
			hole.Hid = int64(v)
		}
		if v, ok := intFromAny(m["did"]); ok {
			hole.Did = int64(v)
		}
		if v, ok := intFromAny(m["isShow"]); ok {
			hole.IsShow = v
		}
		if v, ok := intFromAny(m["n"]); ok {
			hole.N = v
		}
		if v, ok := intFromAny(m["showLvl"]); ok {
			hole.ShowLvl = v
		}
		if s, ok := m["activeFlag"].(string); ok {
			hole.ActiveFlag = s
		}
		if hole.ActiveFlag == "" {
			hole.ActiveFlag = "{r:{},s:{}}"
		}
		for i := 0; i < 16; i++ {
			key := "r" + strconv.Itoa(i+1)
			if v, ok := intFromAny(m[key]); ok {
				hole.R[i] = v
			}
		}
		state.Positions[posNum] = hole
	}
	for pos := decoHolePositionMin; pos <= decoHolePositionMax; pos++ {
		if _, exists := state.Positions[pos]; !exists {
			base := [decoHolePositionMax]int{1, 2, 3, 4}
			state.Positions[pos] = &HolePosition{
				Cid:        charID,
				Hid:        int64(base[pos-1]),
				Position:   pos,
				ActiveFlag: "{r:{},s:{}}",
			}
		}
	}
	return state
}

func bootstrapStateStatic(charID int64) *DecoHoleState {
	state := &DecoHoleState{Positions: make(map[int]*HolePosition, decoHolePositionMax)}
	baseIDs := [decoHolePositionMax]int{1, 2, 3, 4}
	for idx, baseID := range baseIDs {
		pos := idx + 1
		state.Positions[pos] = &HolePosition{
			ID:         0,
			Cid:        charID,
			Did:        0,
			Hid:        int64(baseID),
			IsShow:     0,
			N:          0,
			Position:   pos,
			ShowLvl:    1,
			ActiveFlag: "{r:{},s:{}}",
		}
	}
	return state
}

func encodeDecoHoleState(state *DecoHoleState) map[string]interface{} {
	if state == nil {
		return map[string]interface{}{}
	}
	positions := make(map[string]interface{}, len(state.Positions))
	for pos, hole := range state.Positions {
		if hole == nil {
			continue
		}
		m := map[string]interface{}{
			"id":         hole.ID,
			"hid":        hole.Hid,
			"did":        hole.Did,
			"isShow":     hole.IsShow,
			"n":          hole.N,
			"showLvl":    hole.ShowLvl,
			"activeFlag": hole.ActiveFlag,
		}
		for i := 0; i < 16; i++ {
			m["r"+strconv.Itoa(i+1)] = hole.R[i]
		}
		positions[strconv.Itoa(pos)] = m
	}
	return map[string]interface{}{"positions": positions}
}

func intFromAny(v interface{}) (int, bool) {
	switch typed := v.(type) {
	case int:
		return typed, true
	case int32:
		return int(typed), true
	case int64:
		return int(typed), true
	case float32:
		return int(typed), true
	case float64:
		return int(typed), true
	}
	return 0, false
}

// AddDecoHoleLevelTenTimes performs up to ten attempts in one character transaction.
func (s *DecoHoleService) AddDecoHoleLevelTenTimes(ctx context.Context, charID int64, position int) (*DecoHoleLevelResult, error) {
	if s.transaction == nil {
		return nil, errors.New("deco: transaction runner unavailable")
	}
	var total *DecoHoleLevelResult
	err := s.transaction(ctx, charID, func(txCtx context.Context) error {
		char, err := s.charRepo.FindByID(txCtx, charID)
		if err != nil {
			return err
		}
		if char.CurrentPMLevel(time.Now()) < 3 {
			return errors.New("deco: VIP 3 required")
		}
		for i := 0; i < 10; i++ {
			result, err := s.addDecoHoleLevel(txCtx, charID, position)
			if errors.Is(err, ErrDecoHoleInsufficientSil) && total != nil {
				break
			}
			if err != nil {
				return err
			}
			if total == nil {
				total = result
			} else if result.SpentDecoSilver != 0 || result.SpentMoneyBind != 0 {
				total.State = result.State
				total.SpentDecoSilver += result.SpentDecoSilver
				total.SpentMoneyBind += result.SpentMoneyBind
				total.DecoSilverAfter = result.DecoSilverAfter
				total.MoneyBindAfter = result.MoneyBindAfter
			}
			if result.SpentDecoSilver == 0 && result.SpentMoneyBind == 0 {
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return total, nil
}

type DecoPMExperienceGrantor interface {
	ChangePMExp(ctx context.Context, characterID int64, delta int64) (*activity.PMExpChange, error)
}

func (s *DecoHoleService) SetPMExperienceService(service DecoPMExperienceGrantor) {
	s.pmExpService = service
}

func maxDecoShowLevel(level float64) int {
	if level >= 50 {
		return 3
	}
	if level >= 30 {
		return 2
	}
	return 1
}

func (s *DecoHoleService) ChangeShowLevel(
	ctx context.Context,
	charID int64,
	level, position int,
) (*DecoHoleState, error) {
	if charID <= 0 || position < 1 || position > 4 ||
		level < 1 || level > 3 {
		return nil, fmt.Errorf("deco_hole: invalid visual level")
	}

	if s.transaction == nil {
		return nil, fmt.Errorf("deco_hole: transaction unavailable")
	}

	var result *DecoHoleState

	err := s.transaction(ctx, charID, func(tx context.Context) error {
		state, err := s.loadState(tx, charID)
		if err != nil {
			return err
		}

		hole := state.Positions[position]
		if hole == nil {
			return fmt.Errorf("deco_hole: invalid position")
		}

		tpl := s.gameDataMgr.GetDecoHole(int(hole.Hid))
		if tpl == nil || level > maxDecoShowLevel(tpl.Level) {
			return fmt.Errorf("deco_hole: visual level not unlocked")
		}

		hole.ShowLvl = level

		if err := s.saveState(tx, charID, state); err != nil {
			return err
		}

		result = state
		return nil
	})

	return result, err
}

func (s *DecoHoleService) normalizeShowLevels(state *DecoHoleState) {
	if state == nil || s.gameDataMgr == nil {
		return
	}

	for _, hole := range state.Positions {
		if hole == nil {
			continue
		}

		tpl := s.gameDataMgr.GetDecoHole(int(hole.Hid))
		if tpl == nil {
			continue
		}

		_ = normalizeDecoRuneFlags(hole, int(tpl.Level))

		maxLevel := maxDecoShowLevel(tpl.Level)

		if hole.ShowLvl < 1 {
			hole.ShowLvl = 1
		}

		if hole.ShowLvl > maxLevel {
			hole.ShowLvl = maxLevel
		}
	}
}
