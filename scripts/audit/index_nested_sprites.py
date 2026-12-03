#!/usr/bin/env python3
from pathlib import Path
from PIL import Image, ImageDraw
import csv, json, shutil

root = Path("work")
out = Path("audit-report")
rows = []
for model_dir in sorted((root / "models").glob("*/*")):
    cls, variant = model_dir.parts[-2:]
    sprites = sorted((model_dir / "sprites").glob("*.gif"))
    if not sprites:
        raise SystemExit(f"No sprite GIFs for {cls}/{variant}")
    contact = Image.new("RGB", (8*180, ((min(len(sprites), 80)+7)//8)*150), "white")
    draw = ImageDraw.Draw(contact)
    for i, gif in enumerate(sprites[:80]):
        with Image.open(gif) as im:
            im.seek(0)
            frame = im.convert("RGBA")
            bg = Image.new("RGBA", frame.size, "white")
            bg.alpha_composite(frame)
            frame = bg.convert("RGB")
            frame.thumbnail((160, 112))
            x, y = (i%8)*180, (i//8)*150
            contact.paste(frame, (x+(160-frame.width)//2, y+4))
            draw.text((x+4, y+120), gif.stem[:26], fill="black")
            frame_count = getattr(im, "n_frames", 1)
        rel = Path("sprites") / cls / variant / gif.name
        target = out / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(gif, target)
        rows.append({"class": cls, "variant": variant, "sprite_file": gif.name,
                     "frames_rendered": frame_count, "path": rel.as_posix()})
    preview = out / "contact-sheets" / f"{cls}_{variant}.jpg"
    preview.parent.mkdir(parents=True, exist_ok=True)
    contact.save(preview, quality=88)
with (out / "sprite-index.csv").open("w", newline="", encoding="utf-8-sig") as f:
    w = csv.DictWriter(f, fieldnames=list(rows[0].keys()))
    w.writeheader(); w.writerows(rows)
summary = {
    "models": len(list((root / "models").glob("*/*"))),
    "exported_sprite_animations": len(rows),
    "subframes_requested_per_sprite": 32,
    "by_variant": {v: sum(1 for r in rows if r["variant"] == v)
                   for v in ("male-main", "female-main", "male-alternate", "female-alternate")},
    "note": "Exporta timelines de sprites internos; 32 subquadros solicitados. A semântica dos movimentos ainda requer inspeção."
}
(out / "sprite-summary.json").write_text(json.dumps(summary, indent=2), encoding="utf-8")
if summary["models"] != 24:
    raise SystemExit(f"Expected 24 models, got {summary['models']}")
print(json.dumps(summary))
