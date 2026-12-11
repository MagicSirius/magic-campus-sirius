package statfeature

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	domainchar "mcgame-server/internal/domain/character"
)

var decoFlagKeyPattern = regexp.MustCompile(
	`([{,]\s*)([a-zA-Z0-9_]+)\s*:`,
)

func (s *Service) applyDecoShowBonuses(
	bonuses *domainchar.EquipmentStatBonuses,
	state map[string]interface{},
) {
	if bonuses == nil || s.gameDataManager == nil {
		return
	}

	positions := stateValueAsMap(state, "positions")
	now := time.Now().UnixMilli()
	seen := make(map[int]bool)

	for pos := 1; pos <= 4; pos++ {
		row, ok := positions[fmt.Sprint(pos)].(map[string]interface{})
		if !ok {
			continue
		}

		raw, ok := row["activeFlag"].(string)
		if !ok || raw == "" {
			continue
		}

		var flags struct {
			Shows map[string]int64 `json:"s"`
		}

		if err := json.Unmarshal([]byte(raw), &flags); err != nil {
			normalized := decoFlagKeyPattern.ReplaceAllString(
				raw, `${1}"${2}":`,
			)

			if err := json.Unmarshal([]byte(normalized), &flags); err != nil {
				continue
			}
		}

		for key, expiry := range flags.Shows {
			if expiry != 1 && expiry <= now {
				continue
			}

			id, err := strconv.Atoi(key)
			if err != nil || id <= 0 || seen[id] {
				continue
			}

			tpl := s.gameDataManager.GetDecoShow(id)

			if tpl == nil ||
				int(tpl.Position) != pos ||
				tpl.Per != 0 ||
				tpl.TargetType != 3 {
				continue
			}

			seen[id] = true

			types := []float64{
				tpl.PropType1,
				tpl.PropType2,
				tpl.PropType3,
				tpl.PropType4,
			}

			values := []float64{
				tpl.PropNum1,
				tpl.PropNum2,
				tpl.PropNum3,
				tpl.PropNum4,
			}

			for i, rawType := range types {
				prop := int(rawType)

				switch prop {
				case 1, 4, 5, 11:
					applyCharacterPropBonus(
						bonuses, prop, values[i],
					)
				}
			}
		}
	}
}
