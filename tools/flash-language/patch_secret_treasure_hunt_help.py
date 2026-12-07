import argparse
import re
from pathlib import Path

p = argparse.ArgumentParser()
p.add_argument("source", type=Path)
p.add_argument("--check", action="store_true")
a = p.parse_args()
s = a.source.read_text(encoding="utf-8")
signature = r"OnSTHForHelp\(name:Object,\s*fromId:Number\)"
if not a.check:
    s, n = re.subn(signature, "OnSTHForHelp(name:Object, fromId:Number, requestId:String = null, penaltyId:String = null)", s)
    if n != 1:
        raise SystemExit("Unexpected help signature")
    start = s.index("public function OnSTHForHelp(")
    end = s.index("public function ", start + 16)
    part = s[start:end]
    for old, new in [
        ("if (name)", "if (name && requestId && penaltyId)"),
        ("fromId, true, _core.cid)", "fromId, true, _core.cid, requestId, penaltyId)"),
        ("fromId, false, _core.cid)", "fromId, false, _core.cid, requestId, penaltyId)"),
    ]:
        if part.count(old) != 1:
            raise SystemExit("Unexpected help expression: " + old)
        part = part.replace(old, new)
    s = s[:start] + part + s[end:]
    s = s.replace("{name} xin bạn giúp giải trừ buff", "{name} pede sua ajuda para remover a penalidade.")
    s = s.replace("Bạn đã được giải trừ buff", "Sua penalidade foi removida.")
    a.source.write_text(s, encoding="utf-8")
start = s.index("public function OnSTHForHelp(")
end = s.index("public function ", start + 16)
part = s[start:end]
for pattern in [
    r"requestId:String\s*=\s*null",
    r"penaltyId:String\s*=\s*null",
    r"fromId,\s*true,\s*_core.cid,\s*requestId,\s*penaltyId",
    r"fromId,\s*false,\s*_core.cid,\s*requestId,\s*penaltyId",
    r"name.*&&.*requestId.*&&.*penaltyId",
]:
    if not re.search(pattern, part):
        raise SystemExit("Missing compiled help expression: " + pattern)
print("Help prompt correlation verified")
