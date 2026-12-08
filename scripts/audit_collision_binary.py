import json
import struct
import zlib
from audit_collision_resources import ROOT, inventory

LIMIT = 64 * 1024 * 1024

def inflate(data, limit=LIMIT):
    d = zlib.decompressobj()
    out = d.decompress(data, limit + 1)
    if len(out) > limit or not d.eof or d.unconsumed_tail:
        raise ValueError("invalid or oversized compressed stream")
    return out

def inspect(path):
    raw = path.read_bytes()
    if len(raw) < 9:
        raise ValueError("short SWF")
    size = struct.unpack_from("<I", raw, 4)[0]
    if not 9 <= size <= LIMIT:
        raise ValueError("invalid SWF size")
    if raw[:3] == b"CWS":
        body = inflate(raw[8:], size - 8)
    elif raw[:3] == b"FWS":
        body = raw[8:]
    else:
        raise ValueError("unsupported SWF format")
    if len(body) != size - 8:
        raise ValueError("SWF size mismatch")
    pos = (5 + 4 * (body[0] >> 3) + 7) // 8 + 4
    candidates = []
    while pos + 2 <= len(body):
        tag = struct.unpack_from("<H", body, pos)[0]
        pos += 2
        length = tag & 63
        if length == 63:
            length = struct.unpack_from("<I", body, pos)[0]
            pos += 4
        end = pos + length
        if end > len(body):
            raise ValueError("truncated tag")
        if tag >> 6 == 87 and length >= 6:
            cid = struct.unpack_from("<H", body, pos)[0]
            payload = body[pos+6:end]
            entry = {"character_id": cid, "compressed_bytes": len(payload)}
            try:
                bits = inflate(payload)
                entry["decoded_bytes"] = len(bits)
                entry["set_bits"] = sum(b.bit_count() for b in bits)
            except (ValueError, zlib.error) as e:
                entry["error"] = str(e)
            candidates.append(entry)
        pos = end
        if tag >> 6 == 0:
            break
    return candidates

def main():
    resources = {}
    for m in inventory()["maps"]:
        digest = m.get("resource")
        if not digest:
            continue
        if digest not in resources:
            entry = {"maps": [], "candidates": []}
            resources[digest] = entry
            try:
                entry["candidates"] = inspect(ROOT / "frontend/s/res" / digest)
            except (OSError, ValueError, struct.error, zlib.error) as e:
                entry["error"] = str(e)
        resources[digest]["maps"].append(m["map_id"])
    print(json.dumps(resources, indent=2))

if __name__ == "__main__":
    main()
