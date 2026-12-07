package treasurehunt

import (
 "testing"
 "time"
)

func TestHelpRequestResponse(t *testing.T) {
 now := time.Unix(1000, 0)
 for _, tc := range []struct {
 name string
 actor int64
 penalty string
 offset time.Duration
 accepted bool
 want string
 }{
 {"third party", 3, "p1", 0, true, "pending"},
 {"stale penalty", 2, "p2", 0, true, "pending"},
 {"expired", 2, "p1", time.Minute, true, "pending"},
 {"accept", 2, "p1", 0, true, "accepted"},
 {"decline", 2, "p1", 0, false, "declined"},
 } {
 t.Run(tc.name, func(t *testing.T) {
 r, err := NewHelpRequest(1, 2, "p1", now, now.Add(time.Minute))
 if err != nil { t.Fatal(err) }
 err = r.Respond(tc.actor, tc.accepted, tc.penalty, now.Add(tc.offset))
 if (err != nil) != (tc.want == "pending") || r.Status != tc.want {
 t.Fatalf("response: status=%s err=%v", r.Status, err)
 }
 if tc.want != "pending" && r.Respond(2, true, "p1", now) == nil {
 t.Fatal("resolved request accepted replay")
 }
 })
 }
 if _, err := NewHelpRequest(1, 1, "p1", now, now.Add(time.Minute)); err == nil {
 t.Fatal("self help accepted")
 }
}
