package treasurehunt

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPersistedHelpResponse(t *testing.T) {
	now := time.Unix(1000,0)
	s := NewState()
	if err := s.BeginPenalty(14); err != nil { t.Fatal(err) }
	if err := s.RequestHelp(1,2,now,now.Add(time.Minute)); err != nil { t.Fatal(err) }
	if s.RequestHelp(1,3,now,now.Add(time.Minute)) == nil { t.Fatal("duplicate pending request") }
	b, err := json.Marshal(s.ToMap())
	if err != nil { t.Fatal(err) }
	var raw map[string]interface{}
	if err := json.Unmarshal(b,&raw); err != nil { t.Fatal(err) }
	s, err = FromMap(raw)
	if err != nil { t.Fatal(err) }
	if s.RespondToHelp(1,3,true,now) == nil || s.CanPlay { t.Fatal("unauthorized release") }
	if err := s.RespondToHelp(1,2,true,now); err != nil { t.Fatal(err) }
	if !s.CanPlay || s.HelpRequest.Status != "accepted" { t.Fatal("acceptance did not release") }
	if s.RespondToHelp(1,2,true,now) == nil { t.Fatal("replay accepted") }
}
