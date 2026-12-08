package item

import "testing"

func TestTreasureMaterialColor(t *testing.T) {
 for _,id:=range []int{7,18,21,22,23,24,25,26,27,28} {
  for _,level:=range []int{4,5} {
   color,err:=treasureMaterialColor(id,level)
   if err!=nil || color!=level-1 { t.Fatalf("material %d level %d: %d %v",id,level,color,err) }
  }
 }
 if _,err:=treasureMaterialColor(2335,4);err==nil { t.Fatal("nonmaterial accepted") }
 if _,err:=treasureMaterialColor(7,0);err==nil { t.Fatal("invalid level accepted") }
}
