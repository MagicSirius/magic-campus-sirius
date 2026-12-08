package treasurehunt

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// BeginPenalty creates a fresh identity for an authoritative immobilization.
// Call only inside the state mutation transaction.
func (s *State) BeginPenalty(kind int) error {
	return s.beginPenaltyAt(kind, time.Now())
}

func (s *State) beginPenaltyAt(kind int, now time.Time) error {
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
	duration := 5 * time.Minute
	if kind == 1 { duration = 2 * time.Minute } else if s.Play { duration = 7 * time.Minute }
	s.PenaltyExpiresAt = now.Add(duration).UTC().Format(time.RFC3339Nano)
	return nil
}

// ReleasePenalty refuses stale requests and legacy penalties without identity.
func (s *State) ReleasePenalty(expectedID string) error {
	if s == nil || s.CanPlay || s.PenaltyType == 0 || expectedID == "" || s.PenaltyID != expectedID {
		return fmt.Errorf("treasure hunt: no matching active penalty")
	}
	s.PenaltyID = ""
	s.PenaltyExpiresAt = ""
	s.PenaltyType = 0
	s.CanPlay = true
	return nil
}

// ExpirePenalty releases only an identified penalty with a persisted deadline.
func (s *State) ExpirePenalty(now time.Time) error {
 if s.PenaltyExpiresAt == "" { return nil }
 deadline, err := time.Parse(time.RFC3339Nano, s.PenaltyExpiresAt)
 if err != nil { return err }
 if now.Before(deadline) { return nil }
 return s.ReleasePenalty(s.PenaltyID)
}
