package collision

import (
	"bytes"
	"compress/zlib"
	"testing"
)

func TestMask(t *testing.T) {
	data := []byte{0x81, 0x01}
	m, err := NewMask(5, 2, data)
	if err != nil { t.Fatal(err) }
	data[0] = 0
	for _, c := range []struct{x,y int; want bool}{
		{0,0,true}, {1,0,false}, {2,1,true}, {3,1,true}, {4,1,false},
		{5,0,false}, {0,2,false}, {-1,0,false}, {0,-1,false},
	} {
		if got := m.IsWalkable(c.x,c.y); got != c.want {
			t.Errorf("(%d,%d): got %v want %v", c.x,c.y,got,c.want)
		}
	}
}

func TestDecodeZlib(t *testing.T) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	if _, err := w.Write([]byte{0x02}); err != nil { t.Fatal(err) }
	if err := w.Close(); err != nil { t.Fatal(err) }
	m, err := DecodeZlib(2,1,b.Bytes())
	if err != nil { t.Fatal(err) }
	if m.IsWalkable(0,0) || !m.IsWalkable(1,0) { t.Fatal("incorrect bit order") }
	if _, err := DecodeZlib(2,1,[]byte("bad")); err == nil { t.Fatal("accepted invalid zlib") }
	if _, err := DecodeZlib(2,1,b.Bytes()[:b.Len()-2]); err == nil { t.Fatal("accepted truncated zlib") }
}

func TestInvalidMask(t *testing.T) {
	for _, c := range [][2]int{{0,1},{1,0},{-1,2},{maxMaskBytes*8,2},{9,1}} {
		if _, err := NewMask(c[0],c[1],[]byte{1}); err == nil { t.Errorf("accepted %v",c) }
	}
}
