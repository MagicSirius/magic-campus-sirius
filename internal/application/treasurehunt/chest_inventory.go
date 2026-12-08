package treasurehunt

import (
 "context"
 "fmt"

 domainitem "mcgame-server/internal/domain/item"
)

type chestInventory interface {
 GrantTreasureMaterial(context.Context,int64,int,int,bool)(*domainitem.Item,error)
 AddItemToSlot(context.Context,int64,int,domainitem.ItemType,int,bool,domainitem.SlotType)(*domainitem.Item,error)
}

// ClaimChestInventory returns the granted item only after the transaction commits.
func (s *Service) ClaimChestInventory(ctx context.Context,charID int64,rollID string,inventory chestInventory)(*State,*domainitem.Item,error) {
 if inventory==nil { return nil,nil,fmt.Errorf("treasure hunt: inventory unavailable") }
 var granted *domainitem.Item
 state,err:=s.ClaimChestAtomic(ctx,charID,rollID,func(txCtx context.Context,id int64,reward ChestReward) error {
  var err error
  if reward.Quantity!=1 { return fmt.Errorf("treasure hunt: invalid reward quantity") }
  if reward.MaterialLevel!=0 {
   granted,err=inventory.GrantTreasureMaterial(txCtx,id,reward.ItemID,reward.MaterialLevel,false)
  } else {
   if reward.ItemID!=5298 && reward.ItemID!=2335 { return fmt.Errorf("treasure hunt: invalid chest item") }
   granted,err=inventory.AddItemToSlot(txCtx,id,reward.ItemID,domainitem.ItemTypeConsumable,1,reward.ItemID==5298,domainitem.SlotTypeBag)
  }
  if err!=nil { return err }
  if granted==nil { return fmt.Errorf("treasure hunt: missing granted item") }
  return nil
 })
 if err!=nil { return nil,nil,err }
 return state,granted,nil
}
