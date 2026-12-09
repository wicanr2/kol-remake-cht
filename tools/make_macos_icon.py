#!/usr/bin/env python3
"""將既有的 256×256 封包圖示放入 macOS ICNS 容器。"""

import argparse
from pathlib import Path
import struct


HEADER = struct.Struct(">4sI")
PNG_HEADER = b"\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR"
PNG_END = b"\x00\x00\x00\x00IEND\xaeB\x60\x82"


def verify_icon_png(png: bytes) -> None:
    if (not png.startswith(PNG_HEADER + struct.pack(">II", 256, 256))
            or not png.endswith(PNG_END)):
        raise ValueError("圖示的 PNG 檔頭、256×256 尺寸或 IEND 不符")


def make_icns(source: Path, destination: Path) -> None:
    png = source.read_bytes()
    verify_icon_png(png)
    # ic08 是 ICNS 的 256×256 PNG 項目。兩個長度都包含各自的 8-byte 標頭。
    element = HEADER.pack(b"ic08", HEADER.size + len(png)) + png
    destination.write_bytes(HEADER.pack(b"icns", HEADER.size + len(element)) + element)


def verify_bundle_icon(plist: dict, data: bytes) -> None:
    if not isinstance(plist, dict) or plist.get("CFBundleIconFile") not in ("kol", "kol.icns"):
        raise ValueError("Info.plist 的 CFBundleIconFile 須指向 kol.icns")
    if data[:HEADER.size] != HEADER.pack(b"icns", len(data)):
        raise ValueError("kol.icns 的 ICNS 檔頭或檔案長度不符")
    element = data[HEADER.size:]
    if element[:HEADER.size] != HEADER.pack(b"ic08", len(element)):
        raise ValueError("kol.icns 的 ic08 項目或長度不符")
    verify_icon_png(element[HEADER.size:])


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    try:
        make_icns(args.source, args.destination)
    except (OSError, ValueError) as err:
        parser.exit(1, f"{err}\n")
