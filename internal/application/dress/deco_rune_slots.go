// Open-sourced by BaoLT

// Rune socketing writers for the deco-hole panel. runeSet/runeRemove (rune package)
// drive these to place or clear a rune in a decoPosition's R[16] slot array and
// re-echo the decoInfo blob via the same holeToWire shape the login snapshot emits,
// so socketed runes persist and reappear at next login. The rune layer converts the
// client's 1-based holePos to a 0-based slot index before calling here, so holePos N
// maps to R[N-1], which holeToWire emits as wire key "r"+N (r1..r16) — consistent at
// both write and login-read.
package dress

import (
	"context"
	"fmt"
)

func (s *DecoHoleService) ensureHolePosition(state *DecoHoleState, decoPosition int) *HolePosition {
	hole := state.Positions[decoPosition]
	if hole == nil {
		hole = &HolePosition{Position: decoPosition}
		state.Positions[decoPosition] = hole
	}
	return hole
}

func (s *DecoHoleService) SetRuneSlot(ctx context.Context, charID int64, decoPosition, slotIdx, runeID int) (map[string]interface{}, error) {
	if decoPosition < decoHolePositionMin || decoPosition > decoHolePositionMax {
		return nil, fmt.Errorf("deco_hole: invalid deco position %d", decoPosition)
	}
	if slotIdx < 0 || slotIdx >= 16 {
		return nil, fmt.Errorf("deco_hole: invalid rune slot index %d", slotIdx)
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole := s.ensureHolePosition(state, decoPosition)
	if runeID <= 0 {
		return nil, fmt.Errorf("deco_hole: invalid rune ID %d", runeID)
	}
	if hole.R[slotIdx] != 0 {
		return nil, fmt.Errorf("deco_hole: rune slot already occupied")
	}
	tpl := s.gameDataMgr.GetDecoHole(int(hole.Hid))
	if tpl == nil || int(tpl.Position) != decoPosition {
		return nil, fmt.Errorf("deco_hole: invalid hole template")
	}

	if !decoRuneSlotUnlocked(int(tpl.Level), slotIdx) {
		return nil, fmt.Errorf(
			"deco_hole: rune slot requires relic level %d",
			decoRuneUnlockLevels[slotIdx/2],
		)
	}

	runeTpl := s.gameDataMgr.GetDecoRune(runeID)
	if runeTpl == nil {
		return nil, fmt.Errorf("runa invalida")
	}

	for idx, equippedID := range hole.R {
		if equippedID <= 0 || idx%2 != slotIdx%2 {
			continue
		}

		equippedTpl := s.gameDataMgr.GetDecoRune(equippedID)
		if equippedTpl == nil {
			return nil, fmt.Errorf("runa equipada invalida")
		}

		if equippedTpl.Kind == runeTpl.Kind &&
			equippedTpl.Type == runeTpl.Type {
			return nil, fmt.Errorf(
				"Já existe uma runa deste tipo equipada nesta relíquia!",
			)
		}
	}

	hole.N++
	hole.R[slotIdx] = runeID
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return DecoHoleStateToWire(charID, state), nil
}

func (s *DecoHoleService) ClearRuneSlot(ctx context.Context, charID int64, decoPosition, slotIdx int) (map[string]interface{}, int, error) {
	if decoPosition < decoHolePositionMin || decoPosition > decoHolePositionMax {
		return nil, 0, fmt.Errorf("deco_hole: invalid deco position %d", decoPosition)
	}
	if slotIdx < 0 || slotIdx >= 16 {
		return nil, 0, fmt.Errorf("deco_hole: invalid rune slot index %d", slotIdx)
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	hole := s.ensureHolePosition(state, decoPosition)
	old := hole.R[slotIdx]
	if old != 0 {
		hole.R[slotIdx] = 0
		if hole.N > 0 {
			hole.N--
		}
	}

	tpl := s.gameDataMgr.GetDecoHole(int(hole.Hid))
	if tpl != nil {
		if err := normalizeDecoRuneFlags(
			hole, int(tpl.Level),
		); err != nil {
			return nil, 0, err
		}
	}

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, 0, err
	}
	return DecoHoleStateToWire(charID, state), old, nil
}

func (s *DecoHoleService) DecoInfoWire(ctx context.Context, charID int64) (map[string]interface{}, error) {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	return DecoHoleStateToWire(charID, state), nil
}
