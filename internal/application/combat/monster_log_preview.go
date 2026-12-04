package combat

import (
 "context"
 domcombat "mcgame-server/internal/domain/combat"
 domainbossloot "mcgame-server/internal/domain/bossloot"
)

// DailyBossDropPreview returns independent roll chances, before quest bonuses
// and recipient allocation. It never rolls or grants rewards.
func (s *Service) DailyBossDropPreview(ctx context.Context, bossID int, templates []NPCTemplateData) []map[string]interface{} {
 out := make([]map[string]interface{}, 0)
 gm := s.getGameDataManager()
 add := func(cid, itemID, kind, rate, low, high, qid int, bound bool) {
  if rate <= 0 { return }
  if s.rewardTuningProvider != nil { rate = applyDropMultiplier(rate, s.rewardTuningProvider.DropMultiplier()) }
  if rate > 50000 { rate = 50000 }
  if !domainbossloot.IsCurrencyRewardType(kind) {
   if s.resolveRewardItemType(itemID, kind) == 0 { return }
   if low < 1 { low = 1 }
   if high < low { high = low }
  }
  out = append(out, map[string]interface{}{
   "creatureId": cid, "itemId": itemID, "type": kind, "chance": float64(rate)/500,
   "qtyMin": low, "qtyMax": high, "questId": qid, "bound": bound,
  })
 }
 if gm != nil {
  for _, tpl := range templates {
   for _, e := range gm.GetCreatureLootByCreatureID(tpl.ID) {
    add(tpl.ID, int(e.ItemID), int(e.Type), int(e.Rate), int(e.QtyMin), int(e.QtyMax), int(e.Qid), int(e.B)==1)
   }
  }
 }
 if s.bossLoot != nil {
  if nid,tier,ok := s.bossLoot.ResolveBossNIDByDailyID(ctx,bossID); ok {
   for _,e := range s.bossLoot.EntriesForBoss(nid,domainbossloot.SourceDaily,tier) {
    add(0,e.ItemID,e.Type,e.Rate,e.QtyMin,e.QtyMax,e.Qid,e.Bound)
   }
  }
 }
 return out
}

 // DailyBossStatsPreview uses the encounter and reward formulas without starting a battle.
func (s *Service) DailyBossStatsPreview(playerLevel int, templates []NPCTemplateData) map[string]interface{} {
 enemies := make([]*domcombat.Participant, 0, len(templates))
 stats := make([]interface{}, 0, len(templates))
 for _, tpl := range templates {
  tpl = NormalizeEncounterTemplateForPlayer(tpl, playerLevel)
  tpl = s.ApplyMonsterTuning(tpl, tpl.BossFlag > 0)
  level := tpl.Level
  if level <= 0 { level = 10 }
  enemy := domcombat.NewParticipant("preview", tpl.Name, domcombat.SideEnemy, true)
  enemy.Level = level
  enemy.IsAlive = false
  applyTemplateStats(enemy, tpl)
  enemies = append(enemies, enemy)
  stats = append(stats, map[string]interface{}{"name":tpl.Name,"level":level,"hp":enemy.MaxHP,"mp":enemy.MaxMP,"attack":enemy.Attack,"defense":enemy.Defense,"magicAttack":enemy.MagicAttack,"magicDefense":enemy.MagicDefense,"speed":enemy.Speed})
 }
 exp := domcombat.CalculateExpReward(playerLevel,enemies)
 if s.rewardTuningProvider != nil { exp = applyRewardMultiplier(exp,s.rewardTuningProvider.ExpMultiplier()) }
 return map[string]interface{}{"exp":exp,"boundSilver":domcombat.CalculateMoneyReward(enemies),"creatures":stats}
}
