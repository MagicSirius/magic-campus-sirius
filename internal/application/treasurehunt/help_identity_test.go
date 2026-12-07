package treasurehunt

import (
	"encoding/json"
	"testing"
	"time"
)

func TestHelpRequestIdentity(t *testing.T) {
	now := time.Unix(1000,0)
	a, err := NewHelpRequest(1,2,"penalty",now,now.Add(time.Minute))
	if err != nil { t.Fatal(err) }
	b, err := NewHelpRequest(1,2,"penalty",now,now.Add(time.Minute))
	if err != nil { t.Fatal(err) }
	if a.RequestID == "" || b.RequestID == "" || a.RequestID == b.RequestID { t.Fatal("request identities not unique") }
	raw, err := json.Marshal(a)
	if err != nil { t.Fatal(err) }
	var restored HelpRequest
	if err := json.Unmarshal(raw,&restored); err != nil { t.Fatal(err) }
	if restored.RequestID != a.RequestID { t.Fatal("identity lost") }
}
