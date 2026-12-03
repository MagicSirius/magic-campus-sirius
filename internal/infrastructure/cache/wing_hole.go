package cache

import (
    "context"
    "fmt"
)

type wingHoleAtomicDelegate interface {
    OpenWingHoleAtomic(ctx context.Context, charID, wingID, materialID int64, wingTemplate, color, expected int) (int,int,int64,error)
}

func (r *CachedItemRepository) OpenWingHoleAtomic(ctx context.Context, charID, wingID, materialID int64, wingTemplate, color, expected int) (int,int,int64,error) {
    repo,ok:=r.delegate.(wingHoleAtomicDelegate)
    if !ok { return 0,0,0,fmt.Errorf("atomic wing persistence unavailable") }
    r.cache.persistenceMu.Lock()
    defer r.cache.persistenceMu.Unlock()
    data:=r.cache.GetPlayer(charID)
    if data==nil { return 0,0,0,fmt.Errorf("active player cache required") }
    if err:=r.cache.persistPlayerDataLocked(ctx,data);err!=nil { return 0,0,0,err }
    data.mu.Lock()
    wing,material,ch:=data.Items[wingID],data.Items[materialID],data.Character
    if wing==nil || material==nil || ch==nil || (ch.SelectedMoneyType!=1 && ch.SelectedMoneyType!=2) {
        data.mu.Unlock()
        return 0,0,0,fmt.Errorf("invalid cached wing operation")
    }
    encoded,remaining,balance,err:=repo.OpenWingHoleAtomic(ctx,charID,wingID,materialID,wingTemplate,color,expected)
    if err!=nil { data.mu.Unlock();return 0,0,0,err }
    if wing.Properties==nil { wing.Properties=make(map[string]interface{}) }
    wing.Properties["holeNum"]=encoded
    if remaining==0 { delete(data.Items,materialID) } else { material.StackCount=remaining }
    if ch.SelectedMoneyType==2 { ch.Money=balance } else { ch.MoneyBind=balance }
    data.mu.Unlock()
    if err:=r.cache.saveToRedis(ctx,data);err!=nil {
        _=r.cache.deleteFromRedis(ctx,charID)
    }
    if r.cache.warmLoader!=nil { _=r.cache.warmLoader.DeleteFromRedis(ctx,charID) }
    return encoded,remaining,balance,nil
}
