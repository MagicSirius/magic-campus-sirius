package item

import (
 "context"
 "fmt"

 domainitem "github.com/luthebao/mcgame/internal/domain/item"
)

func treasureMaterialColor(templateID, level int) (int,error) {
 switch templateID {
 case 7,18,21,22,23,24,25,26,27,28:
 default:
  return 0,fmt.Errorf("unsupported treasure material")
 }
 if level!=4 && level!=5 { return 0,fmt.Errorf("unsupported treasure material level") }
 return level-1,nil
}

// GrantTreasureMaterial creates one material in a separate bag slot.
// Caller must supply the reward transaction context.
func (s *Service) GrantTreasureMaterial(ctx context.Context,charID int64,templateID,level int,bound bool)(*domainitem.Item,error) {
 color,err:=treasureMaterialColor(templateID,level)
 if err!=nil { return nil,err }
 if charID<=0 || s.gameDataRec==nil { return nil,fmt.Errorf("invalid material grant") }
 tpl:=s.gameDataRec.GetItem(templateID)
 if tpl==nil || int(tpl.Kind)!=6 { return nil,fmt.Errorf("material template unavailable") }
 maxSlots:=s.getMaxSlots(ctx,charID,domainitem.SlotTypeBag)
 slot,err:=s.itemRepo.FindFirstEmptySlot(ctx,charID,domainitem.SlotTypeBag,maxSlots)
 if err!=nil { return nil,err }
 if slot<0 || slot>=maxSlots { return nil,fmt.Errorf("inventory full") }
 it:=domainitem.NewItem(charID,templateID,domainitem.ItemTypeMaterial,domainitem.SlotTypeBag,slot)
 it.IsBound=bound
 it.ColorCode=color
 it.Properties["level"]=level
 it.Properties["itemLevel"]=level
 if err:=s.itemRepo.Create(ctx,it); err!=nil { return nil,err }
 return it,nil
}
