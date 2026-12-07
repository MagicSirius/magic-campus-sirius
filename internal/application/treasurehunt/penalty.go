package treasurehunt

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// BeginPenalty creates a fresh identity for an authoritative immobilization.
// Call only inside the state mutation transaction.
func (s *State) BeginPenalty(kind int) error {
	if s == nil || kind < 1 || kind > 17 || !s.CanPlay || s.PenaltyType != 0 || s.PenaltyID != "" {
		return fmt.Errorf("treasure hunt: invalid or overlapping penalty")
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return err
	}
	s.PenaltyID = hex.EncodeToString(id[:])
	s.PenaltyType = kind
	s.CanPlay = false
	return nil
}

// ReleasePenalty refuses stale requests and legacy penalties without identity.
func (s *State) ReleasePenalty(expectedID string) error {
	if s == nil || s.CanPlay || s.PenaltyType == 0 || expectedID == "" || s.PenaltyID != expectedID {
		return fmt.Errorf("treasure hunt: no matching active penalty")
	}
	s.PenaltyID = ""
	s.PenaltyType = 0
	s.CanPlay = true
	return nil
}
