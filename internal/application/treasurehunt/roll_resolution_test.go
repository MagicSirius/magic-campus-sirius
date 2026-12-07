package treasurehunt

import "testing"

func TestResolvePathRoll(t *testing.T) {
 s:=NewState(); s.XYSZNum=2
 r,err:=s.ReserveRoll("xy",3); if err!=nil { t.Fatal(err) }
 if err:=s.ResolvePathRoll("wrong",3); err==nil { t.Fatal("stale roll accepted") }
 if err:=s.ResolvePathRoll(r.ID,4); err==nil { t.Fatal("unimplemented reward accepted") }
 if s.AtGridNum!=1 || s.PendingRoll==nil { t.Fatal("failed resolution changed state") }
 if err:=s.ResolvePathRoll(r.ID,3); err!=nil { t.Fatal(err) }
 if s.AtGridNum!=4 || s.PendingRoll!=nil || s.XYSZNum!=1 { t.Fatal("incorrect movement") }
 if err:=s.ResolvePathRoll(r.ID,3); err==nil { t.Fatal("replay accepted") }
 next,err:=s.ReserveRoll("xy",1); if err!=nil { t.Fatal(err) }
 if err:=s.ResolvePathRoll(r.ID,3); err==nil || s.PendingRoll.ID!=next.ID { t.Fatal("old roll resolved new movement") }
}
func TestResolvePathRollFinishBlocked(t *testing.T) {
 s:=NewState(); s.AtGridNum=101; s.XYSZNum=1
 r,err:=s.ReserveRoll("xy",6); if err!=nil { t.Fatal(err) }
 if err:=s.ResolvePathRoll(r.ID,3); err==nil || s.AtGridNum!=101 { t.Fatal("finish bypassed") }
}
