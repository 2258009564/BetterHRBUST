#!/usr/bin/env python3
"""Fail on stale, missing, truncated or duplicate native screenshot evidence."""
import argparse
import hashlib
from pathlib import Path
import struct
import zlib

CORE_SCREENS = (
    "01-dashboard.png", "02-timetable.png", "03-scores.png", "04-exams.png",
    "05-mine.png", "06-ai-history.png", "07-ai-welcome.png",
)
GUIDE_REQUIRED = (
    "01-sync-running.png", "02-sync-partial.png", "03-real-timetable.png",
    "04-system-exact-alarm.png", "05-return-without-permission.png",
    "06-return-with-permission.png",
)
PNG_SIGNATURE = b"\x89PNG\r\n\x1a\n"


def validate_png(path, expected_size):
    data = path.read_bytes()
    if not data.startswith(PNG_SIGNATURE):
        raise ValueError(f"{path}: missing PNG signature")
    pos, chunks, idat = len(PNG_SIGNATURE), [], bytearray()
    width = height = 0
    while pos + 12 <= len(data):
        size = struct.unpack_from(">I", data, pos)[0]
        end = pos + size + 12
        if end > len(data):
            raise ValueError(f"{path}: truncated PNG chunk")
        kind = data[pos+4:pos+8]
        payload = data[pos+8:end-4]
        checksum = struct.unpack_from(">I", data, end-4)[0]
        if zlib.crc32(kind + payload) != checksum:
            raise ValueError(f"{path}: corrupt PNG chunk")
        if kind == b"IHDR":
            if chunks or len(payload) != 13:
                raise ValueError(f"{path}: invalid PNG header")
            width, height = struct.unpack_from(">II", payload)
        if kind == b"IDAT":
            idat += payload
        chunks.append(kind)
        pos = end
        if kind == b"IEND":
            break
    if (
        pos != len(data) or chunks[:1] != [b"IHDR"] or chunks[-1:] != [b"IEND"]
        or not idat or (width, height) != expected_size
    ):
        raise ValueError(f"{path}: incomplete PNG or wrong size {width}x{height}")
    # Decoder catches damaged compressed data while the CRC checks each chunk.
    if not zlib.decompress(idat):
        raise ValueError(f"{path}: empty image data")
    return hashlib.sha256(data).hexdigest()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("directory", type=Path)
    parser.add_argument("size", help="full screenshot pixel size: WIDTHxHEIGHT")
    parser.add_argument("--guide", action="store_true")
    args = parser.parse_args()
    size = tuple(map(int, args.size.split("x")))
    names = (
        sorted(p.name for p in args.directory.glob("*.png"))
        if args.guide else CORE_SCREENS
    )
    if args.guide and ("failed.png" in names or not set(GUIDE_REQUIRED).issubset(names)):
        raise SystemExit("Guide result is missing required screenshots or contains failed.png")
    hashes = set()
    for name in names:
        digest = validate_png(args.directory / name, size)
        if not args.guide and digest in hashes:
            raise ValueError(f"{name}: identical to another core page")
        hashes.add(digest)
        print(f"{name}: {size[0]}x{size[1]} sha256={digest}")


if __name__ == "__main__":
    main()
