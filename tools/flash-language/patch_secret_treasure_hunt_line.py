#!/usr/bin/env python3
"""Patch the Secret Treasure Hunt line gate for Sirius gateway line ID 1."""
from pathlib import Path
import argparse
import re
import sys

GATE = re.compile(
    r"if\\s*\\(\\s*Number\\s*\\(\\s*_core\\.lineInfo\\.id\\s*\\)\\s*!=\\s*(?P<line>[01])\\s*\\)",
    re.MULTILINE,
)

def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    text = args.source.read_text(encoding="utf-8-sig")
    matches = list(GATE.finditer(text))
    if len(matches) != 1:
        print(f"Expected exactly one Secret Treasure Hunt line gate, found {len(matches)}", file=sys.stderr)
        return 1
    if args.check:
        if matches[0].group("line") != "1":
            print("Secret Treasure Hunt gate still rejects Sirius channel ID 1", file=sys.stderr)
            return 1
    else:
        text = GATE.sub("if(Number(_core.lineInfo.id) != 1)", text, count=1)
        args.source.write_text(text, encoding="utf-8")
    print(f"Secret Treasure Hunt channel gate verified: {args.source}")
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
