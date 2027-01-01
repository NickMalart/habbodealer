#!/usr/bin/env python3
"""Read-only HPAK v2 inspector/unpacker for Habbo Origins runtime.pack."""

from __future__ import annotations

import bz2
import collections
import lzma
import math
import pathlib
import struct
import sys
import zlib

try:
    from compression import zstd as stdlib_zstd
except ImportError:
    stdlib_zstd = None


def shannon_entropy(buf: bytes) -> float:
    if not buf:
        return 0.0
    counts = collections.Counter(buf)
    n = len(buf)
    return -sum((c / n) * math.log2(c / n) for c in counts.values())


def try_decompress(buf: bytes, expected_size: int) -> tuple[str | None, bytes | None]:
    candidates: list[tuple[str, object]] = [
        ("zlib", lambda b: zlib.decompress(b)),
        ("raw-deflate", lambda b: zlib.decompress(b, -15)),
        ("gzip", lambda b: zlib.decompress(b, 16 + 15)),
        ("lzma", lambda b: lzma.decompress(b)),
        ("bz2", lambda b: bz2.decompress(b)),
    ]
    if stdlib_zstd is not None:
        candidates.insert(0, ("zstd", lambda b: stdlib_zstd.decompress(b)))

    for name, fn in candidates:
        try:
            out = fn(buf)  # type: ignore[operator]
            if expected_size == 0 or len(out) == expected_size:
                return name, out
        except Exception:
            continue
    return None, None


def main() -> int:
    src = pathlib.Path(r"d:\Habbo-Sandbox\clients\Studio\runtime.pack")
    out_dir = pathlib.Path(r"d:\Habbo-Sandbox\tests\unpacked-runtime")
    out_dir.mkdir(parents=True, exist_ok=True)

    data = src.read_bytes()
    magic, version, flags, count, header_field = struct.unpack_from("<4sIIII", data, 0)
    if magic != b"HPAK":
        print(f"ERROR: unexpected magic {magic!r}", file=sys.stderr)
        return 1

    meta_12 = data[20:32]
    print(f"File: {src} ({len(data):,} bytes)")
    print(
        f"Header: magic={magic.decode('ascii')} version={version} flags=0x{flags:x} "
        f"entries={count} field_0x10=0x{header_field:x} nonce/meta_12={meta_12.hex()}"
    )
    print()

    pos = 32
    entries = []
    for idx in range(count):
        (name_len,) = struct.unpack_from("<H", data, pos)
        pos += 2
        name = data[pos : pos + name_len].decode("ascii")
        pos += name_len
        offset, stored_size, uncomp_size, codec_flags = struct.unpack_from("<QQQQ", data, pos)
        pos += 32
        entries.append((idx, name, offset, stored_size, uncomp_size, codec_flags))

    print(f"Directory table ends at 0x{pos:X} ({count} entries):")
    print(f"{'#':<2} {'Name':<20} {'Offset':<10} {'Stored':>10} {'Uncomp':>10} {'Codec':>6} {'Ent':>6}  Status")
    print("-" * 92)

    data_end = pos
    for idx, name, offset, stored_size, uncomp_size, codec_flags in entries:
        blob = data[offset : offset + stored_size]
        data_end = max(data_end, offset + stored_size)
        ent = shannon_entropy(blob)
        algo, unpacked = try_decompress(blob, uncomp_size)
        if unpacked is not None:
            dest = out_dir / f"{name}.bin"
            dest.write_bytes(unpacked)
            status = f"decompressed ({algo}) -> {dest.name}"
        else:
            dest = out_dir / f"{name}.raw"
            dest.write_bytes(blob)
            status = f"not plain compressed (saved raw -> {dest.name})"

        print(
            f"{idx:<2} {name:<20} 0x{offset:06X}   {stored_size:>10,} {uncomp_size:>10,} "
            f"{codec_flags:>6} {ent:>6.3f}  {status}"
        )

    trailer = data[data_end:]
    if trailer:
        print()
        print(f"Trailer at 0x{data_end:X} ({len(trailer)} bytes):")
        if len(trailer) >= 20 and trailer[:4] == b"HSIG":
            sig_magic, sig_ver, sig_alg, reserved, engine_ver, seq = struct.unpack_from(
                "<4sBBHIQ", trailer, 0
            )
            sig_bytes = trailer[20:]
            print(
                f"  magic={sig_magic.decode('ascii')} ver={sig_ver} alg={sig_alg} "
                f"engine={engine_ver} sequence={seq} signature={len(sig_bytes)} bytes"
            )
        else:
            print(f"  hex={trailer.hex()}")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
