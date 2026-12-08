package treasurehunt

import ("crypto/rand";"math/big";"fmt")

// Sirius-specific rules, not recovered original server values.
func numericRewardBounds(event int)(int64,int64,error){
 switch event {
 case 12:return 10000,100000,nil
 case 14:return 100000,1000000,nil
 default:return 0,0,fmt.Errorf("treasure hunt: unsupported numeric reward")
 }
}
func drawNumericReward(event int)(int64,error){
 min,max,err:=numericRewardBounds(event)
 if err!=nil{return 0,err}
 n,err:=rand.Int(rand.Reader,big.NewInt(max-min+1))
 if err!=nil{return 0,err}
 return min+n.Int64(),nil
}
