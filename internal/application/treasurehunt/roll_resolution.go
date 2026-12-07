package treasurehunt

import "fmt"

// ResolvePathRoll resolves only a verified ordinary path cell. The caller
// must supply the effective cell type from the authoritative board catalogue.
// Reward, battle, trap and finish cells require their own transactional handlers.
func (s *State) ResolvePathRoll(rollID string, cellType int) error {
 if err:=s.Validate(); err!=nil { return err }
 r:=s.PendingRoll
 if r==nil || rollID=="" || r.ID!=rollID { return fmt.Errorf("treasure hunt: stale or missing roll") }
 if !s.CanPlay || s.PenaltyType!=0 || s.PenaltyID!="" { return fmt.Errorf("treasure hunt: movement blocked") }
 if cellType!=3 || r.Destination==BoardCellCount { return fmt.Errorf("treasure hunt: cell resolution unavailable") }
 s.AtGridNum=r.Destination
 s.PendingRoll=nil
 return nil
}
