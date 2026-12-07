package treasurehunt

import "fmt"

// Default event record IDs from docs/database/game_data/TBL_MEVENT_MAP.json.
// Record IDs are not callback type codes. Cell 103 is the large chest.
var boardEventIDs = [BoardCellCount+1]int{
 0, 1, 3, 3, 3, 8, 16, 3, 4, 3, 3, 3, 9,
 3, 15, 3, 5, 3, 17, 3, 10, 3, 3, 13, 4, 3,
 3, 3, 8, 3, 3, 3, 5, 3, 15, 3, 9, 3, 3,
 18, 4, 3, 3, 3, 10, 3, 3, 3, 3, 11, 3, 3,
 3, 3, 5, 3, 3, 11, 3, 8, 3, 3, 4, 3, 15,
 3, 9, 3, 3, 3, 10, 3, 3, 3, 3, 3, 5, 3,
 3, 4, 3, 3, 3, 8, 3, 3, 3, 5, 19, 3, 15,
 9, 3, 3, 3, 4, 3, 3, 3, 10, 3, 3, 3, 6,
}

// CellEventID returns the effective event record, including persisted overrides.
func (s *State) CellEventID(cell int) (int,error) {
 if s==nil || cell<1 || cell>BoardCellCount { return 0,fmt.Errorf("treasure hunt: invalid board cell") }
 if id,ok:=s.NullGridMapData[cell]; ok {
  if id<1 || id>19 { return 0,fmt.Errorf("treasure hunt: invalid event override") }
  return id,nil
 }
 return boardEventIDs[cell],nil
}
