package rune

import (
	"context"
	"fmt"
	"strconv"
)

// RecoverDuplicateRunes returns duplicate equipped runes to the bag.
func (s *Service) RecoverDuplicateRunes(
	ctx context.Context, charID int64,
) (int, error) {
	if charID <= 0 {
		return 0, ErrInvalidCharacterID
	}
	if s.txRunner == nil || s.slotWriter == nil || s.gameData == nil {
		return 0, fmt.Errorf("rune: recovery dependencies unavailable")
	}

	unlock := s.lockMutation(charID)
	defer unlock()

	recovered := 0

	err := s.runMutationTransaction(ctx, charID, func(tx context.Context) error {
		wire, err := s.slotWriter.DecoInfoWire(tx, charID)
		if err != nil {
			return err
		}

		for pos := 1; pos <= 4; pos++ {
			row, ok := wire[strconv.Itoa(pos)].(map[string]interface{})
			if !ok {
				continue
			}

			for bagType := 0; bagType <= 1; bagType++ {
				seen := make(map[int]bool)

				for idx := bagType; idx < 16; idx += 2 {
					id, err := strconv.Atoi(
						fmt.Sprint(row[fmt.Sprintf("r%d", idx+1)]),
					)
					if err != nil || id <= 0 {
						continue
					}

					tpl := s.gameData.GetDecoRune(id)
					if tpl == nil || tpl.Kind != bagKindForType(bagType) {
						continue
					}

					if !seen[tpl.PropType] {
						seen[tpl.PropType] = true
						continue
					}

					bag, err := s.GetRuneBag(tx, charID)
					if err != nil {
						return err
					}

					target := bagByType(&bag, bagType)
					hasSpace := firstFreeBagPos(*target) >= 0

					for _, slot := range *target {
						if slot.R == id {
							hasSpace = true
							break
						}
					}

					if !hasSpace {
						continue
					}

					_, removed, err := s.slotWriter.ClearRuneSlot(
						tx, charID, pos, idx,
					)
					if err != nil {
						return err
					}
					if removed != id {
						return fmt.Errorf("rune: socket changed during recovery")
					}

					if _, err := s.AddRuneToBag(
						tx, charID, bagType, id, 1,
					); err != nil {
						return err
					}

					recovered++
				}
			}
		}
		return nil
	})

	if err != nil {
		return 0, err
	}
	return recovered, nil
}
