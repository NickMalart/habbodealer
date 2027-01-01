#!/usr/bin/env python3
"""Extract incoming & outgoing Habbo Origins packet catalog from unpacked scripts.bin.

Generates protocol_catalog.json (embedded into packet-watcher at build time).
"""

from __future__ import annotations

import collections
import json
import pathlib
import re
import struct
import sys


SCRIPTS_BIN = pathlib.Path(r"D:\Habbo-Sandbox\tests\unpacked-runtime\scripts.bin")
OUT_JSON = pathlib.Path(__file__).resolve().parent / "protocol_catalog.json"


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


def parse_hlsi(data: bytes) -> tuple[list[str], list[dict[str, object]], bytes]:
    if data[:4] != b"HLSI":
        raise ValueError("Not an HLSI file")

    p = 0x38
    (sec0_sz,) = struct.unpack_from("<I", data, p)
    pos = p + 4
    sym_count, pos = read_uvarint(data, pos)
    syms: list[str] = []
    for _ in range(sym_count):
        slen, pos = read_uvarint(data, pos)
        syms.append(data[pos : pos + slen].decode("utf-8", errors="replace"))
        pos += slen
    p += 4 + sec0_sz

    (sec1_sz,) = struct.unpack_from("<I", data, p)
    p += 4 + sec1_sz

    (sec2_sz,) = struct.unpack_from("<I", data, p)
    pos = p + 4
    nscripts, pos = read_uvarint(data, pos)
    scripts: list[dict[str, object]] = []
    bc_cursor = 0
    for idx in range(nscripts):
        name_i, pos = read_uvarint(data, pos)
        type_i, pos = read_uvarint(data, pos)
        cast_i, pos = read_uvarint(data, pos)
        _u1, pos = read_uvarint(data, pos)
        _u2, pos = read_uvarint(data, pos)
        _u3, pos = read_uvarint(data, pos)
        nprop, pos = read_uvarint(data, pos)
        props = []
        for _ in range(nprop):
            pi, pos = read_uvarint(data, pos)
            props.append(syms[pi])
        nglob, pos = read_uvarint(data, pos)
        globs = []
        for _ in range(nglob):
            gi, pos = read_uvarint(data, pos)
            globs.append(syms[gi])
        nhand, pos = read_uvarint(data, pos)
        handlers = []
        for _ in range(nhand):
            hi, pos = read_uvarint(data, pos)
            nloc, pos = read_uvarint(data, pos)
            npar, pos = read_uvarint(data, pos)
            bclen, pos = read_uvarint(data, pos)
            handlers.append((syms[hi], nloc, npar, bc_cursor, bclen))
            bc_cursor += bclen
        scripts.append(
            {
                "index": idx,
                "name": syms[name_i],
                "type": syms[type_i],
                "cast": syms[cast_i],
                "props": props,
                "globs": globs,
                "handlers": handlers,
            }
        )
    p += 4 + sec2_sz

    (sec3_sz,) = struct.unpack_from("<I", data, p)
    bc_bytes = data[p + 4 : p + 4 + sec3_sz]
    return syms, scripts, bc_bytes


def is_packet_name(s: str) -> bool:
    if not s or len(s) < 2 or len(s) > 64:
        return False
    return bool(re.fullmatch(r"[A-Z][A-Z0-9_]+", s))


def is_handler_name(s: str) -> bool:
    sl = s.lower()
    return sl.startswith("handle_") or sl.startswith("handle") and len(s) > 6


def humanize_identifier(name: str) -> str:
    clean = re.sub(r"^handle_", "", name, flags=re.I)
    clean = re.sub(r"([a-z0-9])([A-Z])", r"\1 \2", clean)
    clean = clean.replace("_", " ").strip()
    if not clean:
        return name
    return clean[0].upper() + clean[1:].lower()


def build_read_target_indices(syms: list[str]) -> dict[int, str]:
    read_syms = {
        "GetIntFrom": "vl64_int",
        "GetStrFrom": "string",
        "getNextString": "string",
        "getInteger": "vl64_int",
        "getIntFrom": "vl64_int",
        "getStrFrom": "string",
        "getPlainString": "plain_string",
        "getBoolean": "bool",
        "getByte": "byte",
        "getRest": "rest",
        "getContent": "content",
    }
    return {i: read_syms[s] for i, s in enumerate(syms) if s in read_syms}


def extract_handler_reads(chunk: bytes, target_indices: dict[int, str]) -> list[str]:
    """Scan a handler's bytecode for ordered packet read calls (GetIntFrom, GetStrFrom, etc.)."""
    reads: list[str] = []
    i = 0
    # In HLSI bytecode, method/function calls appear as 0b <sym_varint> or 0a <sym_varint>
    while i < len(chunk) - 1:
        op = chunk[i]
        if op in (0x0A, 0x0B):
            try:
                si, nxt = read_uvarint(chunk, i + 1)
            except IndexError:
                break
            if si in target_indices:
                reads.append(target_indices[si])
                i = nxt
                continue
        i += 1
    return reads


def decode_int_at(chunk: bytes, pos: int) -> tuple[int, int] | None:
    """Decode an HLSI integer literal at pos: either 0x80..0xFF (0..127) or 0x01 <zigzag_uvarint>."""
    if pos >= len(chunk):
        return None
    b = chunk[pos]
    if b >= 0x80:
        return (b - 0x80), pos + 1
    if b == 0x01 and pos + 1 < len(chunk):
        try:
            v, nxt = read_uvarint(chunk, pos + 1)
        except IndexError:
            return None
        zz = (v >> 1) ^ -(v & 1)
        if 0 <= zz < 65536:
            return zz, nxt
    return None


def main() -> int:
    data = SCRIPTS_BIN.read_bytes()
    syms, scripts, bc = parse_hlsi(data)
    read_target_indices = build_read_target_indices(syms)

    # Index handler bytecodes by (cast, script, handler) and by handler name
    handler_reads_by_loc: dict[tuple[str, str], list[str]] = {}
    handler_reads_by_name: dict[str, list[str]] = {}
    for s in scripts:
        loc = f"{s['cast']}/{s['name']}"
        for hname, _nloc, _npar, off, blen in s["handlers"]:
            reads = extract_handler_reads(bc[off : off + blen], read_target_indices)
            if reads:
                handler_reads_by_loc[(loc, hname)] = reads
                handler_reads_by_name.setdefault(hname, reads)

    in_by_header: dict[int, list[dict[str, object]]] = collections.defaultdict(list)
    out_by_header: dict[int, list[dict[str, object]]] = collections.defaultdict(list)
    out_by_name: dict[str, set[str]] = collections.defaultdict(set)

    for s in scripts:
        loc = f"{s['cast']}/{s['name']}"
        for hname, _nloc, _npar, off, blen in s["handlers"]:
            chunk = bc[off : off + blen]
            is_reg = "regmsg" in hname.lower() or "registercommand" in hname.lower() or "registermessage" in hname.lower()
            if not is_reg:
                continue
            i = 0
            while i < len(chunk) - 2:
                # Incoming registration inside setaProp:
                #   02 <int_lit> 04 <sym_handler> 02 0b 07   (or preceded by local get 05 <idx> 02)
                if chunk[i] == 0x02:
                    dec = decode_int_at(chunk, i + 1)
                    if dec is not None:
                        hdr, p1 = dec
                        if hdr > 0 and p1 < len(chunk) and chunk[p1] == 0x04:
                            try:
                                si, p2 = read_uvarint(chunk, p1 + 1)
                            except IndexError:
                                break
                            if si < len(syms):
                                hsym = syms[si]
                                if hsym not in ("getID", "getObject", "addProp", "setaProp", "VOID"):
                                    in_by_header[hdr].append(
                                        {
                                            "handler": hsym,
                                            "script": loc,
                                            "reads": handler_reads_by_loc.get((loc, hsym))
                                            or handler_reads_by_name.get(hsym, []),
                                        }
                                    )
                                    i = p2
                                    continue
                # Outgoing registration inside setaProp:
                #   02 03 <sym_cmd> <int_lit> 02 0b 07
                if chunk[i] == 0x02 and i + 2 < len(chunk) and chunk[i + 1] == 0x03:
                    try:
                        si, p1 = read_uvarint(chunk, i + 2)
                    except IndexError:
                        break
                    if si < len(syms) and is_packet_name(syms[si]):
                        cmd = syms[si]
                        out_by_name[cmd].add(loc)
                        dec = decode_int_at(chunk, p1)
                        if dec is not None:
                            hdr, p2 = dec
                            if hdr > 0:
                                out_by_header[hdr].append({"name": cmd, "script": loc})
                                i = p2
                                continue
                i += 1

    print(f"Incoming headers: {len(in_by_header)}")
    print(f"Outgoing headers: {len(out_by_header)}")
    print(f"Outgoing names:   {len(out_by_name)}")

    # Print samples
    for hid in sorted(in_by_header)[:15]:
        print("  IN ", hid, in_by_header[hid][0])
    for hid in sorted(out_by_header)[:15]:
        print("  OUT", hid, out_by_header[hid][0])

    # Build clean JSON output
    incoming_out: dict[str, dict[str, object]] = {}
    for hid, entries in sorted(in_by_header.items()):
        # Prefer handle_* entries
        entries.sort(key=lambda e: (0 if str(e["handler"]).lower().startswith("handle_") else 1, str(e["script"])))
        primary = entries[0]
        handler = str(primary["handler"])
        scripts_list = sorted({str(e["script"]) for e in entries})
        reads = primary["reads"]
        if not reads:
            for e in entries:
                if e["reads"]:
                    reads = e["reads"]
                    break
        incoming_out[str(hid)] = {
            "header": hid,
            "name": re.sub(r"^handle_", "", handler, flags=re.I).upper(),
            "handler": handler,
            "scripts": scripts_list,
            "summary": humanize_identifier(handler),
            "reads": reads,
        }

    outgoing_out: dict[str, dict[str, object]] = {}
    for hid, entries in sorted(out_by_header.items()):
        primary = entries[0]
        name = str(primary["name"])
        scripts_list = sorted({str(e["script"]) for e in entries})
        outgoing_out[str(hid)] = {
            "header": hid,
            "name": name,
            "scripts": scripts_list,
            "summary": humanize_identifier(name),
        }

    outgoing_names_out = {
        name: {
            "name": name,
            "scripts": sorted(locs),
            "summary": humanize_identifier(name),
        }
        for name, locs in sorted(out_by_name.items())
    }

    catalog = {
        "source": "tests/unpacked-runtime/scripts.bin (HLSI v1)",
        "incomingByHeader": incoming_out,
        "outgoingByHeader": outgoing_out,
        "outgoingByName": outgoing_names_out,
    }
    OUT_JSON.write_text(json.dumps(catalog, indent=2), encoding="utf-8")
    print(f"Wrote {OUT_JSON} ({OUT_JSON.stat().st_size:,} bytes)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
