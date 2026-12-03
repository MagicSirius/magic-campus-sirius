package item

import (
    "context"
    "fmt"
    domainitem "mcgame-server/internal/domain/item"
)

type wingHoleAtomicRepository interface {
    OpenWingHoleAtomic(ctx context.Context, charID, wingID, materialID int64, wingTemplate, color, expected int) (int,int,int64,error)
}

// OpenWingHole delegates only to repositories supporting atomic persistence.
// Cached repositories must implement synchronization before enabling this RPC.
func (s *Service) OpenWingHole(ctx context.Context, charID, wingID, materialID int64, expected int) (int,int,int64,error) {
    wing,err:=s.GetItemByID(ctx,charID,wingID)
    if err!=nil || wing==nil || !wing.IsEquipment() || !wing.IsBound { return 0,0,0,fmt.Errorf("invalid wing") }
    tpl:=s.GetEquipmentTemplate(wing.TemplateID)
    if tpl==nil || int(tpl.Kind)!=13 { return 0,0,0,fmt.Errorf("invalid wing template") }
    color:=domainitem.EquipmentDisplayColorFromColorCode(wing.ColorCode)
    if displayContractInt(wing.Properties["holeNum"])!=expected { return 0,0,0,fmt.Errorf("wing socket state changed") }
    repo,ok:=s.itemRepo.(wingHoleAtomicRepository)
    if !ok { return 0,0,0,fmt.Errorf("atomic wing socket repository unavailable") }
    return repo.OpenWingHoleAtomic(ctx,charID,wingID,materialID,wing.TemplateID,color,expected)
}
