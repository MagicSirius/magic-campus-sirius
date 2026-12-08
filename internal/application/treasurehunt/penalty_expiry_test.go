package treasurehunt
import ("testing"; "time")
func TestPenaltyExpiryRoundTrip(t *testing.T) {
 now := time.Date(2026,12,8,0,0,0,0,time.UTC)
 for _, tc := range []struct{kind int; auto bool; minutes int}{{1,false,2},{14,false,5},{15,false,5},{16,false,5},{17,false,5},{14,true,7}} {
  s:=NewState(); s.Play=tc.auto
  if err:=s.beginPenaltyAt(tc.kind,now);err!=nil{t.Fatal(err)}
  s,err:=FromMap(s.ToMap());if err!=nil{t.Fatal(err)}
  end:=now.Add(time.Duration(tc.minutes)*time.Minute)
  if err:=s.ExpirePenalty(end.Add(-time.Second));err!=nil||s.CanPlay{t.Fatal("early release",err)}
  if err:=s.ExpirePenalty(end);err!=nil||!s.CanPlay||s.PenaltyExpiresAt!=""{t.Fatal("expiry failed",err)}
 }
}
