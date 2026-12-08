package treasurehunt

import "testing"

func TestCompletionRewardPool(t *testing.T) {
 if _,err:=completionRewardPool(nil); err==nil { t.Fatal("missing inherited pool accepted") }
 if _,err:=completionRewardPool([]int{0}); err==nil { t.Fatal("invalid item accepted") }
 pool,err:=completionRewardPool([]int{28,5298,5298}); if err!=nil { t.Fatal(err) }
 if len(pool)!=21 { t.Fatalf("expected 21 unique IDs, got %d",len(pool)) }
 seen:=map[int]bool{}
 for _,id:=range pool { if seen[id] { t.Fatal("duplicate item") }; seen[id]=true }
 for _,id:=range confirmedCompletionRewards { if !seen[id] { t.Fatal("missing confirmed item") } }
 for i:=0;i<100;i++ { id,err:=drawCompletionReward([]int{5298}); if err!=nil || !seen[id] { t.Fatalf("invalid draw %d: %v",id,err) } }
}
