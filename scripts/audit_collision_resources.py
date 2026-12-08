#!/usr/bin/env python3
"""Read-only inventory; presence does not establish valid collision dimensions."""
import hashlib
import json
from pathlib import Path
from collections import Counter

ROOT = Path(__file__).resolve().parents[1]

def inventory():
    maps = json.loads((ROOT / "docs/database/game_data/TBL_MAP.json").read_text(encoding="utf-8"))["records"]
    rows = []
    for m in maps:
        code = str(m["resCode"])
        if len(code) != 13 or not code.startswith("1015015") or not code.isdigit():
            rows.append({"map_id": m["id"], "status": "unknown_code"})
            continue
        logical = f"resource/scene/SCENE_FOLDER_{code[-6:]}/MAP_HIT_NEW.swf"
        digest = hashlib.md5(logical.encode("utf-8")).hexdigest()
        path = ROOT / "frontend/s/res" / digest
        status = "missing"
        if path.is_file():
            with path.open("rb") as f:
                status = "swf_candidate" if f.read(3) in (b"FWS", b"CWS", b"ZWS") else "unknown_format"
        rows.append({"map_id": m["id"], "res_code": code, "logical_path": logical,
                     "resource": digest, "status": status})
    return {"counts": dict(Counter(r["status"] for r in rows)),
            "unique_resources": len({r["resource"] for r in rows if "resource" in r}),
            "maps": rows}

if __name__ == "__main__":
    print(json.dumps(inventory(), ensure_ascii=False, indent=2))
