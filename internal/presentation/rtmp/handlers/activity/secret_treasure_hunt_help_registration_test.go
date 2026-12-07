package activity

import (
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"
)

func TestTreasureHuntHelpRPCRegistration(t *testing.T) {
	h := NewHandler(nil,nil)
	d := rtmp.NewRPCDispatcher()
	h.RegisterHandlers(d)
	for _, name := range []string{"getFriendOnlList","STHForHelp","STHCancelTrip","friendSecTreaHuntJiechu"} {
		if !d.HasHandler(name) { t.Fatalf("RPC %q not registered",name) }
	}
}
