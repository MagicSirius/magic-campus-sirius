package treasurehunt

import "testing"

func TestBoardCatalogue(t *testing.T) {
 s:=NewState()
 for i:=1;i<=BoardCellCount;i++ { id,err:=s.CellEventID(i); if err!=nil || id<1 || id>19 { t.Fatalf("invalid cell %d",i) } }
 for cell,want:=range map[int]int{1:1,5:8,14:15,49:11,103:6} { got,_:=s.CellEventID(cell); if got!=want { t.Fatalf("cell %d: got %d want %d",cell,got,want) } }
 s.NullGridMapData[2]=4
 got,_:=s.CellEventID(2); if got!=4 { t.Fatal("override ignored") }
 s.XYSZNum=1
 r,err:=s.ReserveRoll("xy",1); if err!=nil { t.Fatal(err) }
 if err:=s.ResolvePathRoll(r.ID,3); err==nil { t.Fatal("chest treated as ordinary path") }
}
