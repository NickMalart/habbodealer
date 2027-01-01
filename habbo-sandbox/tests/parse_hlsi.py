#!/usr/bin/env python3
"""Read-only HLSI v1 parser and symbol/string searcher for Habbo Origins scripts.bin."""

from __future__ import annotations

import pathlib
import re
import struct
import sys


SCRIPTS_BIN = pathlib.Path(r"D:\Habbo-Sandbox\tests\unpacked-runtime\scripts.bin")
SYMBOLS_OUT = pathlib.Path(r"D:\Habbo-Sandbox\tests\unpacked-runtime\scripts-symbols.txt")


def read_uvarint(buf: bytes, pos: int) -> tuple[int, int]:
    val = 0
    shift = 0
    while True:
        byte = buf[pos]
        pos += 1
        val |= (byte & 0x7F) << shift
        if not (byte & 0x80):
            return val, pos
        shift += 7


def parse_hlsi(data: bytes) -> tuple[dict[str, object], list[str], int]:
    magic = data[0:4]
    if magic != b"HLSI":
        raise ValueError(f"Unexpected magic: {magic!r}")

    version, total_size, field_0c, field_10, field_14 = struct.unpack_from("<IIIII", data, 4)
    digest_32 = data[0x18:0x38]
    (sym_section_size,) = struct.unpack_from("<I", data, 0x38)

    pos = 0x3C
    sym_count, pos = read_uvarint(data, pos)
    symbols: list[str] = []
    for _ in range(sym_count):
        slen, pos = read_uvarint(data, pos)
        symbols.append(data[pos : pos + slen].decode("utf-8", errors="replace"))
        pos += slen

    sym_end = pos
    header = {
        "magic": magic.decode("ascii"),
        "version": version,
        "total_size": total_size,
        "actual_size": len(data),
        "field_0x0c": field_0c,
        "field_0x10": field_10,
        "field_0x14": field_14,
        "sha256_or_hash": digest_32.hex(),
        "sym_section_size": sym_section_size,
        "sym_section_actual": sym_end - 0x3C,
        "sym_count": sym_count,
        "sym_table_end": sym_end,
    }
    return header, symbols, sym_end


def main() -> int:
    data = SCRIPTS_BIN.read_bytes()
    header, symbols, sym_end = parse_hlsi(data)

    print("=== HLSI v1 Header ===")
    print(f"Magic:               {header['magic']} (version {header['version']})")
    print(f"Declared / Actual:   {header['total_size']:,} / {header['actual_size']:,} bytes")
    print(f"Header 0x0C..0x17:   0x{header['field_0x0c']:08x}, 0x{header['field_0x10']:08x} ({header['field_0x10']:,}), 0x{header['field_0x14']:08x}")
    print(f"Header Hash (0x18):  {header['sha256_or_hash']}")
    print(f"Symbol Section Size: {header['sym_section_size']:,} bytes (parsed {header['sym_section_actual']:,} bytes, ends at 0x{sym_end:X})")
    print(f"Symbol Count:        {header['sym_count']:,}")
    print(f"Remaining Payload:   {len(data) - sym_end:,} bytes (constants/bytecode)")
    print()

    # 1. Dump full symbol table to text file
    with SYMBOLS_OUT.open("w", encoding="utf-8") as f:
        for idx, sym in enumerate(symbols):
            escaped = sym.replace("\\", "\\\\").replace("\r", "\\r").replace("\n", "\\n").replace("\t", "\\t")
            f.write(f"{idx:05d}\t{escaped}\n")
    print(f"Wrote {len(symbols):,} symbols to {SYMBOLS_OUT}")
    print()

    # 2. Search symbol table by category
    categories: list[tuple[str, re.Pattern[str]]] = [
        ("Keystone / TLS / SSL", re.compile(r"(keystone|tls|ssl|cert|cipher|handshake|encrypt|decrypt)", re.I)),
        ("Hosts / Endpoints / Ports", re.compile(r"(habbo\.com|127\.0\.0\.1|localhost|4000[0-9]|snouthill|bramblewick|bellwater|traverse|the den|connection\.info|host|port)", re.I)),
        ("MUS / Socket / Connect", re.compile(r"(^mus\b|mus[_.\-]|connect|socket|netserver|connection|disconnect)", re.I)),
        ("Login / Auth / SSO", re.compile(r"(login|sso|ticket|auth|secretkey|diffie|rc4|session|handshak)", re.I)),
        ("Packet / Message Headers", re.compile(r"(header|packet|msg|message|registermessage|sendmessage|outgoing|incoming|composer|parser)", re.I)),
    ]

    for title, pat in categories:
        hits = [(idx, s) for idx, s in enumerate(symbols) if pat.search(s)]
        print(f"=== Symbol Matches: {title} ({len(hits)} total) ===")
        for idx, s in hits[:40]:
            preview = s.replace("\r", "\\r").replace("\n", "\\n")
            if len(preview) > 120:
                preview = preview[:117] + "..."
            print(f"  [{idx:05d}] {preview}")
        if len(hits) > 40:
            print(f"  ... ({len(hits) - 40} more in {SYMBOLS_OUT.name})")
        print()

    # 3. Also scan post-symbol payload (0xD5457..EOF) for any raw ASCII strings matching the target terms
    tail = data[sym_end:]
    tail_strings = re.findall(rb"[\x20-\x7e]{4,}", tail)
    tail_pat = re.compile(rb"(keystone|tls|ssl|mus|connect|login|habbo\.com|127\.0\.0\.1|packet|header|socket|host|port)", re.I)
    tail_hits = [s.decode("ascii", "replace") for s in tail_strings if tail_pat.search(s)]
    print(f"=== Post-Symbol Bytecode/Data ASCII Matches ({len(tail_hits)} total) ===")
    for s in tail_hits[:30]:
        print(f"  {s[:120]}")
    if len(tail_hits) > 30:
        print(f"  ... ({len(tail_hits) - 30} more)")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
