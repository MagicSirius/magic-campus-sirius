package activity

import (
	"testing"
	"time"

	"mcgame-server/internal/application/treasurehunt"
)

func TestTreasureHelpNotifications(t *testing.T) {
	now := time.Now()
	s := treasurehunt.NewState()
	if err := s.BeginPenalty(14); err != nil { t.Fatal(err) }
	if err := s.RequestHelp(1,2,now,now.Add(time.Minute)); err != nil { t.Fatal(err) }
	calls := 0
	send := func(id int64, method string, args ...interface{}) error {
		calls++
		if calls == 1 {
			if id != 2 || method != "OnSTHForHelp" || len(args) != 4 || args[2] != s.HelpRequest.RequestID || args[3] != s.PenaltyID { t.Fatal("incorrect prompt") }
		} else if id != 1 || method != "STHcancelTripResult" || len(args) != 0 { t.Fatal("incorrect release callback") }
		return nil
	}
	if notifyTreasureHelpAccepted(send,s) == nil { t.Fatal("premature release notification") }
	if err := notifyTreasureHelpPrompt(send,s,"Requester",now); err != nil { t.Fatal(err) }
	if err := s.RespondToHelp(1,2,true,now); err != nil { t.Fatal(err) }
	if err := notifyTreasureHelpAccepted(send,s); err != nil { t.Fatal(err) }
	if notifyTreasureHelpPrompt(send,s,"Requester",now) == nil || calls != 2 { t.Fatal("unexpected callback") }
}
