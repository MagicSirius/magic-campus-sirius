package treasurehunt

import "testing"

func TestCompletionCycle(t *testing.T) {
 s:=NewState(); s.AtGridNum=101; s.XYSZNum=3; s.PTSZNum=8; s.AllSZBuyNum=12; s.DailyResetDate="2026-12-07"
 r,err:=s.ReserveRoll("xy",6); if err!=nil { t.Fatal(err) }
 if err:=s.ResolveFinishRoll(r.ID); err!=nil { t.Fatal(err) }
 loaded,err:=FromMap(s.ToMap()); if err!=nil { t.Fatal(err) }
 if loaded.CompletionID!=r.ID || loaded.AtGridNum!=103 { t.Fatal("completion lost") }
 if _,err:=loaded.ReserveRoll("xy",1); err==nil { t.Fatal("roll before claim") }
 if err:=loaded.resetAfterCompletionReward("wrong"); err==nil { t.Fatal("wrong claim accepted") }
 if err:=loaded.resetAfterCompletionReward(r.ID); err!=nil { t.Fatal(err) }
 if loaded.AtGridNum!=1 || loaded.XYSZNum!=2 || loaded.PTSZNum!=8 || loaded.AllSZBuyNum!=12 || loaded.DailyResetDate!="2026-12-07" { t.Fatal("cycle reset changed daily allowance") }
 if err:=loaded.resetAfterCompletionReward(r.ID); err==nil { t.Fatal("duplicate claim accepted") }
}
