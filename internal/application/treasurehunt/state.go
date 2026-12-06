// Secret Treasure Hunt state mirrors fields consumed by the original Flash client.
// The exported board table identifies cell 1 as the start. Dice balances and
// gameplay rewards remain zero until the server grants them through verified rules.
package treasurehunt

import (
	"fmt"
	"strconv"
)

const (
	BoardCellCount   = 103
	MaxDicePurchases = 50
)

type State struct {
	AtGridNum       int             `json:"atGridNum"`
	PTSZNum         int             `json:"ptSZnum"`
	XYSZNum         int             `json:"xySZnum"`
	AllSZBuyNum     int             `json:"allSZBuyNum"`
	Check           map[string]bool `json:"check"`
	NullGridMapData map[int]int     `json:"nullGridMapData"`
	HaveGo          []int           `json:"haveGo"`
	Play            bool            `json:"play"`
	CanPlay         bool            `json:"canPlay"`
	PenaltyType     int             `json:"type"`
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
		"atGridNum":       s.AtGridNum,
		"ptSZnum":         s.PTSZNum,
		"xySZnum":         s.XYSZNum,
		"allSZBuyNum":     s.AllSZBuyNum,
		"check":           check,
		"nullGridMapData": cells,
		"haveGo":          haveGo,
		"play":            s.Play,
		"canPlay":         s.CanPlay,
		"type":            s.PenaltyType,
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
	s.PTSZNum = intValue(raw["ptSZnum"])
	s.XYSZNum = intValue(raw["xySZnum"])
	s.AllSZBuyNum = intValue(raw["allSZBuyNum"])
	s.Play, _ = raw["play"].(bool)
	if value, ok := raw["canPlay"].(bool); ok {
		s.CanPlay = value
	}
	s.PenaltyType = intValue(raw["type"])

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
