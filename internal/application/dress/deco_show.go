package dress

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"time"

	"mcgame-server/internal/gamedata/models"
)

type decoShowGameData interface {
	GetDecoShow(id int) *models.DecoShowTemplate
}

type DecoShowResult struct {
	VIPPayload map[string]interface{}
	State      *DecoHoleState
	SpentGold  int64
	GoldAfter  int64
}

func (s *DecoHoleService) ActivateDecoShow(
	ctx context.Context,
	charID int64,
	id, position int,
) (*DecoShowResult, error) {

	if charID <= 0 || position < 1 || position > 4 || id <= 0 {
		return nil, ErrDecoHoleInvalidPosition
	}

	data, ok := s.gameDataMgr.(decoShowGameData)
	if !ok || s.transaction == nil {
		return nil, errors.New("deco: service unavailable")
	}

	tpl := data.GetDecoShow(id)
	if tpl == nil || tpl.Position != float64(position) || tpl.T != 1 {
		return nil, errors.New("deco: invalid relic template")
	}

	if tpl.ActiveGold <= 0 ||
		math.IsNaN(tpl.ActiveGold) ||
		math.IsInf(tpl.ActiveGold, 0) ||
		tpl.ActiveGold != math.Trunc(tpl.ActiveGold) ||
		tpl.ActiveGold > math.MaxInt32 {
		return nil, errors.New("deco: invalid activation cost")
	}

	var result *DecoShowResult

	err := s.transaction(ctx, charID, func(tx context.Context) error {
		state, err := s.loadState(tx, charID)
		if err != nil {
			return err
		}

		hole := state.Positions[position]
		shows, err := decoActivatedShows(hole)
		if err != nil {
			return err
		}

		if shows[strconv.Itoa(id)] == 1 {
			result = &DecoShowResult{State: state}
			return nil
		}

		char, err := s.charRepo.FindByID(tx, charID)
		if err != nil {
			return err
		}

		cost := int64(tpl.ActiveGold)

		if int64(char.Gold) < cost {
			return ErrInsufficientGold
		}

		if err := activatePermanentDeco(hole, int64(id)); err != nil {
			return err
		}

		char.Gold -= cost

		if err := s.charRepo.Update(tx, char); err != nil {
			return err
		}

		if err := s.saveState(tx, charID, state); err != nil {
			return err
		}

		if s.pmExpService == nil {
			return errors.New("deco: VIP experience service unavailable")
		}

		vip, err := s.pmExpService.ChangePMExp(tx, charID, cost)
		if err != nil {
			return err
		}

		result = &DecoShowResult{
			State:     state,
			SpentGold: cost,
			VIPPayload: map[string]interface{}{
				"type":    float64(1),
				"pnt":     float64(vip.Delta),
				"pmLevel": float64(vip.PMLevel),
				"nExp":    float64(vip.PMExp),
			},
			GoldAfter: int64(char.Gold),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *DecoHoleService) ChangeDecoShow(
	ctx context.Context,
	charID int64,
	id, position int,
	action string,
) (*DecoHoleState, error) {

	if charID <= 0 || position < 1 || position > 4 {
		return nil, ErrDecoHoleInvalidPosition
	}

	if s.transaction == nil {
		return nil, errors.New("deco: transaction unavailable")
	}

	var result *DecoHoleState

	err := s.transaction(ctx, charID, func(tx context.Context) error {
		state, err := s.loadState(tx, charID)
		if err != nil {
			return err
		}

		hole := state.Positions[position]
		if hole == nil {
			return ErrDecoHoleInvalidPosition
		}

		switch action {

		case "equip":
			data, ok := s.gameDataMgr.(decoShowGameData)
			if !ok {
				return errors.New("deco: game data unavailable")
			}

			tpl := data.GetDecoShow(id)
			if tpl == nil || tpl.Position != float64(position) {
				return errors.New("deco: invalid relic")
			}

			shows, err := decoActivatedShows(hole)
			if err != nil {
				return err
			}

			if shows[strconv.Itoa(id)] != 1 {
				return ErrNotActivated
			}

			hole.Did = int64(id)
			hole.IsShow = 1

		case "unequip":
			if id <= 0 || hole.Did != int64(id) {
				return errors.New("deco: relic not equipped")
			}

			hole.Did = 0
			hole.IsShow = 0

		case "hide":
			hole.IsShow = 0

		case "show":
			if hole.Did <= 0 {
				return errors.New("deco: no equipped relic")
			}

			shows, err := decoActivatedShows(hole)
			if err != nil {
				return err
			}

			if shows[strconv.FormatInt(hole.Did, 10)] != 1 {
				return ErrNotActivated
			}

			hole.IsShow = 1

		default:
			return errors.New("deco: invalid action")
		}

		if err := s.saveState(tx, charID, state); err != nil {
			return err
		}

		result = state
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *DecoHoleService) RefreshDecoShows(
	ctx context.Context,
	charID int64,
) (*DecoHoleState, error) {
	if charID <= 0 || s.transaction == nil {
		return nil, errors.New("deco: service unavailable")
	}

	var result *DecoHoleState

	err := s.transaction(ctx, charID, func(tx context.Context) error {
		state, err := s.loadState(tx, charID)
		if err != nil {
			return err
		}

		now := time.Now().UnixMilli()
		changed := false

		for _, hole := range state.Positions {
			if hole == nil {
				continue
			}

			flags, err := decodeDecoActivation(hole.ActiveFlag)
			if err != nil {
				return err
			}

			shows, err := decoActivatedShows(hole)
			if err != nil {
				return err
			}

			expired := false

			for id, expiry := range shows {
				if expiry > 1 && expiry <= now {
					delete(shows, id)
					expired = true

					if id == strconv.FormatInt(hole.Did, 10) {
						hole.Did = 0
						hole.IsShow = 0
					}
				}
			}

			if !expired {
				continue
			}

			data, err := json.Marshal(shows)
			if err != nil {
				return err
			}

			flags["s"] = data

			encoded, err := json.Marshal(flags)
			if err != nil {
				return err
			}

			hole.ActiveFlag = string(encoded)
			changed = true
		}

		if changed {
			if err := s.saveState(tx, charID, state); err != nil {
				return err
			}
		}

		result = state
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}
