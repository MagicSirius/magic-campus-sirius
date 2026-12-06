// Secret Treasure Hunt state mirrors fields consumed by the original Flash client.
// Do not add gameplay defaults here: initial position, dice grants and cell effects
// must come from verified game rules, not guessed values.
package treasurehunt

import (
	"fmt"
	"strconv"
)

const (
	BoardCellCount  = 103
	MaxDicePurchases = 50
)

type State struct {
	AtGridNum       int            `json:"atGridNum"`
	PTSZNum         int            `json:"ptSZnum"`
	XYSZNum         int            `json:"xySZnum"`
	AllSZBuyNum     int            `json:"allSZBuyNum"`
	Check           map[string]bool `json:"check"`
	NullGridMapData map[int]int    `json:"nullGridMapData"`
	HaveGo          []int          `json:"haveGo"`
	Play            bool           `json:"play"`
	CanPlay         bool           `json:"canPlay"`
	PenaltyType     int            `json:"type"`
}

func NewState() *State {
	return &State{
		Check: map[string]bool{},
		NullGridMapData: map[int]int{},
		HaveGo: []int{},
	}
}

func (s *State) Validate() error {
	if s == nil { return fmt.Errorf("treasure hunt: nil state") }
	if s.AtGridNum < 1 || s.AtGridNum > BoardCellCount { return fmt.Errorf("treasure hunt: position %d outside board", s.AtGridNum) }
	if s.PTSZNum < 0 || s.XYSZNum < 0 { return fmt.Errorf("treasure hunt: negative dice balance") }
	if s.AllSZBuyNum < 0 || s.AllSZBuyNum > MaxDicePurchases { return fmt.Errorf("treasure hunt: invalid dice purchase count %d", s.AllSZBuyNum) }
	if s.PenaltyType < 0 || s.PenaltyType > 17 { return fmt.Errorf("treasure hunt: invalid penalty type %d", s.PenaltyType) }
	for _, cell := range s.HaveGo {
		if cell < 1 || cell > BoardCellCount { return fmt.Errorf("treasure hunt: invalid visited cell %d", cell) }
	}
	for cell, kind := range s.NullGridMapData {
		if cell < 1 || cell > BoardCellCount { return fmt.Errorf("treasure hunt: invalid overridden cell %d", cell) }
		if kind < 1 || kind > 19 { return fmt.Errorf("treasure hunt: invalid cell kind %d at %d", kind, cell) }
	}
	return nil
}

func (s *State) ToMap() map[string]interface{} {
	if s == nil { s = NewState() }
	check := make(map[string]interface{}, len(s.Check))
	for k, v := range s.Check { check[k] = v }
	cells := make(map[string]interface{}, len(s.NullGridMapData))
	for cell, kind := range s.NullGridMapData { cells[strconv.Itoa(cell)] = kind }
	haveGo := make([]interface{}, len(s.HaveGo))
	for i, cell := range s.HaveGo { haveGo[i] = cell }
	return map[string]interface{}{
		"atGridNum": s.AtGridNum,
		"ptSZnum": s.PTSZNum,
		"xySZnum": s.XYSZNum,
		"allSZBuyNum": s.AllSZBuyNum,
		"check": check,
		"nullGridMapData": cells,
		"haveGo": haveGo,
		"play": s.Play,
		"canPlay": s.CanPlay,
		"type": s.PenaltyType,
	}
}

func FromMap(raw map[string]interface{}) (*State, error) {
	s := NewState()
	if raw == nil { return s, nil }
	s.AtGridNum = intValue(raw["atGridNum"])
	s.PTSZNum = intValue(raw["ptSZnum"])
	s.XYSZNum = intValue(raw["xySZnum"])
	s.AllSZBuyNum = intValue(raw["allSZBuyNum"])
	s.Play, _ = raw["play"].(bool)
	if v, ok := raw["canPlay"].(bool); ok { s.CanPlay = v }
	s.PenaltyType = intValue(raw["type"])
	if values, ok := raw["check"].(map[string]interface{}); ok {
		for k, v := range values { if b, ok := v.(bool); ok { s.Check[k] = b } }
	}
	if values, ok := raw["haveGo"].([]interface{}); ok {
		for _, v := range values { s.HaveGo = append(s.HaveGo, intValue(v)) }
	}
	if values, ok := raw["nullGridMapData"].(map[string]interface{}); ok {
		for k, v := range values {
			cell, err := strconv.Atoi(k); if err != nil { return nil, fmt.Errorf("treasure hunt: invalid cell key %q", k) }
			s.NullGridMapData[cell] = intValue(v)
		}
	}
	if err := s.Validate(); err != nil { return nil, err }
	return s, nil
}

func intValue(v interface{}) int {
	switch n := v.(type) {
	case int: return n
	case int32: return int(n)
	case int64: return int(n)
	case float64: return int(n)
	case string: i, _ := strconv.Atoi(n); return i
	default: return 0
	}
}
