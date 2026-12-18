#!/usr/bin/env python3
"""Render web/icon.svg into assets/zunoteit.ico (needs rsvg-convert and Pillow).

Small sizes are stored as plain 32-bit bitmaps (what every Windows version and
tool understands); only the 256 px frame is PNG-compressed, as Windows expects.
"""
import io
import struct
import subprocess
import sys
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
SVG = ROOT / "web" / "icon.svg"
OUT = ROOT / "assets" / "zunoteit.ico"
SIZES = [16, 20, 24, 32, 40, 48, 64, 256]


def render(size: int) -> Image.Image:
    png = subprocess.run(
        ["rsvg-convert", "-w", str(size), "-h", str(size), str(SVG)],
        check=True, capture_output=True).stdout
    return Image.open(io.BytesIO(png)).convert("RGBA")


def dib(img: Image.Image) -> bytes:
    w, h = img.size
    px = img.load()
    xor = bytearray()
    for y in range(h - 1, -1, -1):  # bitmaps are stored bottom-up
        for x in range(w):
            r, g, b, a = px[x, y]
            xor += bytes((b, g, r, a))
    stride = ((w + 31) // 32) * 4
    mask = bytearray(stride * h)
    for y in range(h):
        row = h - 1 - y
        for x in range(w):
            if px[x, y][3] == 0:
                mask[row * stride + x // 8] |= 0x80 >> (x % 8)
    header = struct.pack("<IiiHHIIiiII", 40, w, h * 2, 1, 32, 0,
                         len(xor) + len(mask), 0, 0, 0, 0)
    return header + bytes(xor) + bytes(mask)


def main() -> None:
    frames = []
    for s in SIZES:
        img = render(s)
        if s >= 256:
            buf = io.BytesIO()
            img.save(buf, "PNG")
            frames.append((s, buf.getvalue()))
        else:
            frames.append((s, dib(img)))
    head = struct.pack("<HHH", 0, 1, len(frames))
    offset = 6 + 16 * len(frames)
    entries, blobs = b"", b""
    for s, data in frames:
        entries += struct.pack("<BBBBHHII", s % 256, s % 256, 0, 0, 1, 32, len(data), offset + len(blobs))
        blobs += data
    OUT.parent.mkdir(exist_ok=True)
    OUT.write_bytes(head + entries + blobs)
    print(f"wrote {OUT} ({OUT.stat().st_size} bytes, sizes {SIZES})")


if __name__ == "__main__":
    sys.exit(main())
