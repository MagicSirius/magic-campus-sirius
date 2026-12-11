// Secret Treasure Hunt state mirrors fields consumed by the original Flash client.
// The exported board table identifies cell 1 as the start. Dice balances and
// gameplay rewards remain zero until the server grants them through verified rules.
package treasurehunt

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

const (
	BoardCellCount       = 103
	MaxDicePurchases     = 50
	DailyFreeNormalDice  = 25
	DailyFreeSpecialDice = 2
	NormalDieGoldPrice   = 20
	SpecialDieGoldPrice  = 50
)

type State struct {
	BoardPeriodKey string `json:"sthBoardPeriodKey,omitempty"`

	SettledRollID string `json:"-"`

	PenaltyExpiresAt string          `json:"sthPenaltyExpiresAt,omitempty"`
	CompletionReward *ChestReward    `json:"sthCompletionReward"`
	CompletionID     string          `json:"sthCompletionId"`
	PendingRoll      *PendingRoll    `json:"sthPendingRoll"`
	AtGridNum        int             `json:"atGridNum"`
	PTSZNum          int             `json:"ptSZnum"`
	XYSZNum          int             `json:"xySZnum"`
	AllSZBuyNum      int             `json:"allSZBuyNum"`
	Check            map[string]bool `json:"check"`
	NullGridMapData  map[int]int     `json:"nullGridMapData"`
	HaveGo           []int           `json:"haveGo"`
	Play             bool            `json:"play"`
	CanPlay          bool            `json:"canPlay"`
	PenaltyType      int             `json:"type"`
	HelpRequest      *HelpRequest    `json:"sthHelpRequest"`
	PenaltyID        string          `json:"sthPenaltyId"`
	DailyResetDate   string          `json:"sthDailyResetDate"`
}

func NewState() *State {
	return &State{
		AtGridNum:       1,
		Check:           map[string]bool{"pt": false, "xy": false},
		NullGridMapData: map[int]int{},
		HaveGo:          []int{},
		CanPlay:         true,
	}
}

func (s *State) Validate() error {
	if s == nil {
		return fmt.Errorf("treasure hunt: nil state")
	}
	if s.AtGridNum < 1 || s.AtGridNum > BoardCellCount {
		return fmt.Errorf("treasure hunt: position %d outside board", s.AtGridNum)
	}
	if s.PTSZNum < 0 || s.XYSZNum < 0 {
		return fmt.Errorf("treasure hunt: negative dice balance")
	}
	if s.AllSZBuyNum < 0 || s.AllSZBuyNum > MaxDicePurchases {
		return fmt.Errorf("treasure hunt: invalid dice purchase count %d", s.AllSZBuyNum)
	}
	if s.PenaltyType < 0 || s.PenaltyType > 17 {
		return fmt.Errorf("treasure hunt: invalid penalty type %d", s.PenaltyType)
	}
	if s.CompletionID != "" && (s.AtGridNum != BoardCellCount || s.PendingRoll != nil) {
		return fmt.Errorf("treasure hunt: invalid completion state")
	}
	if s.CompletionReward != nil && (s.CompletionID == "" || !validCompletionReward(*s.CompletionReward)) {
		return fmt.Errorf("treasure hunt: invalid completion reward")
	}
	if err := s.validatePendingRoll(); err != nil {
		return err
	}
	for _, cell := range s.HaveGo {
		if cell < 1 || cell > BoardCellCount {
			return fmt.Errorf("treasure hunt: invalid visited cell %d", cell)
		}
	}
	for cell, kind := range s.NullGridMapData {
		if cell < 1 || cell > BoardCellCount {
			return fmt.Errorf("treasure hunt: invalid overridden cell %d", cell)
		}
		if kind < 1 || kind > 19 {
			return fmt.Errorf("treasure hunt: invalid cell kind %d at %d", kind, cell)
		}
	}
	return nil
}

func (s *State) ToMap() map[string]interface{} {
	if s == nil {
		s = NewState()
	}
	check := make(map[string]interface{}, len(s.Check))
	for key, value := range s.Check {
		check[key] = value
	}
	cells := make(map[string]interface{}, len(s.NullGridMapData))
	for cell, kind := range s.NullGridMapData {
		cells[strconv.Itoa(cell)] = kind
	}
	haveGo := make([]interface{}, len(s.HaveGo))
	for i, cell := range s.HaveGo {
		haveGo[i] = cell
	}
	return map[string]interface{}{
		"sthBoardPeriodKey":   s.BoardPeriodKey,
		"atGridNum":           s.AtGridNum,
		"ptSZnum":             s.PTSZNum,
		"xySZnum":             s.XYSZNum,
		"allSZBuyNum":         s.AllSZBuyNum,
		"check":               check,
		"nullGridMapData":     cells,
		"haveGo":              haveGo,
		"play":                s.Play,
		"canPlay":             s.CanPlay,
		"type":                s.PenaltyType,
		"sthCompletionId":     s.CompletionID,
		"sthCompletionReward": s.CompletionReward,
		"sthPendingRoll":      s.PendingRoll,
		"sthPenaltyId":        s.PenaltyID,
		"sthPenaltyExpiresAt": s.PenaltyExpiresAt,
		"sthHelpRequest":      s.HelpRequest,
		"sthDailyResetDate":   s.DailyResetDate,
	}
}

func FromMap(raw map[string]interface{}) (*State, error) {
	s := NewState()
	if raw == nil {
		return s, nil
	}
	if value, ok := raw["atGridNum"]; ok {
		s.AtGridNum = intValue(value)
	}
	s.BoardPeriodKey, _ = raw["sthBoardPeriodKey"].(string)
	s.PTSZNum = intValue(raw["ptSZnum"])
	s.XYSZNum = intValue(raw["xySZnum"])
	s.AllSZBuyNum = intValue(raw["allSZBuyNum"])
	s.Play, _ = raw["play"].(bool)
	if value, ok := raw["canPlay"].(bool); ok {
		s.CanPlay = value
	}
	s.PenaltyType = intValue(raw["type"])
	s.PenaltyID, _ = raw["sthPenaltyId"].(string)
	s.PenaltyExpiresAt, _ = raw["sthPenaltyExpiresAt"].(string)
	s.CompletionID, _ = raw["sthCompletionId"].(string)
	if v := raw["sthCompletionReward"]; v != nil {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal(b, &s.CompletionReward); err != nil {
			return nil, err
		}
	}
	if v := raw["sthPendingRoll"]; v != nil {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &s.PendingRoll); err != nil {
			return nil, err
		}
	}
	if v := raw["sthHelpRequest"]; v != nil {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &s.HelpRequest); err != nil {
			return nil, err
		}
	}
	if value, ok := raw["sthDailyResetDate"].(string); ok {
		s.DailyResetDate = value
	}

	if values, ok := raw["check"].(map[string]interface{}); ok {
		for key, value := range values {
			if enabled, ok := value.(bool); ok {
				s.Check[key] = enabled
			}
		}
	}
	if values, ok := raw["haveGo"].([]interface{}); ok {
		for _, value := range values {
			s.HaveGo = append(s.HaveGo, intValue(value))
		}
	}
	if values, ok := raw["nullGridMapData"].(map[string]interface{}); ok {
		for key, value := range values {
			cell, err := strconv.Atoi(key)
			if err != nil {
				return nil, fmt.Errorf("treasure hunt: invalid cell key %q", key)
			}
			s.NullGridMapData[cell] = intValue(value)
		}
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

func intValue(value interface{}) int {
	switch number := value.(type) {
	case int:
		return number
	case int32:
		return int(number)
	case int64:
		return int(number)
	case float64:
		return int(number)
	case string:
		parsed, _ := strconv.Atoi(number)
		return parsed
	default:
		return 0
	}
}

// ApplyDailyReset initializes daily free dice and the purchase allowance in
// the Sirius business timezone. A new local date starts a fresh balance.
func (s *State) ApplyDailyReset(now time.Time) error {
	if s == nil {
		return fmt.Errorf("treasure hunt: nil state")
	}
	if err := s.ExpirePenalty(now); err != nil {
		return err
	}
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return fmt.Errorf("treasure hunt: load business timezone: %w", err)
	}
	day := now.In(loc).Format("2006-01-02")
	if s.DailyResetDate == day {
		return nil
	}
	s.PTSZNum = DailyFreeNormalDice
	s.XYSZNum = DailyFreeSpecialDice
	s.AllSZBuyNum = 0
	s.DailyResetDate = day
	return s.Validate()
}
