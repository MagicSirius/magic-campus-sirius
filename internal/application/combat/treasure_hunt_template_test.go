package combat

import (
 "testing"
 "mcgame-server/internal/gamedata/models"
)
func TestTreasureHuntTemplate(t *testing.T){
 c:=&models.CreatureTemplate{ID:1,ResCode:2060100000001,Name:"test",Life:3500,GrowBase:1}
 base:=CalculateCreatureStats(c,80)
 for tier,factor:=range []float64{1,1.25,1.5,2}{
  got,err:=BuildTreasureHuntTemplate(c,80,tier+1)
  if err!=nil||got.Level!=80||got.ID!=1||got.Life!=scaleMonsterStat(base.Life,factor)||got.Attack!=scaleMonsterStat(base.Attack,factor){t.Fatal(tier,got,err)}
 }
 if _,err:=BuildTreasureHuntTemplate(c,80,5);err==nil{t.Fatal("invalid tier accepted")}
 if _,err:=BuildTreasureHuntTemplate(nil,80,1);err==nil{t.Fatal("nil creature accepted")}
}
