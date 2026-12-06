#!/usr/bin/env python3
"""Convert audited class-animation GIF previews into PNG sprite strips.

The GIF previews are audit outputs, not production assets. This exporter keeps
each source sequence separate, preserves per-frame delays, and emits a JSON
manifest with frame rectangles. It never changes the original SWF/GIF files.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import zipfile
from pathlib import Path
from PIL import Image, ImageSequence


def export_sequence(archive: zipfile.ZipFile, name: str, output: Path) -> dict:
    frames = []
    durations = []
    with archive.open(name) as source:
        image = Image.open(source)
        logical_size = image.size
        for frame in ImageSequence.Iterator(image):
            rgba = frame.convert("RGBA")
            if rgba.size != logical_size:
                raise ValueError(f"Inconsistent GIF frame size in {name}")
            frames.append(rgba.copy())
            durations.append(max(1, int(frame.info.get("duration", image.info.get("duration", 100)))))

    if not frames:
        raise ValueError(f"No frames found in {name}")

    width, height = logical_size
    atlas = Image.new("RGBA", (width * len(frames), height), (0, 0, 0, 0))
    rects = []
    for index, frame in enumerate(frames):
        x = index * width
        atlas.alpha_composite(frame, (x, 0))
        rects.append({"x": x, "y": 0, "width": width, "height": height})

    relative = Path(name).relative_to("gifs")
    png_path = output / relative.with_suffix(".png")
    png_path.parent.mkdir(parents=True, exist_ok=True)
    atlas.save(png_path, format="PNG", optimize=True)
    digest = hashlib.sha256(png_path.read_bytes()).hexdigest()
    return {
        "source": name,
        "file": png_path.relative_to(output).as_posix(),
        "sha256": digest,
        "frameWidth": width,
        "frameHeight": height,
        "frameCount": len(frames),
        "frameDurationsMs": durations,
        "frames": rects,
    }


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("archive", type=Path, help="Audited class-animation ZIP")
    parser.add_argument("--output", type=Path, default=Path("class-spritesheets"))
    parser.add_argument("--prefix", default="gifs/", help="ZIP path prefix to export")
    args = parser.parse_args()

    args.output.mkdir(parents=True, exist_ok=True)
    results = []
    with zipfile.ZipFile(args.archive) as archive:
        names = sorted(
            name for name in archive.namelist()
            if name.startswith(args.prefix) and name.lower().endswith(".gif")
        )
        for name in names:
            results.append(export_sequence(archive, name, args.output))

    manifest = {
        "schemaVersion": 1,
        "sourceArchive": args.archive.name,
        "sequenceCount": len(results),
        "sequences": results,
    }
    manifest_path = args.output / "manifest.json"
    manifest_path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"Exported {len(results)} sequences to {args.output}")
    print(f"Manifest: {manifest_path}")


if __name__ == "__main__":
    main()
