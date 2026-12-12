package treasurehunt

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
)

type PendingRoll struct {
	BattleID string `json:"battleId,omitempty"`

	RunID int64 `json:"runId,omitempty"`

	PeriodKey  string `json:"periodKey,omitempty"`
	ReservedAt string `json:"reservedAt,omitempty"`

	Reward      *ChestReward `json:"reward,omitempty"`
	ID          string       `json:"id"`
	Kind        string       `json:"kind"`
	Steps       int          `json:"steps"`
	Origin      int          `json:"origin"`
	Destination int          `json:"destination"`
}

func (s *State) validatePendingRoll() error {
	r := s.PendingRoll
	if r == nil {
		return nil
	}
	if r.ID == "" || (r.Kind != "pt" && r.Kind != "xy") || r.Steps < 1 || r.Steps > 6 || r.Origin != s.AtGridNum || r.Destination != rollDestination(r.Origin, r.Steps) {
		return fmt.Errorf("treasure hunt: invalid pending roll")
	}
	if r.Reward != nil {
		event, err := s.CellEventID(r.Destination)
		if err != nil {
			return err
		}
		pool, err := confirmedChestRewards(event)
		if err != nil {
			return err
		}
		for _, reward := range pool {
			if reward == *r.Reward {
				return nil
			}
		}
		return fmt.Errorf("treasure hunt: invalid reserved reward")
	}
	return nil
}

func rollDestination(origin, steps int) int {
	if origin+steps > BoardCellCount {
		return BoardCellCount
	}
	return origin + steps
}

// ReserveRoll is an isolated state transition. Call only inside an atomic
// repository mutation once gameplay rules are available. No RPC exposes it.
// Position and cell rewards must be resolved by the authoritative board engine.
func (s *State) ReserveRoll(kind string, selected int) (*PendingRoll, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if s.PendingRoll != nil || !s.CanPlay || s.Play || s.PenaltyType != 0 || s.PenaltyID != "" || s.AtGridNum == BoardCellCount {
		return nil, fmt.Errorf("treasure hunt: roll unavailable")
	}
	steps := selected
	switch kind {
	case "pt":
		if selected != 0 || s.PTSZNum < 1 {
			return nil, fmt.Errorf("treasure hunt: invalid normal roll")
		}
		n, err := rand.Int(rand.Reader, big.NewInt(6))
		if err != nil {
			return nil, err
		}
		steps = int(n.Int64()) + 1
	case "xy":
		if selected < 1 || selected > 6 || s.XYSZNum < 1 {
			return nil, fmt.Errorf("treasure hunt: invalid special roll")
		}
	default:
		return nil, fmt.Errorf("treasure hunt: unknown die")
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, err
	}
	r := PendingRoll{ID: hex.EncodeToString(id[:]), Kind: kind, Steps: steps, Origin: s.AtGridNum, Destination: rollDestination(s.AtGridNum, steps)}
	event, err := s.CellEventID(r.Destination)
	if err != nil {
		return nil, err
	}
	if event == 4 || event == 5 {
		reward, err := drawConfirmedChestReward(event)
		if err != nil {
			return nil, err
		}
		r.Reward = &reward
	}
	if kind == "pt" {
		s.PTSZNum--
	} else {
		s.XYSZNum--
	}
	s.PendingRoll = &r
	copy := r
	if r.Reward != nil {
		reward := *r.Reward
		copy.Reward = &reward
	}
	return &copy, nil
}
