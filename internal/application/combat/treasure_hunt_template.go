package combat

import (
 "fmt"
 "mcgame-server/internal/gamedata/models"
)

// BuildTreasureHuntTemplate uses a real catalogue creature and a local copy.
// Difficulty multipliers are provisional Sirius balancing, not original data.
// Do not launch via ordinary PvE until reward suppression is implemented.
func BuildTreasureHuntTemplate(creature *models.CreatureTemplate, playerLevel, tier int)(NPCTemplateData,error){
 if creature==nil || creature.ID<=0 || creature.ResCode<=0 || playerLevel<=0 || tier<1 || tier>4{return NPCTemplateData{},fmt.Errorf("invalid treasure hunt creature")}
 t:=CalculateCreatureStats(creature,playerLevel)
 factor:=[]float64{1,1.25,1.5,2}[tier-1]
 t.Life=scaleMonsterStat(t.Life,factor)
 t.Attack=scaleMonsterStat(t.Attack,factor)
 t.MagicAttack=scaleMonsterStat(t.MagicAttack,factor)
 t.Defense=scaleMonsterStat(t.Defense,factor)
 t.MagicDefense=scaleMonsterStat(t.MagicDefense,factor)
 return t,nil
}
