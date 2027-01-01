#!/usr/bin/env python3
"""Extract incoming & outgoing Habbo Origins packet catalog from unpacked scripts.bin.

Uses the validated HLSI v1 AST decoder from D:\\Habbo-Sandbox\\tests\\audit_hlsi.py
and generates protocol_catalog.json (embedded into packet-watcher at build time).
"""

from __future__ import annotations

import argparse
import collections
import json
import pathlib
import re
import sys
from typing import Any

WORKSPACE_ROOT = pathlib.Path(__file__).resolve().parents[2]
TESTS_DIR = WORKSPACE_ROOT / "tests"
if str(TESTS_DIR) not in sys.path:
    sys.path.insert(0, str(TESTS_DIR))

from audit_hlsi import HLSI, Reader, SCRIPT_BIN, parse_hlsi  # noqa: E402
from inspect_ast import handler_trees, text, walk  # noqa: E402

DEFAULT_OUT_JSON = pathlib.Path(__file__).resolve().parent / "protocol_catalog.json"

READ_SYMS: dict[str, str] = {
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


def humanize_identifier(name: str) -> str:
    clean = re.sub(r"^handle_(?:msgstruct_)?", "", name, flags=re.I)
    clean = re.sub(r"([a-z0-9])([A-Z])", r"\1 \2", clean)
    clean = clean.replace("_", " ").strip()
    if not clean:
        return name
    return clean[0].upper() + clean[1:].lower()


def normalize_incoming_name(handler: str) -> str:
    clean = re.sub(r"^handle_(?:msgstruct_)?", "", handler, flags=re.I)
    return (clean or handler).upper()


def local_index(value: Any) -> int | None:
    if isinstance(value, dict) and value.get("kind") == "local":
        idx = value.get("index")
        return idx if isinstance(idx, int) else None
    return None


def integer_value(value: Any) -> int | None:
    if isinstance(value, dict) and value.get("kind") == "integer":
        val = value.get("value")
        return val if isinstance(val, int) else None
    return None


def pair_entries(value: Any) -> list[tuple[Any, Any]]:
    if not isinstance(value, dict) or value.get("kind") != "pairs":
        return []
    values = value.get("values")
    if not isinstance(values, list):
        return []
    return [(pair[0], pair[1]) for pair in values if isinstance(pair, (list, tuple)) and len(pair) >= 2]


def assignment_parts(node: dict[str, Any]) -> tuple[Any, Any] | None:
    if node.get("kind") != "statement" or node.get("tag") != 1:
        return None
    values = node.get("values")
    if isinstance(values, list) and len(values) >= 2:
        return values[0], values[1]
    return None


def extract_true_script_names(image: HLSI) -> list[str]:
    """Read each script's true member name from the SCRIPTS section."""
    scripts_sec = next(sec for sec in image.sections if sec.name == "SCRIPTS")
    reader = Reader(image.data, scripts_sec.data_start, scripts_sec.end)
    count = reader.read_varint(bits=32)
    names: list[str] = []
    for _ in range(count):
        script_name_idx = reader.read_varint(bits=32)
        _type_idx = reader.read_varint(bits=32)
        _cast_idx = reader.read_varint(bits=32)
        for _ in range(3):
            reader.read_varint(bits=32)
        for _ in range(reader.read_varint(bits=32)):
            reader.read_varint(bits=32)
        for _ in range(reader.read_varint(bits=32)):
            reader.read_varint(bits=32)
        for _ in range(reader.read_varint(bits=32)):
            reader.read_varint(bits=32)
            reader.read_varint(bits=32)
            reader.read_varint(bits=32)
            reader.read_varint(bits=32)
        names.append(image.strings[script_name_idx])
    return names


def extract_ast_reads(tree: Any) -> list[str]:
    """Extract ordered packet read calls (GetIntFrom, GetStrFrom, etc.) from a handler AST."""
    reads: list[str] = []
    for node in walk(tree):
        if node.get("kind") not in ("call", "named_chain"):
            continue
        name = text(node.get("name"))
        if name in READ_SYMS:
            reads.append(READ_SYMS[name])
    return reads


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=pathlib.Path, default=SCRIPT_BIN, help="Path to unpacked scripts.bin")
    parser.add_argument("--output", type=pathlib.Path, default=DEFAULT_OUT_JSON, help="Output protocol_catalog.json path")
    args = parser.parse_args()

    image = parse_hlsi(args.input.read_bytes(), decode=False)
    script_names = extract_true_script_names(image)

    # Pass 1: decode every handler AST once, collecting handler read schemas and registration maps.
    handler_reads_by_loc: dict[tuple[str, str], list[str]] = {}
    handler_reads_by_cast: dict[tuple[str, str], list[str]] = {}
    handler_reads_by_name: dict[str, list[str]] = {}
    handlers_in_cast: dict[str, set[str]] = collections.defaultdict(set)

    raw_incoming: dict[int, list[dict[str, str]]] = collections.defaultdict(list)
    raw_outgoing: dict[int, list[dict[str, str]]] = collections.defaultdict(list)
    outgoing_headers_by_name: dict[str, set[int]] = collections.defaultdict(set)
    outgoing_scripts_by_name: dict[str, set[str]] = collections.defaultdict(set)

    for script, handler, tree, _decoder in handler_trees(image):
        cast_name = image.strings[script.cast_index]
        script_name = script_names[script.index]
        loc = f"{cast_name}/{script_name}"
        handlers_in_cast[cast_name].add(handler.name)

        reads = extract_ast_reads(tree)
        if reads:
            handler_reads_by_loc[(loc, handler.name)] = reads
            handler_reads_by_cast.setdefault((cast_name, handler.name), reads)
            handler_reads_by_name.setdefault(handler.name, reads)

        nodes = list(walk(tree))

        in_local_maps: set[int] = set()
        out_local_maps: set[int] = set()
        in_inline_maps: list[dict[str, Any]] = []
        out_inline_maps: list[dict[str, Any]] = []
        has_register_listener = False

        for node in nodes:
            if node.get("kind") not in ("call", "named_chain"):
                continue
            cname = text(node.get("name"))
            if cname not in ("registerListener", "registerCommands"):
                continue
            if cname == "registerListener":
                has_register_listener = True
            vals = node.get("values")
            if not isinstance(vals, list) or len(vals) < 3:
                continue
            map_val = vals[2]
            li = local_index(map_val)
            if li is not None:
                if cname == "registerListener":
                    in_local_maps.add(li)
                else:
                    out_local_maps.add(li)
            elif isinstance(map_val, dict) and map_val.get("kind") == "pairs":
                if cname == "registerListener":
                    in_inline_maps.append(map_val)
                else:
                    out_inline_maps.append(map_val)

        def record_in(key_node: Any, val_node: Any, *, from_msg_ids: bool = False) -> None:
            hid = integer_value(key_node)
            hname = text(val_node)
            if hid is None or hid < 0 or not hname:
                return
            raw_incoming[hid].append({
                "handler": hname,
                "script": loc,
                "cast": cast_name,
                "from_msg_ids": "1" if from_msg_ids else "",
            })

        def record_out(key_node: Any, val_node: Any) -> None:
            cmd = text(key_node)
            hid = integer_value(val_node)
            if not cmd or hid is None or hid < 0:
                return
            raw_outgoing[hid].append({"name": cmd, "script": loc})
            outgoing_headers_by_name[cmd].add(hid)
            outgoing_scripts_by_name[cmd].add(loc)

        for mv in in_inline_maps:
            for k, v in pair_entries(mv):
                record_in(k, v)
        for mv in out_inline_maps:
            for k, v in pair_entries(mv):
                record_out(k, v)

        for node in nodes:
            parts = assignment_parts(node)
            if parts is not None:
                target, value = parts
                li = local_index(target)
                if li in in_local_maps:
                    for k, v in pair_entries(value):
                        record_in(k, v)
                if li in out_local_maps:
                    for k, v in pair_entries(value):
                        record_out(k, v)

            if node.get("kind") == "named_chain" and text(node.get("name")) == "setaProp":
                vals = node.get("values")
                if not isinstance(vals, list) or len(vals) < 2:
                    continue
                recv = node.get("value")
                li = local_index(recv)
                if li in in_local_maps:
                    record_in(vals[0], vals[1])
                elif li in out_local_maps:
                    record_out(vals[0], vals[1])
                elif (
                    has_register_listener
                    and isinstance(recv, dict)
                    and recv.get("kind") == "global"
                    and recv.get("value") == "pMsgIds"
                ):
                    # Gamesystem message handlers populate pMsgIds and loop to register handle_msgstruct_<sym>.
                    record_in(vals[0], vals[1], from_msg_ids=True)

    # Pass 2: build clean incoming catalog (deduplicated, primary + aliases, exact AST reads).
    incoming_out: dict[str, dict[str, Any]] = {}
    multi_in_count = 0
    for hid, entries in sorted(raw_incoming.items()):
        # Resolve pMsgIds short symbols to handle_msgstruct_<sym> when present in the same cast.
        resolved_entries: list[dict[str, Any]] = []
        for e in entries:
            hname = e["handler"]
            loc = e["script"]
            cast_name = e["cast"]
            if e["from_msg_ids"]:
                msgstruct = f"handle_msgstruct_{hname}"
                if msgstruct in handlers_in_cast.get(cast_name, set()):
                    hname = msgstruct
            reads = (
                handler_reads_by_loc.get((loc, hname))
                or handler_reads_by_cast.get((cast_name, hname))
                or handler_reads_by_name.get(hname, [])
            )
            resolved_entries.append({
                "name": normalize_incoming_name(hname),
                "handler": hname,
                "script": loc,
                "reads": reads,
            })

        # Group by handler name so each distinct handler is listed once with all its scripts.
        by_handler: dict[str, dict[str, Any]] = {}
        for e in resolved_entries:
            hname = e["handler"]
            bucket = by_handler.setdefault(
                hname,
                {
                    "name": e["name"],
                    "handler": hname,
                    "scripts": set(),
                    "reads": e["reads"],
                },
            )
            bucket["scripts"].add(e["script"])
            if not bucket["reads"] and e["reads"]:
                bucket["reads"] = e["reads"]

        ordered = sorted(
            by_handler.values(),
            key=lambda b: (
                0 if b["handler"].lower().startswith("handle_") else 1,
                0 if b["reads"] else 1,
                min(b["scripts"]),
                b["handler"],
            ),
        )
        primary = ordered[0]
        all_scripts = sorted({s for b in ordered for s in b["scripts"]})
        reads = primary["reads"]
        if not reads:
            for b in ordered[1:]:
                if b["reads"]:
                    reads = b["reads"]
                    break

        entry_obj: dict[str, Any] = {
            "header": hid,
            "name": primary["name"],
            "handler": primary["handler"],
            "scripts": all_scripts,
            "summary": humanize_identifier(primary["handler"]),
            "reads": reads,
        }
        if len(ordered) > 1:
            multi_in_count += 1
            entry_obj["aliases"] = [
                {
                    "name": b["name"],
                    "handler": b["handler"],
                    "scripts": sorted(b["scripts"]),
                }
                for b in ordered[1:]
            ]
        incoming_out[str(hid)] = entry_obj

    # Pass 3: build clean outgoing catalog (primary + aliases for shared IDs, headers list per name).
    outgoing_out: dict[str, dict[str, Any]] = {}
    multi_out_count = 0
    for hid, entries in sorted(raw_outgoing.items()):
        by_name: dict[str, set[str]] = collections.defaultdict(set)
        for e in entries:
            by_name[e["name"]].add(e["script"])
        ordered = sorted(
            by_name.items(),
            key=lambda kv: (0 if kv[0].isupper() else 1, min(kv[1]), kv[0]),
        )
        primary_name, _ = ordered[0]
        all_scripts = sorted({s for _n, scs in ordered for s in scs})
        entry_obj = {
            "header": hid,
            "name": primary_name,
            "scripts": all_scripts,
            "summary": humanize_identifier(primary_name),
        }
        if len(ordered) > 1:
            multi_out_count += 1
            entry_obj["aliases"] = [
                {
                    "name": alt_name,
                    "scripts": sorted(alt_scripts),
                }
                for alt_name, alt_scripts in ordered[1:]
            ]
        outgoing_out[str(hid)] = entry_obj

    outgoing_names_out: dict[str, dict[str, Any]] = {}
    for cmd in sorted(outgoing_scripts_by_name):
        hdrs = sorted(outgoing_headers_by_name[cmd])
        entry_obj = {
            "header": hdrs[0] if hdrs else 0,
            "name": cmd,
            "scripts": sorted(outgoing_scripts_by_name[cmd]),
            "summary": humanize_identifier(cmd),
        }
        if len(hdrs) > 1:
            entry_obj["headers"] = hdrs
        outgoing_names_out[cmd] = entry_obj

    catalog = {
        "source": "tests/unpacked-runtime/scripts.bin (HLSI v1 AST)",
        "incomingByHeader": incoming_out,
        "outgoingByHeader": outgoing_out,
        "outgoingByName": outgoing_names_out,
    }
    args.output.write_text(json.dumps(catalog, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    print(f"Incoming headers: {len(incoming_out)} ({multi_in_count} with shared-ID aliases)")
    print(f"Outgoing headers: {len(outgoing_out)} ({multi_out_count} with shared-ID aliases)")
    print(f"Outgoing names:   {len(outgoing_names_out)}")
    print(f"Wrote {args.output} ({args.output.stat().st_size:,} bytes)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
