package treasurehunt

import (
	"fmt"
	"time"
)

// RequestHelp and RespondToHelp must run under MutateTreasureHuntState
// for the authenticated requester's character. Social eligibility is checked
// by the caller. Only one pending request per penalty is permitted.
func (s *State) RequestHelp(requester, helper int64, now, expires time.Time) error {
	if s == nil || s.CanPlay || s.PenaltyType == 0 || s.PenaltyID == "" {
		return fmt.Errorf("treasure hunt: no identified active penalty")
	}
	if r := s.HelpRequest; r != nil && r.PenaltyID == s.PenaltyID && r.Status == "pending" && now.Before(r.ExpiresAt) {
		return fmt.Errorf("treasure hunt: help already pending")
	}
	r, err := NewHelpRequest(requester, helper, s.PenaltyID, now, expires)
	if err != nil { return err }
	s.HelpRequest = r
	return nil
}

func (s *State) RespondToHelp(requester, actor int64, accepted bool, now time.Time) error {
	if s == nil || s.HelpRequest == nil || s.HelpRequest.RequesterID != requester || s.CanPlay || s.PenaltyType == 0 {
		return fmt.Errorf("treasure hunt: no matching help request")
	}
	r := *s.HelpRequest
	if err := r.Respond(actor, accepted, s.PenaltyID, now); err != nil { return err }
	if accepted {
		if err := s.ReleasePenalty(r.PenaltyID); err != nil { return err }
	}
	s.HelpRequest = &r
	return nil
}
