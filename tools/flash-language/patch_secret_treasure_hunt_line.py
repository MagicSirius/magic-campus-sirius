#!/usr/bin/env python3
"""Allow Secret Treasure Hunt on the configured first Sirius channel (gateway ID 1)."""
from pathlib import Path
import argparse
import re
import sys

OLD = re.compile(r"Number\\(\\s*_core\\.lineInfo\\.id\\s*\\)\\s*!=\\s*0")
NEW = re.compile(r"Number\\(\\s*_core\\.lineInfo\\.id\\s*\\)\\s*!=\\s*1")

def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    text = args.source.read_text(encoding="utf-8-sig")
    if args.check:
        if OLD.search(text) or len(NEW.findall(text)) != 1:
            print("Secret Treasure Hunt must reject non-ID-1 channels", file=sys.stderr)
            return 1
    else:
        if len(OLD.findall(text)) != 1:
            print(f"Expected exactly one ID-0 gate, found {len(OLD.findall(text))}", file=sys.stderr)
            return 1
        text, count = OLD.subn("Number(_core.lineInfo.id) != 1", text)
        if count != 1:
            print(f"Expected one gate replacement, got {count}", file=sys.stderr)
            return 1
        args.source.write_text(text, encoding="utf-8")
    print(f"Secret Treasure Hunt channel gate verified: {args.source}")
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
