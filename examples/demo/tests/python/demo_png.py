"""Minimal solid-color PNG encoder — stdlib only (struct + zlib), no pillow.

Emits a valid 8-bit RGB PNG in ~25 lines: enough to prove binary
attachments survive the whole ingest pipeline (zip → storage → viewer)
untouched. See docs/how-to/demo.md.
"""

from __future__ import annotations

import struct
import zlib


def _chunk(tag: bytes, data: bytes) -> bytes:
    """One PNG chunk: length + tag + payload + CRC32 of (tag + payload)."""
    return (
        struct.pack(">I", len(data))
        + tag
        + data
        + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)
    )


def solid_png(width: int, height: int, rgb: tuple[int, int, int]) -> bytes:
    """Encode a width x height solid-color 8-bit RGB PNG as bytes."""
    # IHDR: width, height, bit depth 8, color type 2 (truecolor RGB),
    # compression 0 (deflate), filter 0, interlace 0.
    ihdr = struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)
    # Each scanline is prefixed with filter byte 0 (None).
    scanlines = b"".join(b"\x00" + bytes(rgb) * width for _ in range(height))
    return (
        b"\x89PNG\r\n\x1a\n"
        + _chunk(b"IHDR", ihdr)
        + _chunk(b"IDAT", zlib.compress(scanlines, 9))
        + _chunk(b"IEND", b"")
    )
