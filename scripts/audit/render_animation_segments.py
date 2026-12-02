#!/usr/bin/env python3
"""Segment class SWF root timelines using GameResInst.addFrameScript labels."""
from pathlib import Path
from PIL import Image, ImageDraw
import argparse, csv, json, re

ACTIONS = {
    0: "repouso_respiracao",
    1: "corrida_rapida",
    2: "corrida_normal",
    3: "ataque",
    4: "sentar_ou_morto",
    5: "dano",
    6: "defesa",
    7: "magia",
    8: "nao_documentado_8",
    9: "nao_documentado_9",
    10: "nao_documentado_10",
}
def natural_key(path):
    nums = re.findall(r"\d+", path.stem)
    return (int(nums[-1]) if nums else 0, path.name)
def parse_events(script_path):
    source = script_path.read_text(encoding="utf-8", errors="replace")
    m = re.search(r"addFrameScript\((.*?)\);", source, re.S)
    if not m:
        raise RuntimeError(f"addFrameScript não encontrado: {script_path}")
    tokens = [x.strip() for x in m.group(1).split(",")]
    events = []
    for zero_index, function_name in zip(tokens[::2], tokens[1::2]):
        fm = re.search(
            r"internal function\s+" + re.escape(function_name) +
            r"\(\)\s*:\s*\*\s*\{(.*?)\}", source, re.S)
        if not fm:
            continue
        body = fm.group(1)
        label = re.search(r'gotoAndPlay\("([^"]+)"\)', body)
        if label:
            action = ("label", label.group(1))
        elif "stopAndCall" in body:
            action = ("stop", "STOP")
        else:
            action = ("other", "OTHER")
        events.append((int(zero_index) + 1, action[0], action[1]))
    return sorted(events)
def make_gif(frames, path):
    if not frames:
        return
    path.parent.mkdir(parents=True, exist_ok=True)
    frames[0].save(path, save_all=True, append_images=frames[1:],
                   duration=84, loop=0, disposal=2, optimize=True)
def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--models", required=True, help="TSV: class variant SWF-path")
    ap.add_argument("--work", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()
    work, out = Path(args.work), Path(args.out)
    (out / "sequences").mkdir(parents=True, exist_ok=True)
    (out / "unknown-behaviors").mkdir(parents=True, exist_ok=True)
    rows, unknown = [], []
    for line in Path(args.models).read_text().splitlines():
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        cls, variant, swf = line.split("\t")
        root = work / cls / variant
        script_candidates = list(root.rglob("GameResInst.as"))
        if len(script_candidates) != 1:
            raise RuntimeError(f"{cls}/{variant}: esperado 1 GameResInst.as, encontrados {len(script_candidates)}")
        frame_dir = root / "frames"
        frames = sorted(frame_dir.glob("*.png"), key=natural_key)
        if not frames:
            raise RuntimeError(f"Sem quadros exportados: {frame_dir}")
        events = parse_events(script_candidates[0])
        label_events = [(f, value) for f, kind, value in events if kind == "label"]
        for start, label in label_events:
            nxt = next(((f, kind, value) for f, kind, value in events if f > start), None)
            end = nxt[0] if nxt else len(frames) + 1
            # SWF frame numbers are 1-based; end is exclusive.
            selected = frames[max(0, start - 1):max(0, min(len(frames), end - 1))]
            if not selected:
                raise RuntimeError(f"Sequência sem quadros: {cls}/{variant}/{label} ({start}-{end})")
            imgs = []
            for fp in selected:
                im = Image.open(fp).convert("RGBA")
                bg = Image.new("RGBA", im.size, (255, 255, 255, 255))
                bg.alpha_composite(im)
                imgs.append(bg.convert("RGB"))
            direction, behavior = map(int, label.split("-"))
            action = ACTIONS.get(behavior, f"nao_documentado_{behavior}")
            rel = Path("sequences") / cls / variant / f"{label.replace('-', '_')}.gif"
            make_gif(imgs, out / rel)
            row = {
                "class": cls, "variant": variant, "label": label,
                "direction": direction, "behavior": behavior,
                "action_hint": action, "start_frame": start,
                "end_frame_exclusive": end, "frame_count": len(imgs),
                "next_event": nxt[2] if nxt else "END_OF_TIMELINE",
                "gif": rel.as_posix()
            }
            rows.append(row)
            if behavior >= 8:
                unknown.append((cls, variant, direction, behavior, imgs))
    with (out / "sequence-index.csv").open("w", newline="", encoding="utf-8-sig") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0].keys()))
        w.writeheader(); w.writerows(rows)
    # Contact sheets for unknown behavior IDs: six class rows x eight directions.
    for variant in ("male-main", "female-main", "male-alternate", "female-alternate"):
        for behavior in (8, 9, 10):
            entries = {(c, d): imgs for c, v, d, b, imgs in unknown
                       if v == variant and b == behavior}
            if not entries:
                continue
            cell_w, cell_h, cols = 240, 170, 8
            sheet = Image.new("RGB", (cols * cell_w, 6 * cell_h), "white")
            draw = ImageDraw.Draw(sheet)
            classes = ["soldado-engenheiro", "musico-espiritual", "medico-da-felicidade",
                       "atirador-magico", "cacador-do-sol", "lutador-artista"]
            for ri, cls in enumerate(classes):
                for direction in range(8):
                    imgs = entries.get((cls, direction))
                    x, y = direction * cell_w, ri * cell_h
                    draw.text((x + 4, y + 2), f"{cls} / dir {direction}", fill="black")
                    if not imgs:
                        draw.text((x + 8, y + 30), "ausente", fill="gray")
                        continue
                    picks = [imgs[0], imgs[len(imgs)//2], imgs[-1]]
                    thumb_w, thumb_h = 72, 118
                    for pi, im in enumerate(picks):
                        im.thumbnail((thumb_w, thumb_h))
                        sheet.paste(im, (x + 4 + pi * 78, y + 26))
            sheet.save(out / "unknown-behaviors" / f"{variant}_behavior-{behavior}.jpg", quality=88)
    summary = {
        "models": 24, "segmented_sequences": len(rows),
        "unknown_behavior_sequences": len(unknown),
        "behavior_ids": sorted({r["behavior"] for r in rows}),
        "sequence_count_by_variant": {
            v: sum(1 for r in rows if r["variant"] == v)
            for v in ("male-main", "female-main", "male-alternate", "female-alternate")
        },
        "note": "IDs 8, 9 e 10 permanecem sem nome semântico até inspeção visual."
    }
    (out / "summary.json").write_text(json.dumps(summary, indent=2, ensure_ascii=False), encoding="utf-8")
    if len(rows) != 888:
        raise SystemExit(f"Esperadas 888 sequências rotuladas, encontradas {len(rows)}")
    print(json.dumps(summary, ensure_ascii=False))
if __name__ == "__main__":
    main()
