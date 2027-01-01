#!/usr/bin/env python3
"""Read-only HLSI v1 exporter: writes D:\\Habbo-Sandbox\\SCRIPTS_AND_PACKETS.md."""

from __future__ import annotations

import collections
import pathlib
import re
import struct


SCRIPTS_BIN = pathlib.Path(r"D:\Habbo-Sandbox\tests\unpacked-runtime\scripts.bin")
OUT_MD = pathlib.Path(r"D:\Habbo-Sandbox\SCRIPTS_AND_PACKETS.md")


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


def parse_hlsi_full(data: bytes) -> tuple[list[str], list[dict[str, object]], bytes]:
    if data[:4] != b"HLSI":
        raise ValueError("Not an HLSI file")

    # Section 0: symbols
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

    # Section 1: constants
    (sec1_sz,) = struct.unpack_from("<I", data, p)
    p += 4 + sec1_sz

    # Section 2: script metadata
    (sec2_sz,) = struct.unpack_from("<I", data, p)
    pos = p + 4
    nscripts, pos = read_uvarint(data, pos)
    scripts: list[dict[str, object]] = []
    bc_cursor = 0
    for idx in range(nscripts):
        name_i, pos = read_uvarint(data, pos)
        type_i, pos = read_uvarint(data, pos)
        cast_i, pos = read_uvarint(data, pos)
        u1, pos = read_uvarint(data, pos)
        u2, pos = read_uvarint(data, pos)
        u3, pos = read_uvarint(data, pos)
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

    # Section 3: bytecode
    (sec3_sz,) = struct.unpack_from("<I", data, p)
    bc_bytes = data[p + 4 : p + 4 + sec3_sz]
    return syms, scripts, bc_bytes


def is_packet_name(s: str) -> bool:
    """Filter to valid outgoing command/packet identifiers."""
    if not s or len(s) < 2 or len(s) > 64:
        return False
    return bool(re.fullmatch(r"[A-Z][A-Z0-9_]+", s))


CATEGORIES: list[tuple[str, str, re.Pattern[str]]] = [
    (
        "Login, Auth, Account & Handshake",
        "Connects the client, performs Diffie-Hellman/RC4 crypto setup, logs in (email/password, Steam, Google, Apple, SSO, TOTP), and manages account settings/purchases.",
        re.compile(r"(LOGIN|CRYPTO|SECRETKEY|GENERATEKEY|VERSION|UNIQUEID|SSO|AUTH|ACCOUNT|EMAIL|PASSWORD|STEAM|GOOGLE|APPLE|PONG|PING|SESSION|REGISTER|BIRTHDAY|TOS|AGE|TOTP|PASSKEY|SNAP|STANDING|APPROVE)"),
    ),
    (
        "Room Navigation, Movement & Chat",
        "Enters/leaves rooms, creates or updates flat settings, moves/rotates/dances/waves your avatar, and sends chat, shouts, whispers, or typing indicators.",
        re.compile(r"(ROOM|FLAT|NAV|MOVE|WALK|CHAT|SHOUT|WHISPER|WAVE|DANCE|LOOKTO|CARRY|DRINK|STOP|TRYFLAT|GOTOFLAT|GETFLAT|UPDATEFLAT|CREATEFLAT|DELETEFLAT|DOOR|RIGHTS|KICK|BAN|FAVORITE|SEARCH|POPULAR|PUBLIC|UNIT|TELEPORT|POOL|SWIM|DIVE|JUMP|SEAT|SIT|AVATAR|GESTURE|TYPING|CUSTOM_FILTER|WING|ONBOARDING)"),
    ),
    (
        "Furniture, Inventory, Trading, Catalog & Blueprints",
        "Places, moves, rotates, and picks up furni; opens/buys from the catalog, marketplace, or stamps shop; trades items; recycles furni; and creates/places room blueprints.",
        re.compile(r"(FURNI|ITEM|STRIP|STUFF|PLACE|PICKUP|TRADE|CATALOG|PURCHASE|BUY|SHOP|CART|MARKET|STAMP|CREDITS|CURRENCY|RECYCL|ECOTRON|BLUEPRINT|PRESENT|GIFT|PET|STICKY|POSTIT|POST_IT|MOODLIGHT|DIMMER|JUKEBOX|SONG|DISC|SOUND|TRAX|BACKPACK|TROPHY|TELE|BOOK|WALL|FLOOR|DYE|PAINT|DECORAT|CRAFT|VENDING|PRIZE|REWARD|CALENDAR)"),
    ),
    (
        "Friends, Messenger, Groups & Keystone Social",
        "Manages friend requests, buddy list, console/instant messages, room/game invites, profiles, badges, and Origins Keystone social/role features.",
        re.compile(r"(FRIEND|BUDDY|MESSENGER|CONSOLE|INVITE|FOLLOW|PROFILE|BADGE|GROUP|CLUB|HC|KEYSTONE_|SOCIAL|CREW|ROLE|AUDIENCE|REWIND|USER|HABBO|FIGURE|MOTTO|MISSION|LOOK|IGNORE|UNIGNORE)"),
    ),
    (
        "Games, Quests, Fishing, Gardening & Events",
        "Joins/creates/plays BattleBall, SnowStorm, Wobble Squabble, Infobus, Expeditions, Fishing, Gardening, Farming, Derbies, Daily Tasks, and Quests.",
        re.compile(r"(GAME|QUEST|FISH|GARDEN|FARM|SEED|PLANT|HARVEST|DERBY|TASK|POLL|VOTE|INFOBUS|BATTLE|SNOW|WOBBLE|TICKET|SCORE|TEAM|OBSERVE|INSTANCE|ARENA|EXPEDITION|SKILL|COMPETITION|COMMUNITY_GOAL|EVENT|STAMP|CRAFT|COOK|KITCHEN)"),
    ),
    (
        "Moderation, Help (CFH) & Misc",
        "Sends Call For Help (CFH) reports, appeals, room/user moderation actions, and remaining utility/feature packets.",
        re.compile(r".*"),
    ),
]


def categorize_packet(pkt: str) -> str:
    for title, _, pat in CATEGORIES:
        if pat.search(pkt):
            return title
    return CATEGORIES[-1][0]


def md_anchor(heading: str) -> str:
    """Generate a GitHub/VSCode-compatible Markdown heading anchor."""
    s = heading.strip().lower()
    s = re.sub(r"[`*~]", "", s)
    s = re.sub(r"[^\w\s-]", "", s)
    return s.replace(" ", "-")


def main() -> int:
    data = SCRIPTS_BIN.read_bytes()
    syms, scripts, bc = parse_hlsi_full(data)

    # Extract outgoing packets from regMsgList / registerCommands and send() calls
    reg_map: dict[str, set[str]] = collections.defaultdict(set)
    send_map: dict[str, set[str]] = collections.defaultdict(set)

    for s in scripts:
        loc = f"{s['cast']}/{s['name']}"
        for hname, _nloc, _npar, off, blen in s["handlers"]:  # type: ignore[union-attr]
            chunk = bc[off : off + blen]

            # 1. send(...) calls: 0b 3f ... 02 03 <sym_varint>
            i = 0
            while True:
                idx = chunk.find(b"\x0b\x3f", i)
                if idx == -1:
                    break
                sub = chunk[idx + 2 : idx + 18]
                j = sub.find(b"\x02\x03")
                if j != -1 and j + 2 < len(sub):
                    sym_i, _ = read_uvarint(chunk, idx + 2 + j + 2)
                    if sym_i < len(syms) and is_packet_name(syms[sym_i]):
                        send_map[syms[sym_i]].add(loc)
                i = idx + 2

            # 2. regMsgList / registerCommands: 02 03 <sym_varint>
            if "regmsg" in hname.lower() or "registercommand" in hname.lower():
                i = 0
                while True:
                    idx = chunk.find(b"\x02\x03", i)
                    if idx == -1 or idx + 2 >= len(chunk):
                        break
                    sym_i, nxt = read_uvarint(chunk, idx + 2)
                    if sym_i < len(syms) and is_packet_name(syms[sym_i]):
                        reg_map[syms[sym_i]].add(loc)
                    i = nxt

    all_packets = sorted(set(reg_map.keys()) | set(send_map.keys()))

    by_cat: dict[str, list[str]] = {title: [] for title, _, _ in CATEGORIES}
    for pkt in all_packets:
        by_cat[categorize_packet(pkt)].append(pkt)

    # Group scripts by cast
    by_cast: dict[str, list[dict[str, object]]] = collections.defaultdict(list)
    for s in scripts:
        by_cast[str(s["cast"])].append(s)

    lines: list[str] = []
    lines.append("# Habbo Origins — Legacy Scripts & Outgoing Packets Reference (Heuristic)")
    lines.append("")
    lines.append(
        "Auto-generated (read-only) from `tests\\unpacked-runtime\\scripts.bin` (`HLSI` v1, decrypted from `clients\\Studio\\runtime.pack`)."
    )
    lines.append("")
    lines.append(
        "> **Status:** this raw-byte heuristic is not a complete protocol inventory. Use `tests/protocol.json` and `tests/RUNTIME_DATA_AUDIT.md` for the validated AST-derived inventory and its limitations."
    )
    lines.append("")
    lines.append("## Summary")
    lines.append("")
    lines.append(f"- **Total Scripts:** `{len(scripts):,}` across `{len(by_cast)}` casts (`22,879` total handlers)")
    lines.append(
        f"- **Legacy Heuristic Outgoing Client → Server Packet Candidates:** `{len(all_packets):,}` (`{len(reg_map)}` registered in `regMsgList`, `{len(send_map)}` called directly via `send()`); not a complete inventory—see `tests/protocol.json`"
    )
    lines.append(
        "- **How they work together:** Each cast (`fuse_client`, `hh_entry`, `hh_room`, `hh_ig`, `hh_fishing`, etc.) holds Lingo scripts (`movie`, `parent` classes, and `behavior` scripts). When you do something in the client (login, walk, chat, place furni, join a game), a script calls `send(\"<PACKET_NAME>\", ...)` on `Connection Instance Class`, which encodes the command registered in `regMsgList` and transmits it over the C++ socket/TLS layer."
    )
    lines.append("")
    lines.append("## Quick Reference (Table of Contents)")
    lines.append("")
    lines.append("### Part 1: Outgoing Packets (Client → Server)")
    for title, _, _ in CATEGORIES:
        h = f"{title} ({len(by_cat[title])})"
        lines.append(f"- [{h}](#{md_anchor(h)})")
    lines.append("")
    sorted_casts = sorted(by_cast.items(), key=lambda kv: (-len(kv[1]), kv[0]))
    lines.append(f"### Part 2: All {len(scripts):,} Scripts ({len(sorted_casts)} Casts)")
    cast_links = []
    for cast_name, cast_scripts in sorted_casts:
        h = f"`{cast_name}` ({len(cast_scripts)} scripts)"
        cast_links.append(f"[`{cast_name}` ({len(cast_scripts)})](#{md_anchor(h)})")
    lines.append(" · ".join(cast_links))
    lines.append("")
    lines.append("---")
    lines.append("")
    lines.append("## Part 1: Outgoing Packets (Client → Server)")
    lines.append("")

    for title, desc, _ in CATEGORIES:
        pkts = by_cat[title]
        lines.append(f"### {title} ({len(pkts)})")
        lines.append(f"*{desc}*")
        lines.append("")
        lines.append("| Packet Name | Source | Used In (Cast / Script) |")
        lines.append("| --- | --- | --- |")
        for pkt in pkts:
            in_reg = pkt in reg_map
            in_send = pkt in send_map
            src = "reg + send" if (in_reg and in_send) else ("regMsgList" if in_reg else "send()")
            locs = sorted(send_map.get(pkt, set()) | reg_map.get(pkt, set()))
            loc_str = ", ".join(f"`{x}`" for x in locs[:3])
            if len(locs) > 3:
                loc_str += f" (+{len(locs) - 3} more)"
            lines.append(f"| `{pkt}` | {src} | {loc_str} |")
        lines.append("")

    lines.append("---")
    lines.append("")
    lines.append(f"## Part 2: All {len(scripts):,} Scripts (Grouped by Cast)")
    lines.append("")
    lines.append(
        "Casts are ordered by script count (largest first). Each entry lists the script name, Lingo script type (`movie`, `parent`, `behavior`), handler count, and sample handler names."
    )
    lines.append("")

    for cast_name, cast_scripts in sorted(by_cast.items(), key=lambda kv: (-len(kv[1]), kv[0])):
        lines.append(f"### `{cast_name}` ({len(cast_scripts)} scripts)")
        lines.append("")
        lines.append("| # | Script Name | Type | Handlers | Sample Handlers |")
        lines.append("| ---: | --- | --- | ---: | --- |")
        for s in cast_scripts:
            hlist = [h[0] for h in s["handlers"]]  # type: ignore[index]
            sample = ", ".join(f"`{h}`" for h in hlist[:5])
            if len(hlist) > 5:
                sample += f", … (+{len(hlist) - 5})"
            lines.append(f"| {s['index']} | `{s['name']}` | {s['type']} | {len(hlist)} | {sample} |")
        lines.append("")

    OUT_MD.write_text("\n".join(lines), encoding="utf-8")
    print(f"Wrote {OUT_MD} ({OUT_MD.stat().st_size:,} bytes)")
    print(f"  Outgoing packets: {len(all_packets)} (reg={len(reg_map)}, send={len(send_map)})")
    for title, _, _ in CATEGORIES:
        print(f"    - {title}: {len(by_cat[title])}")
    print(f"  Scripts: {len(scripts)} across {len(by_cast)} casts")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
