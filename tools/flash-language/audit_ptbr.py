#!/usr/bin/env python3
"""Fail the Flash localization build when known Vietnamese UI text remains."""
from pathlib import Path
import argparse
import re
import sys

# Proper names and the profanity filter are data, not UI copy. Keep them intact.
ALLOWED_VIETNAMESE_KEYS = {
    "GUIDEPOPPANEL_S[0]",
    "GAMEPREDEF_S[338]",
    "GAMEPREDEF_S[346]",
    "GAMEPREDEF_S[347]",
    "WEDDING_BOOK_PANEL_U[22]",
    "SMALL_GAME_P[19]",
    "SMALL_GAME_P[29]",
}
FORBIDDEN = (
    "Bản đồ:", "tọa độ:", "Tên mục tiêu:", "cường hóa:", "Thuộc tính thăng hoa:",
    "trưởng thành Tinh Linh", "Tất cả", "Hướng dẫn:", "Espírito khí",
    "Sau khi giải tán bang hội", "Sau khi rời khỏi bang hội", "Mở/Fechar",
    "Lượt còn lại:", "Với chức năng này", "vui lòng chờ", "bảng xếp hạng",
    "kỹ năng", "bang hội", "nhiệm vụ bang hội", "Tất cả thông tin",
    "Missões hiện tại:", "Nível cần:", "Nível tối thiểu:", "Fechar giao diện hiện tại",
)
VIETNAMESE_LETTERS = re.compile(r"[ăđơưĂĐƠƯ]")

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    args = parser.parse_args()
    text = args.source.read_text(encoding="utf-8", errors="replace")
    failures = []
    for number, line in enumerate(text.splitlines(), 1):
        stripped = line.strip()
        key_match = re.match(r"^([A-Za-z_$][\w$]*\[(?:0x[0-9a-fA-F]+|\d+)\])", stripped)
        key = key_match.group(1) if key_match else ""
        if key in ALLOWED_VIETNAMESE_KEYS:
            continue
        found = [phrase for phrase in FORBIDDEN if phrase.casefold() in line.casefold()]
        if found:
            failures.append(f"line {number} [{key or 'unkeyed'}]: residual Vietnamese phrase(s): {', '.join(found)} | {stripped[:500]}")
        if VIETNAMESE_LETTERS.search(line):
            failures.append(f"line {number} [{key or 'unkeyed'}]: Vietnamese-specific character outside approved proper-name/data lines | {stripped[:500]}")
    if failures:
        print("\n".join(failures), file=sys.stderr)
        raise SystemExit(1)
    print(f"PT-BR language audit passed: {args.source} ({len(text.splitlines())} lines checked)")

if __name__ == "__main__":
    main()
