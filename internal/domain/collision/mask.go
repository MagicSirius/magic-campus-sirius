package collision

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

// Mask stores a row-major, LSB-first Flash collision bitmap.
type Mask struct {
	width, height int
	data []byte
}

const maxMaskBytes = 64 << 20

func maskSize(width, height int) (int, error) {
	if width <= 0 || height <= 0 || width > maxMaskBytes*8/height {
		return 0, fmt.Errorf("invalid collision dimensions")
	}
	return (width*height+7)/8, nil
}

// NewMask copies the decompressed bitmap. Trailing bytes are permitted
// because the Flash export may contain padding.
func NewMask(width, height int, data []byte) (*Mask, error) {
	n, err := maskSize(width, height)
	if err != nil { return nil, err }
	if len(data) < n || len(data) > maxMaskBytes {
		return nil, fmt.Errorf("invalid collision bitmap length: %d", len(data))
	}
	return &Mask{width: width, height: height, data: append([]byte(nil), data[:n]...)}, nil
}

// DecodeZlib reads the compressed ClassBytes payload, not the SWF wrapper.
func DecodeZlib(width, height int, compressed []byte) (*Mask, error) {
	if _, err := maskSize(width, height); err != nil { return nil, err }
	r, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil { return nil, err }
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, maxMaskBytes+1))
	if err != nil { return nil, err }
	return NewMask(width, height, data)
}

// IsWalkable uses strict pixel bounds to prevent row aliasing at x == width.
func (m *Mask) IsWalkable(x, y int) bool {
	if m == nil || x < 0 || y < 0 || x >= m.width || y >= m.height { return false }
	i := y*m.width+x
	return m.data[i/8] & (1 << uint(i%8)) != 0
}
