package treasurehunt
import "testing"
func TestNumericRewardBounds(t *testing.T){
 for _,c:=range []struct{event int;min,max int64}{{12,10000,100000},{14,100000,1000000}}{
  min,max,err:=numericRewardBounds(c.event)
  if err!=nil||min!=c.min||max!=c.max{t.Fatal("incorrect bounds",c.event,min,max,err)}
  for i:=0;i<100;i++{n,err:=drawNumericReward(c.event);if err!=nil||n<min||n>max{t.Fatal(n,err)}}
 }
 if _,err:=drawNumericReward(3);err==nil{t.Fatal("unsupported event accepted")}
}
