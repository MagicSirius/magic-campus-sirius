package treasurehunt

import (
 "crypto/rand"
 "fmt"
 "math/big"
)

// Confirmed additional final chest rewards, supplied by the game operator.
// This is not the complete pool: small/medium chest and superior gem IDs
// must be recovered before enabling the completion claim RPC.
var confirmedCompletionRewards = [...]int{28,27,26,25,23,22,21,18,24,7,1652,1653,1654,1655,1656,279,278,277,276,275}

// completionRewardPool deduplicates item IDs so each distinct item has
// equal probability. The caller must provide the verified inherited pool.
func completionRewardPool(inherited []int) ([]int,error) {
 if len(inherited)==0 { return nil,fmt.Errorf("treasure hunt: inherited rewards unavailable") }
 seen:=map[int]bool{}
 pool:=[]int{}
 for _,group:=range [][]int{confirmedCompletionRewards[:],inherited} {
  for _,id:=range group {
   if id<=0 { return nil,fmt.Errorf("treasure hunt: invalid reward item") }
   if !seen[id] { seen[id]=true; pool=append(pool,id) }
  }
 }
 return pool,nil
}

// drawCompletionReward returns one item template ID; quantity is always one.
// Not connected to live claims until the full catalogue is verified.
func drawCompletionReward(inherited []int)(int,error) {
 pool,err:=completionRewardPool(inherited); if err!=nil { return 0,err }
 n,err:=rand.Int(rand.Reader,big.NewInt(int64(len(pool)))); if err!=nil { return 0,err }
 return pool[n.Int64()],nil
}
