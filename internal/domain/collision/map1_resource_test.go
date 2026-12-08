package collision

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"os"
	"testing"
)

// The original resource is preserved in frontend/s/res. Extract its
// DefineBinaryData tag without introducing a duplicate binary asset.
func TestOriginalMap1Resource(t *testing.T) {
	raw, err := os.ReadFile("../../../frontend/s/res/4081417bc8ccedcb4dadcdacc73615f4")
	if err != nil { t.Fatal(err) }
	if len(raw) < 8 { t.Fatal("short SWF") }
	body := raw[8:]
	switch string(raw[:3]) {
	case "FWS":
	case "CWS":
		r, err := zlib.NewReader(bytes.NewReader(body))
		if err != nil { t.Fatal(err) }
		defer r.Close()
		body, err = io.ReadAll(io.LimitReader(r, 1<<20))
		if err != nil { t.Fatal(err) }
	default:
		t.Fatal("unsupported SWF signature")
	}
	if len(body) < 1 { t.Fatal("missing RECT") }
	offset := (5+4*int(body[0]>>3)+7)/8+4
	var payload []byte
	for offset+2 <= len(body) {
		tag := binary.LittleEndian.Uint16(body[offset:])
		offset += 2
		size := int(tag & 63)
		if size == 63 {
			if offset+4 > len(body) { t.Fatal("truncated tag length") }
			size = int(binary.LittleEndian.Uint32(body[offset:]))
			offset += 4
		}
		if size < 0 || size > len(body)-offset { t.Fatal("truncated tag") }
		if tag>>6 == 87 && size >= 6 && binary.LittleEndian.Uint16(body[offset:]) == 9999 {
			payload = body[offset+6:offset+size]
			break
		}
		offset += size
	}
	if len(payload) != 12096 { t.Fatalf("unexpected payload size: %d", len(payload)) }
	m, err := DecodeZlib(2031,1531,payload)
	if err != nil { t.Fatal(err) }
	for _, c := range []struct{x,y int; walkable bool}{
		{1000,1000,true}, {310,1370,true}, {1320,750,false},
		{1290,1220,false}, {940,720,false}, {2030,1530,true},
		{2031,0,false}, {0,1531,false},
	} {
		if m.IsWalkable(c.x,c.y) != c.walkable {
			t.Errorf("unexpected collision at %d,%d",c.x,c.y)
		}
	}
}
