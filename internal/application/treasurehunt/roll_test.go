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
 r,err:=s.ReserveRoll("xy",2)
 if err!=nil || r.Destination!=103 || r.Steps!=2 || s.XYSZNum!=0 { t.Fatal("overshoot must stop at final cell and consume one die") }
 s=NewState(); s.XYSZNum=1
 s.CanPlay=false
 if _,err:=s.ReserveRoll("xy",1); err==nil { t.Fatal("penalized roll allowed") }
}

func TestRollDestination(t *testing.T) {
 for _, tc := range []struct{origin,steps,want int}{{101,6,103},{102,1,103},{1,6,7}} {
  if got:=rollDestination(tc.origin,tc.steps); got!=tc.want { t.Fatalf("destination %d want %d",got,tc.want) }
 }
}
