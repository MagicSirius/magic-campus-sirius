package treasurehunt

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/social"
)

type HelpRelationships interface {
	Exists(context.Context, int64, int64, int) (bool, error)
}

type HelpPresence interface {
	IsCharacterOnline(int64) bool
}

// ValidateHelpEligibility uses the existing social relationship and presence
// services. The requester must come from the authenticated session.
func ValidateHelpEligibility(ctx context.Context, relationships HelpRelationships, presence HelpPresence, requester, helper int64) error {
	if requester <= 0 || helper <= 0 || requester == helper || relationships == nil || presence == nil {
		return fmt.Errorf("treasure hunt: invalid help participants")
	}
	if !presence.IsCharacterOnline(requester) || !presence.IsCharacterOnline(helper) {
		return fmt.Errorf("treasure hunt: help participants must be online")
	}
	friend, err := relationships.Exists(ctx, requester, helper, social.RelationshipTypeFriend)
	if err != nil {
		return err
	}
	if !friend {
		return fmt.Errorf("treasure hunt: helper is not a friend")
	}
	for _, pair := range [][2]int64{{requester, helper}, {helper, requester}} {
		blocked, err := relationships.Exists(ctx, pair[0], pair[1], social.RelationshipTypeBlack)
		if err != nil {
			return err
		}
		if blocked {
			return fmt.Errorf("treasure hunt: help blocked by relationship")
		}
	}
	return nil
}
