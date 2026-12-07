package treasurehunt

import (
	"context"
	"fmt"
	"time"
)

// RequestHelpAtomic requires authenticated requester identity and existing
// social services. No nontransactional persistence fallback is permitted.
func (s *Service) RequestHelpAtomic(ctx context.Context, relationships HelpRelationships, presence HelpPresence, requester, helper int64, now, expires time.Time) (*State, error) {
	if s == nil || s.repo == nil { return nil, fmt.Errorf("treasure hunt: help service unavailable") }
	repo, ok := s.repo.(atomicStateRepository)
	if !ok { return nil, fmt.Errorf("treasure hunt: atomic help repository unavailable") }
	return repo.MutateTreasureHuntState(ctx, requester, func(state *State) error {
		if err := ValidateHelpEligibility(ctx, relationships, presence, requester, helper); err != nil { return err }
		return state.RequestHelp(requester, helper, now, expires)
	})
}

// RespondHelpAtomic requires the expected penalty and request expiration from
// the original server-issued prompt, never reconstructed from current state.
// The legacy pair-only Flash RPC must not be wired directly to this method.
func (s *Service) RespondHelpAtomic(ctx context.Context, relationships HelpRelationships, presence HelpPresence, requester, actor int64, expectedPenalty string, expectedExpiry time.Time, accepted bool, now time.Time) (*State, error) {
	if s == nil || s.repo == nil || requester <= 0 || actor <= 0 || expectedPenalty == "" || expectedExpiry.IsZero() {
		return nil, fmt.Errorf("treasure hunt: invalid help response")
	}
	repo, ok := s.repo.(atomicStateRepository)
	if !ok { return nil, fmt.Errorf("treasure hunt: atomic help repository unavailable") }
	return repo.MutateTreasureHuntState(ctx, requester, func(state *State) error {
		r := state.HelpRequest
		if r == nil || r.PenaltyID != expectedPenalty || !r.ExpiresAt.Equal(expectedExpiry) {
			return fmt.Errorf("treasure hunt: stale help prompt")
		}
		if err := ValidateHelpEligibility(ctx, relationships, presence, requester, actor); err != nil { return err }
		return state.RespondToHelp(requester, actor, accepted, now)
	})
}
