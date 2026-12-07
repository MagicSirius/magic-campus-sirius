package activity

import (
	"fmt"
	"strconv"
	"time"

	"mcgame-server/internal/application/treasurehunt"
)

// The caller resolves the authenticated recipient's live connection and
// invokes these only with a successful committed service result.
// The prompt requires a patched Flash client carrying both correlation IDs.
type treasureHelpCallback func(characterID int64, method string, args ...interface{}) error

func notifyTreasureHelpPrompt(send treasureHelpCallback, state *treasurehunt.State, requesterName string, now time.Time) error {
	if send == nil || state == nil || state.HelpRequest == nil || requesterName == "" {
		return fmt.Errorf("treasure hunt: missing help notification data")
	}
	r := state.HelpRequest
	if r.Status != "pending" || r.RequestID == "" || r.PenaltyID == "" || r.PenaltyID != state.PenaltyID || state.CanPlay || !now.Before(r.ExpiresAt) {
		return fmt.Errorf("treasure hunt: inactive help prompt")
	}
	return send(r.HelperID, "OnSTHForHelp", requesterName, r.RequesterID, r.RequestID, r.PenaltyID)
}

func notifyTreasureHelpAccepted(send treasureHelpCallback, state *treasurehunt.State) error {
	if send == nil || state == nil || state.HelpRequest == nil || state.HelpRequest.Status != "accepted" || !state.CanPlay || state.PenaltyID != "" || state.PenaltyType != 0 {
		return fmt.Errorf("treasure hunt: help not released")
	}
	return send(state.HelpRequest.RequesterID, "STHcancelTripResult")
}

// sendTreasureHelpCallback routes only to the currently online character.
// Delivery failure must not undo a committed gameplay transaction.
func (h *Handler) sendTreasureHelpCallback(characterID int64, method string, args ...interface{}) error {
	if h == nil || h.rtmpServer == nil || characterID <= 0 {
		return fmt.Errorf("treasure hunt: notification routing unavailable")
	}
	conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(characterID,10))
	if conn == nil { return fmt.Errorf("treasure hunt: notification recipient offline") }
	return conn.SendCallback(method,args...)
}

func (h *Handler) sendCommittedTreasureHelpPrompt(state *treasurehunt.State, requesterName string, now time.Time) error {
	return notifyTreasureHelpPrompt(h.sendTreasureHelpCallback,state,requesterName,now)
}

func (h *Handler) sendCommittedTreasureHelpAccepted(state *treasurehunt.State) error {
	return notifyTreasureHelpAccepted(h.sendTreasureHelpCallback,state)
}
