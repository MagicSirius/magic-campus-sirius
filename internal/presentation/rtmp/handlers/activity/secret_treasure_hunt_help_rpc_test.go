package activity

import (
 "math"
 "testing"
)

func TestTreasureHelpExactID(t *testing.T) {
 for _, v := range []interface{}{float64(1.5), float64(0), math.NaN(), math.Inf(1), float64(9007199254740992), int64(-1), "1", nil} {
  if _, ok := parseTreasureHelpID(v); ok { t.Fatalf("accepted invalid ID %v", v) }
 }
 for _, v := range []interface{}{float64(1), int64(1), int32(1), int(1)} {
  if id, ok := parseTreasureHelpID(v); !ok || id != 1 { t.Fatalf("rejected valid ID %v", v) }
 }
}
func TestTreasureHelpClosedEvenInPanelTestMode(t *testing.T) {
 t.Setenv("SIRIUS_SECRET_TREASURE_HUNT_TEST_MODE", "true")
 h := &Handler{}
 if _, err := h.STHForHelp(nil,nil); err == nil { t.Fatal("request allowed") }
 if _, err := h.STHCancelTrip(nil,nil); err == nil { t.Fatal("response allowed") }
 if _, err := h.GetFriendOnlList(nil,nil); err == nil { t.Fatal("list allowed") }
 if _, err := h.FriendSecTreaHuntJiechu(nil,nil); err == nil { t.Fatal("refresh allowed") }
}
