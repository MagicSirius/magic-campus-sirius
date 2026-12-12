// Open-sourced by BaoLT

// PRS — "Chân Hồn Thần Thú" (Pet Real Soul) application service. Persists the panel
// state (feature_key='prs') and serves the buildable RPCs: initPRSPanel,
// addSoulTreeLvl, movePRSChip, exchangePRSChip (this file) plus the divine-form
// operations replacePRSShow / cancelPRSShow / activePRSShow / activePRSShowSpe /
// updateActivePRSShow (forms.go).
//
// The chip collect/swap draws (freePRSCollect, goldPRSCollect, goldPRSCollectThree,
// swapPRSChip, swapPRSChipTimes) live in collect.go / swap.go and reuse this file's
// chipBag plumbing. activePRSShowSpe (tab=1 special forms) consumes a regular inventory
// item via the ItemConsumer interface (nil-guarded, wired at startup via SetItemConsumer).
//
// Currency deductions use char.DeductCurrency + charRepo.Update (no separate currency
// push, matching soul/mount/stoneseal). The soul-tree cost model assumes sequential
// node ids (tid = level); if TBL_PRS_TREE uses a NextID chain switch to
// GetPrsTree(currentTid).NextID. Calibrate against the live-log.
package prs

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"mcgame-server/internal/application/activity"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

const (
	featureKey      = domainfeature.FeaturePRS
	maxChipBagSlots = 100
	directionToExc  = 1
	directionToChip = 2
)

var (
	ErrCharacterMissing    = errors.New("prs: não foi possível encontrar o personagem")
	ErrLevelRequirement    = errors.New("prs: este sistema exige personagem de nível 50 ou superior")
	ErrMaxTree             = errors.New("prs: a Árvore da Alma Verdadeira atingiu o nível máximo")
	ErrInsufficientStone   = errors.New("prs: Pedras da Alma Verdadeira insuficientes")
	ErrInsufficientCrystal = errors.New("prs: Cristais da Alma Divina insuficientes")
	ErrUnknownChip         = errors.New("prs: fragmento inválido")
	ErrUnknownShow         = errors.New("prs: forma inválida")
	ErrInsufficientChips   = errors.New("prs: fragmentos insuficientes")
	ErrAlreadyActivated    = errors.New("prs: forma já ativada")
	ErrChipBagFull         = errors.New("prs: inventário de fragmentos cheio")
	ErrInvalidArgs         = errors.New("prs: argumentos inválidos")
)

type ItemConsumer interface {
	ConsumeItemsByTemplateID(ctx context.Context, charID int64, templateID int, count int) (bool, error)
}

type PMExperienceGrantor interface {
	ChangePMExp(context.Context, int64, int64) (*activity.PMExpChange, error)
}

func (s *Service) SetPMExperienceService(service PMExperienceGrantor) {
	s.pmExpService = service
}

type TransactionRunner interface {
	RunInCharacterTransaction(context.Context, int64, func(context.Context) error) error
}

func (s *Service) SetTransactionRunner(runner TransactionRunner) {
	s.txRunner = runner
}

type Service struct {
	txRunner     TransactionRunner
	pmExpService PMExperienceGrantor
	featureRepo  domainfeature.Repository
	charRepo     domainchar.Repository
	gameData     *gamedata.Manager
	logger       *zap.Logger
	charLocks    [256]sync.Mutex
	rngMu        sync.Mutex
	rng          *rand.Rand
	nowFn        func() time.Time
	itemConsumer ItemConsumer
}

func (s *Service) SetItemConsumer(ic ItemConsumer) {
	if s == nil || ic == nil {
		return
	}
	s.itemConsumer = ic
}

func NewService(featureRepo domainfeature.Repository, charRepo domainchar.Repository, gameData *gamedata.Manager, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		featureRepo: featureRepo,
		charRepo:    charRepo,
		gameData:    gameData,
		logger:      logger,
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())),
		nowFn:       time.Now,
	}
}

func (s *Service) SetNowFunc(fn func() time.Time) {
	if fn != nil {
		s.nowFn = fn
	}
}

func (s *Service) SetRandSource(src rand.Source) {
	if src == nil {
		return
	}
	s.rngMu.Lock()
	defer s.rngMu.Unlock()
	s.rng = rand.New(src)
}

func (s *Service) loadState(ctx context.Context, charID int64) (*State, error) {
	states, err := s.listPRSStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("prs: load feature states: %w", err)
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey {
			state := stateFromMap(st.State)
			if state.expireForms(s.nowFn().UnixMilli()) {
				if err := s.saveState(ctx, charID, state); err != nil {
					return nil, err
				}
			}
			return state, nil
		}
	}
	return defaultState(), nil
}

func (s *Service) saveState(ctx context.Context, charID int64, state *State) error {
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       state.toPersist(),
	})
}

func (s *Service) loadChar(ctx context.Context, charID int64) (*domainchar.Character, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("prs: load character: %w", err)
	}
	if char == nil {
		return nil, ErrCharacterMissing
	}
	return char, nil
}

func (s *Service) loadEligibleChar(ctx context.Context, charID int64) (*domainchar.Character, error) {
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.Level < 50 {
		return nil, ErrLevelRequirement
	}
	return char, nil
}

func (s *Service) GetPanel(ctx context.Context, charID int64) (map[string]interface{}, error) {
	started := time.Now()
	lock := s.characterLock(charID)
	lock.Lock()
	wait := time.Since(started)
	defer lock.Unlock()
	stateStarted := time.Now()
	state, err := s.loadState(ctx, charID)
	stateElapsed := time.Since(stateStarted)
	if err != nil {
		return nil, err
	}
	wireStarted := time.Now()
	panel, err := s.panelWire(ctx, charID, state)
	s.logger.Info("prs panel stages", zap.Int64("char_id", charID),
		zap.Duration("lock_wait", wait),
		zap.Duration("state_load", stateElapsed),
		zap.Duration("panel_wire", time.Since(wireStarted)))
	return panel, err
}

func (s *Service) panelWire(ctx context.Context, charID int64, state *State) (map[string]interface{}, error) {
	char, err := s.loadEligibleChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	data := state.toWire()
	data["realSoulStone"] = char.RealSoulStone
	data["realSoulCrystal"] = char.RealSoulCrystal
	data["realSoulWater"] = char.RealSoulWater
	data["gold"] = char.Gold
	return data, nil
}

func (s *Service) ChipBagWire(ctx context.Context, charID int64) (map[string]interface{}, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	return chipBagToWire(state.ChipBag), nil
}

func (s *Service) AddSoulTreeLvl(ctx context.Context, charID int64) (map[string]interface{}, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()
	if s.txRunner == nil {
		return s.addSoulTreeLvlLocked(ctx, charID)
	}
	var panel map[string]interface{}
	err := s.txRunner.RunInCharacterTransaction(ctx, charID, func(ctx context.Context) error {
		var err error
		panel, err = s.addSoulTreeLvlLocked(ctx, charID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return panel, nil
}

func (s *Service) addSoulTreeLvlLocked(ctx context.Context, charID int64) (map[string]interface{}, error) {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	currentTid, _ := strconv.Atoi(state.Tid)
	nextTid := 1
	if currentTid > 0 {
		current := s.gameData.GetPrsTree(currentTid)
		if current == nil || current.NextID <= 0 {
			return nil, ErrMaxTree
		}
		nextTid = int(current.NextID)
	}
	tpl := s.gameData.GetPrsTree(nextTid)
	if tpl == nil {
		return nil, ErrMaxTree
	}

	char, err := s.loadEligibleChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	original := *char
	if err := char.DeductCurrency(domainchar.CurrencyRealSoulStone, int(tpl.CostStone)); err != nil {
		return nil, ErrInsufficientStone
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		*char = original
		return nil, fmt.Errorf("prs: deduct soul stone: %w", err)
	}

	state.Tid = strconv.Itoa(nextTid)
	if err := s.saveState(ctx, charID, state); err != nil {
		*char = original
		if s.txRunner != nil {
			return nil, err
		}
		if rollbackErr := s.charRepo.Update(ctx, char); rollbackErr != nil && s.logger != nil {
			s.logger.Error("prs: failed to roll back soul stone after tree state save failure",
				zap.Int64("char_id", charID), zap.Error(rollbackErr))
		}
		return nil, err
	}
	return s.panelWire(ctx, charID, state)
}

func (s *Service) MoveChip(ctx context.Context, charID int64, fromPos, toPos, direction int) (*State, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()
	if fromPos <= 0 || toPos <= 0 {
		return nil, ErrInvalidArgs
	}
	if _, err := s.loadEligibleChar(ctx, charID); err != nil {
		return nil, err
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	switch direction {
	case directionToExc:
		if fromPos > maxChipBagSlots || toPos > excBagSlots {
			return nil, ErrInvalidArgs
		}
		swapChipSlots(state.ChipBag, fromPos, state.ExcBag, toPos)
	case directionToChip:
		if fromPos > excBagSlots || toPos > maxChipBagSlots {
			return nil, ErrInvalidArgs
		}
		swapChipSlots(state.ExcBag, fromPos, state.ChipBag, toPos)
	default:
		return nil, ErrInvalidArgs
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (s *Service) ExchangeChip(ctx context.Context, charID int64, chipID int) (*State, *ChipReward, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()
	if s.txRunner == nil {
		return s.exchangeChipLocked(ctx, charID, chipID)
	}
	var state *State
	var reward *ChipReward
	err := s.txRunner.RunInCharacterTransaction(ctx, charID, func(ctx context.Context) error {
		var err error
		state, reward, err = s.exchangeChipLocked(ctx, charID, chipID)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return state, reward, nil
}

func (s *Service) exchangeChipLocked(ctx context.Context, charID int64, chipID int) (*State, *ChipReward, error) {
	tpl := s.gameData.GetPrsChip(chipID)
	if tpl == nil {
		return nil, nil, ErrUnknownChip
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	char, err := s.loadEligibleChar(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	if !addChipToBag(state.ChipBag, chipID, 1) {
		return nil, nil, ErrChipBagFull
	}
	original := *char
	if err := char.DeductCurrency(domainchar.CurrencyRealSoulCrystal, int(tpl.CostCrystal)); err != nil {
		return nil, nil, ErrInsufficientCrystal
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		*char = original
		return nil, nil, fmt.Errorf("prs: deduct crystal: %w", err)
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		*char = original
		if s.txRunner != nil {
			return nil, nil, err
		}
		if rollbackErr := s.charRepo.Update(ctx, char); rollbackErr != nil && s.logger != nil {
			s.logger.Error("prs: failed to roll back soul crystals after fragment exchange save failure",
				zap.Int64("char_id", charID), zap.Error(rollbackErr))
		}
		return nil, nil, err
	}
	reward := &ChipReward{TableID: tpl.TableID(), ID: chipID, Num: 1}
	return state, reward, nil
}

type ChipReward struct {
	TableID int
	ID      int
	Num     int
}

func swapChipSlots(fromBag map[int]ChipSlot, fromPos int, toBag map[int]ChipSlot, toPos int) {
	fromSlot, fromOK := fromBag[fromPos]
	toSlot, toOK := toBag[toPos]
	if toOK {
		fromBag[fromPos] = toSlot
	} else {
		delete(fromBag, fromPos)
	}
	if fromOK {
		toBag[toPos] = fromSlot
	} else {
		delete(toBag, toPos)
	}
}

func addChipToBag(bag map[int]ChipSlot, chipID, num int) bool {
	for pos, slot := range bag {
		if slot.ChipID == chipID {
			slot.ChipNum += num
			bag[pos] = slot
			return true
		}
	}
	pos := firstFreeChipPos(bag, maxChipBagSlots)
	if pos == 0 {
		return false
	}
	bag[pos] = ChipSlot{ChipID: chipID, ChipNum: num}
	return true
}

func consumeChips(bag map[int]ChipSlot, chipID, num int) bool {
	total := 0
	for _, slot := range bag {
		if slot.ChipID == chipID {
			total += slot.ChipNum
		}
	}
	if total < num {
		return false
	}
	remaining := num
	for pos, slot := range bag {
		if slot.ChipID != chipID || remaining <= 0 {
			continue
		}
		take := min(slot.ChipNum, remaining)
		slot.ChipNum -= take
		remaining -= take
		if slot.ChipNum <= 0 {
			delete(bag, pos)
		} else {
			bag[pos] = slot
		}
	}
	return true
}

// ExpireOnlineForms persists expired forms and returns a panel only when state changed.
func (s *Service) ExpireOnlineForms(ctx context.Context, charID int64) (map[string]interface{}, error) {
	lock := s.characterLock(charID)
	lock.Lock()
	defer lock.Unlock()
	var panel map[string]interface{}
	run := func(ctx context.Context) error {
		states, err := s.listPRSStates(ctx, charID)
		if err != nil {
			return err
		}
		for _, st := range states {
			if st == nil || st.FeatureKey != featureKey {
				continue
			}
			state := stateFromMap(st.State)
			if !state.expireForms(s.nowFn().UnixMilli()) {
				return nil
			}
			if err := s.saveState(ctx, charID, state); err != nil {
				return err
			}
			panel = state.toWire()
			return nil
		}
		return nil
	}
	var err error
	if s.txRunner != nil {
		err = s.txRunner.RunInCharacterTransaction(ctx, charID, run)
	} else {
		err = run(ctx)
	}
	if err != nil {
		return nil, err
	}
	return panel, nil
}

// EquippedFormID resolves the currently valid visual without writing state.
func (s *Service) EquippedFormID(ctx context.Context, charID int64) (int, error) {
	states, err := s.listPRSStates(ctx, charID)
	if err != nil {
		return 0, err
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey {
			state := stateFromMap(st.State)
			state.expireForms(s.nowFn().UnixMilli())
			return state.UseSid, nil
		}
	}
	return 0, nil
}

func (s *Service) listPRSStates(ctx context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	if repo, ok := s.featureRepo.(interface {
		ListCharacterFeatureStatesByKey(context.Context, int64, string) ([]*domainfeature.CharacterFeatureState, error)
	}); ok {
		return repo.ListCharacterFeatureStatesByKey(ctx, charID, featureKey)
	}
	return s.featureRepo.ListCharacterFeatureStates(ctx, charID)
}

func (s *Service) characterLock(charID int64) *sync.Mutex {
	return &s.charLocks[uint64(charID)%uint64(len(s.charLocks))]
}

func (s *Service) randomIntn(n int) int {
	s.rngMu.Lock()
	defer s.rngMu.Unlock()
	return s.rng.Intn(n)
}
