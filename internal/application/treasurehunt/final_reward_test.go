package treasurehunt

import "testing"

func TestFinalRewardPersistence(t *testing.T){
 s:=NewState();s.AtGridNum=101;s.XYSZNum=2
 r,err:=s.ReserveRoll("xy",6);if err!=nil{t.Fatal(err)}
 if err=s.ResolveFinishRoll(r.ID);err!=nil{t.Fatal(err)}
 if s.CompletionReward==nil||!validCompletionReward(*s.CompletionReward){t.Fatal("missing final reward")}
 reward:=*s.CompletionReward
 restored,err:=FromMap(s.ToMap());if err!=nil{t.Fatal(err)}
 if restored.CompletionReward==nil||*restored.CompletionReward!=reward{t.Fatal("reward changed")}
 if err=restored.ResolveFinishRoll(r.ID);err==nil{t.Fatal("duplicate finish")}
 if err=restored.resetAfterCompletionReward(r.ID);err!=nil{t.Fatal(err)}
 if restored.CompletionReward!=nil||restored.AtGridNum!=1||restored.XYSZNum!=1{t.Fatal("invalid reset")}
}
