// Open-sourced by BaoLT

// PRS divine-form ("Thần Hóa") operations: activate a form (consume chips),
// activate a special form (consume main-bag items via ItemConsumer),
// equip / un-equip the active form (drives the pet battle visual via prsUseId), and
// expire time-limited forms.
//
// Tab=0 forms (ActiveShow) consume PRS chips; limit_time is raw ms added to now-ms.
// Tab=1 forms (ActiveShowSpe) consume regular inventory items; limit_time is in
// minutes — expiry = nowMs + limitTime*60000, matching client PRSShowCvs.as arithmetic.
package prs

import (
	"context"
	"errors"
)

var ErrInsufficientItems = errors.New("prs: không đủ vật phẩm")

var ErrItemConsumerUnavailable = errors.New("prs: serviço de consumo de itens indisponível")

var ErrNotActivated = errors.New("prs: hình dạng chưa kích hoạt")

func (s *Service) ActiveShow(ctx context.Context, charID int64, showID int) (map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.txRunner == nil {
		return s.activeShowLocked(ctx, charID, showID)
	}
	var panel map[string]interface{}
	err := s.txRunner.RunInCharacterTransaction(ctx, charID, func(ctx context.Context) error {
		var err error
		panel, err = s.activeShowLocked(ctx, charID, showID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return panel, nil
}

func (s *Service) activeShowLocked(ctx context.Context, charID int64, showID int) (map[string]interface{}, error) {
	if _, err := s.loadEligibleChar(ctx, charID); err != nil {
		return nil, err
	}
	tpl := s.gameData.GetPrsShow(showID)
	if tpl == nil || int(tpl.Tab) != 0 {
		return nil, ErrUnknownShow
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if state.hasActivatedAt(showID, s.nowFn().UnixMilli()) {
		return nil, ErrAlreadyActivated
	}

	needChipID := int(tpl.NeedChipID)
	needNum := int(tpl.NeedNum)
	if needNum > 0 {
		if !consumeChips(state.ChipBag, needChipID, needNum) {
			return nil, ErrInsufficientChips
		}
	}

	if tpl.LimitType > 0 && tpl.LimitTime > 0 {
		state.ActLimitObj[showID] = s.nowFn().UnixMilli() + int64(tpl.LimitTime)
	} else {
		state.ActArr[state.nextActArrIndex()] = showID
	}

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return s.panelWire(ctx, charID, state)
}

func (s *Service) ActiveShowSpe(ctx context.Context, charID int64, showID int) (map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.txRunner == nil {
		return s.activeShowSpeLocked(ctx, charID, showID)
	}
	var panel map[string]interface{}
	err := s.txRunner.RunInCharacterTransaction(ctx, charID, func(ctx context.Context) error {
		var err error
		panel, err = s.activeShowSpeLocked(ctx, charID, showID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return panel, nil
}

func (s *Service) activeShowSpeLocked(ctx context.Context, charID int64, showID int) (map[string]interface{}, error) {
	if _, err := s.loadEligibleChar(ctx, charID); err != nil {
		return nil, err
	}
	tpl := s.gameData.GetPrsShow(showID)
	if tpl == nil {
		return nil, ErrUnknownShow
	}
	if int(tpl.Tab) != 1 {
		return nil, ErrUnknownShow
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if state.hasActivatedAt(showID, s.nowFn().UnixMilli()) {
		return nil, ErrAlreadyActivated
	}
	if tpl.NeedChipID <= 0 || tpl.NeedNum <= 0 || tpl.LimitTime <= 0 {
		return nil, ErrInvalidArgs
	}
	if s.itemConsumer == nil {
		return nil, ErrItemConsumerUnavailable
	}
	ok, err := s.itemConsumer.ConsumeItemsByTemplateID(ctx, charID, int(tpl.NeedChipID), int(tpl.NeedNum))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrInsufficientItems
	}
	nowMs := s.nowFn().UnixMilli()
	state.ActLimitObj[showID] = nowMs + int64(tpl.LimitTime)*60000
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state.toWire(), nil
}

func (s *Service) ReplaceShow(ctx context.Context, charID int64, showID int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.loadEligibleChar(ctx, charID); err != nil {
		return 0, err
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return 0, err
	}
	if !state.hasActivatedAt(showID, s.nowFn().UnixMilli()) {
		if state.UseSid == showID {
			state.UseSid = 0
			state.UseID = 0
			if err := s.saveState(ctx, charID, state); err != nil {
				return 0, err
			}
		}
		return 0, ErrNotActivated
	}
	state.UseSid = showID
	state.UseID = showID
	if err := s.saveState(ctx, charID, state); err != nil {
		return 0, err
	}
	return showID, nil
}

func (s *Service) CancelShow(ctx context.Context, charID int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return 0, err
	}
	state.UseSid = 0
	state.UseID = 0
	if err := s.saveState(ctx, charID, state); err != nil {
		return 0, err
	}
	return 0, nil
}

func (s *Service) UpdateActiveShow(ctx context.Context, charID int64, expiredShowIDs []int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(expiredShowIDs) == 0 {
		return nil
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return err
	}
	changed := false
	nowMs := s.nowFn().UnixMilli()
	for _, showID := range expiredShowIDs {
		expiry, ok := state.ActLimitObj[showID]
		if !ok || expiry > nowMs {
			continue
		}
		delete(state.ActLimitObj, showID)
		changed = true
		if state.UseSid == showID {
			state.UseSid = 0
			state.UseID = 0
		}
	}
	if !changed {
		return nil
	}
	return s.saveState(ctx, charID, state)
}
