package treasurehunt
import "testing"
func TestEncounterRules(t *testing.T){
 for event:=7;event<=10;event++{
  tier,err:=EncounterDifficulty(event)
  if err!=nil||tier!=event-6{t.Fatal(event,tier,err)}
  for _,victory:=range []bool{true,false}{
   s:=NewState()
   s.XYSZNum=2
   s.NullGridMapData[2]=event
   r,err:=s.ReserveRoll("xy",1)
   if err!=nil{t.Fatal(err)}
   if err:=s.ResolveEncounterResult(r.ID,victory);err!=nil{t.Fatal(err)}
   if s.AtGridNum!=2||s.PendingRoll!=nil||s.XYSZNum!=1||s.CanPlay!=victory{t.Fatal("incorrect encounter settlement")}
   if !victory&&(s.PenaltyType!=1||s.PenaltyExpiresAt==""){t.Fatal("missing defeat penalty")}
   if err:=s.ResolveEncounterResult(r.ID,victory);err==nil{t.Fatal("duplicate accepted")}
  }
 }
 if _,err:=EncounterDifficulty(11);err==nil{t.Fatal("invalid event accepted")}
}
