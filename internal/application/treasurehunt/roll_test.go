package treasurehunt

import "testing"

func TestReserveRoll(t *testing.T) {
 s:=NewState()
 s.XYSZNum=2
 r,err:=s.ReserveRoll("xy",6)
 if err!=nil || r.Steps!=6 || s.XYSZNum!=1 || s.AtGridNum!=1 { t.Fatalf("unexpected roll: %v %v",r,err) }
 loaded,err:=FromMap(s.ToMap())
 if err!=nil || loaded.PendingRoll==nil || loaded.PendingRoll.ID!=r.ID { t.Fatal("pending roll lost") }
 if _,err:=loaded.ReserveRoll("xy",1); err==nil || loaded.XYSZNum!=1 { t.Fatal("duplicate roll allowed") }
}
func TestReserveNormalRoll(t *testing.T) {
 s:=NewState(); s.PTSZNum=1
 r,err:=s.ReserveRoll("pt",0)
 if err!=nil || r.Steps<1 || r.Steps>6 || s.PTSZNum!=0 { t.Fatalf("invalid normal roll: %v %v",r,err) }
}
func TestReserveRollInvalid(t *testing.T) {
 s:=NewState(); s.XYSZNum=1
 if _,err:=s.ReserveRoll("xy",7); err==nil { t.Fatal("invalid steps") }
 s.AtGridNum=102
 if _,err:=s.ReserveRoll("xy",2); err==nil || s.XYSZNum!=1 || s.PendingRoll!=nil { t.Fatal("overshoot consumed dice") }
 s.CanPlay=false
 if _,err:=s.ReserveRoll("xy",1); err==nil { t.Fatal("penalized roll allowed") }
}
