package collision

import (
	"os"
	"testing"
)

func TestDecodeOriginalSWF(t *testing.T) {
	raw, err := os.ReadFile("../../../frontend/s/res/4081417bc8ccedcb4dadcdacc73615f4")
	if err != nil { t.Fatal(err) }
	m, err := DecodeSWF(raw,9999,2031,1531)
	if err != nil { t.Fatal(err) }
	if !m.IsWalkable(1000,1000) || m.IsWalkable(1320,750) {
		t.Fatal("unexpected original collision values")
	}
	if _, err := DecodeSWF(raw,0,2031,1531); err == nil { t.Fatal("accepted missing character") }
	if _, err := DecodeSWF(raw[:len(raw)/2],9999,2031,1531); err == nil { t.Fatal("accepted truncated SWF") }
}
