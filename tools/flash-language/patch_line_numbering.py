#!/usr/bin/env python3
"""Patch the Flash line selector's display-only channel number offset."""
from pathlib import Path
import argparse
import re
import sys

PATTERN = re.compile(r"Number\\(\\s*_arg_1\\.id\\s*\\)\\s*\\+\\s*1")
FIXED = re.compile(r"Number\\(\\s*_arg_1\\.id\\s*\\)")
SPECIAL_AUCTION = "if (_arg_1.auction)"
SPECIAL_GUILD = "if (_arg_1.guild)"

def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    source = args.source
    text = source.read_text(encoding="utf-8-sig")
    old_count = len(PATTERN.findall(text))
    if args.check:
        if old_count:
            print(f"Old id+1 expression remains ({old_count} occurrence(s))", file=sys.stderr)
            return 1
        if not FIXED.search(text):
            print("Corrected channel ID expression not found", file=sys.stderr)
            return 1
    else:
        if old_count != 1:
            print(f"Expected exactly one id+1 expression, found {old_count}", file=sys.stderr)
            return 1
        if SPECIAL_AUCTION not in text or SPECIAL_GUILD not in text:
            print("Auction/guild special-channel branches are missing", file=sys.stderr)
            return 1
        text, count = PATTERN.subn("Number(_arg_1.id)", text)
        if count != 1:
            print(f"Expected one replacement, performed {count}", file=sys.stderr)
            return 1
        source.write_text(text, encoding="utf-8")
        if PATTERN.search(source.read_text(encoding="utf-8")):
            print("Patch verification failed", file=sys.stderr)
            return 1
    print(f"Line selector numbering verified: {source}")
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
