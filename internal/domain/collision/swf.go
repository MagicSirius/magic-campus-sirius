package collision

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
)

const maxSWFBytes = 64 << 20

// DecodeSWF extracts an explicitly identified DefineBinaryData character.
// Dimensions and character ID must be verified against the original class.
func DecodeSWF(raw []byte, characterID uint16, width, height int) (*Mask, error) {
	if len(raw) < 8 || len(raw) > maxSWFBytes { return nil, fmt.Errorf("invalid SWF size") }
	size := int64(binary.LittleEndian.Uint32(raw[4:8]))
	if size < 9 || size > maxSWFBytes { return nil, fmt.Errorf("invalid declared SWF size") }
	body := raw[8:]
	switch string(raw[:3]) {
	case "FWS":
	case "CWS":
		r, err := zlib.NewReader(bytes.NewReader(body))
		if err != nil { return nil, err }
		defer r.Close()
		body, err = io.ReadAll(io.LimitReader(r, size-7))
		if err != nil { return nil, err }
	default:
		return nil, fmt.Errorf("unsupported SWF signature")
	}
	if int64(len(body)) != size-8 { return nil, fmt.Errorf("SWF length mismatch") }
	offset := (5+4*int(body[0]>>3)+7)/8+4
	if offset > len(body) { return nil, fmt.Errorf("truncated SWF header") }
	var payload []byte
	for offset+2 <= len(body) {
		tag := binary.LittleEndian.Uint16(body[offset:])
		offset += 2
		n := uint32(tag & 63)
		if n == 63 {
			if offset+4 > len(body) { return nil, fmt.Errorf("truncated tag length") }
			n = binary.LittleEndian.Uint32(body[offset:])
			offset += 4
		}
		if uint64(n) > uint64(len(body)-offset) { return nil, fmt.Errorf("truncated tag") }
		end := offset+int(n)
		if tag>>6 == 87 && n >= 6 && binary.LittleEndian.Uint16(body[offset:]) == characterID {
			if payload != nil { return nil, fmt.Errorf("duplicate binary character") }
			payload = body[offset+6:end]
		}
		offset = end
		if tag>>6 == 0 { break }
	}
	if payload == nil { return nil, fmt.Errorf("binary character %d not found", characterID) }
	return DecodeZlib(width,height,payload)
}
