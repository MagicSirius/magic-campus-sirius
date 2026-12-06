#!/usr/bin/env python3
"""Patch the Secret Treasure Hunt line gate for Sirius gateway line ID 1."""
from pathlib import Path
import argparse
import sys

OLD = "if (Number(_core.lineInfo.id) != 0)"
NEW = "if (Number(_core.lineInfo.id) != 1)"

def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    text = args.source.read_text(encoding="utf-8-sig")
    if args.check:
        if OLD in text or text.count(NEW) != 1:
            print("Expected exactly one Secret Treasure Hunt gate for line ID 1", file=sys.stderr)
            return 1
    else:
        if text.count(OLD) != 1:
            print(f"Expected exactly one ID-0 gate, found {text.count(OLD)}", file=sys.stderr)
            return 1
        args.source.write_text(text.replace(OLD, NEW), encoding="utf-8")
    print(f"Secret Treasure Hunt channel gate verified: {args.source}")
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
