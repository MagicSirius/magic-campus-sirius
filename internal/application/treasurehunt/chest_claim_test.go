package treasurehunt

import (
 "context"
 "errors"
 "testing"
)

func TestChestClaimRetry(t *testing.T) {
 s:=NewState()
 s.AtGridNum=7
 s.XYSZNum=2
 roll,err:=s.ReserveRoll("xy",1)
 if err!=nil { t.Fatal(err) }
 reward:=*roll.Reward
 full:=errors.New("inventory full")
 if err:=resolveChestReward(context.Background(),s,1,roll.ID,func(context.Context,int64,ChestReward)error{return full}); !errors.Is(err,full) { t.Fatal(err) }
 if s.AtGridNum!=7 || s.PendingRoll==nil || *s.PendingRoll.Reward!=reward || s.XYSZNum!=1 { t.Fatal("failed claim changed state") }
 calls:=0
 grant:=func(_ context.Context,id int64,r ChestReward)error{
  calls++
  if id!=1 || r!=reward { t.Fatal("incorrect reward") }
  return nil
 }
 if err:=resolveChestReward(context.Background(),s,1,roll.ID,grant);err!=nil { t.Fatal(err) }
 if s.AtGridNum!=8 || s.PendingRoll!=nil || s.XYSZNum!=1 { t.Fatal("incorrect resolution") }
 if err:=resolveChestReward(context.Background(),s,1,roll.ID,grant);err==nil || calls!=1 { t.Fatal("duplicate grant") }
}
