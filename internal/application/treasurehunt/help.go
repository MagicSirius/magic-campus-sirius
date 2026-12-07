package treasurehunt

import (
 "fmt"
 "crypto/rand"
 "encoding/hex"
 "time"
)

// HelpRequest is a server-side request. Persistence must lock the request and
// the requester's penalty together; callers must verify friendship and presence.
type HelpRequest struct {
 RequestID string
 RequesterID int64
 HelperID int64
 PenaltyID string
 ExpiresAt time.Time
 Status string
}

func NewHelpRequest(requester, helper int64, penaltyID string, now, expires time.Time) (*HelpRequest, error) {
 if requester <= 0 || helper <= 0 || requester == helper || penaltyID == "" || !expires.After(now) {
  return nil, fmt.Errorf("treasure hunt: invalid help request")
 }
 var id [16]byte
 if _, err := rand.Read(id[:]); err != nil { return nil, err }
 return &HelpRequest{RequestID: hex.EncodeToString(id[:]), RequesterID: requester, HelperID: helper, PenaltyID: penaltyID, ExpiresAt: expires, Status: "pending"}, nil
}

// Respond validates the authenticated helper and the exact active penalty.
// A successful acceptance authorizes release only inside the same transaction.
func (r *HelpRequest) Respond(actor int64, accepted bool, activePenaltyID string, now time.Time) error {
 if r == nil || actor <= 0 || actor != r.HelperID || r.Status != "pending" {
  return fmt.Errorf("treasure hunt: unauthorized or resolved help request")
 }
 if !now.Before(r.ExpiresAt) || activePenaltyID == "" || activePenaltyID != r.PenaltyID {
  return fmt.Errorf("treasure hunt: expired or stale help request")
 }
 if accepted { r.Status = "accepted" } else { r.Status = "declined" }
 return nil
}
