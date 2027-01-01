#!/usr/bin/env python3
"""Stage 2 Local Habbo Origins Server (Login + Navigator + Playable Room + Walk + Chat).

Listens on 127.0.0.1:40003 (plain TCP game) and 127.0.0.1:40002 (plain TCP MUS)
for use with clients/Studio/habbo_client_dev.exe (Patches #1-#6, Traverse Town).
"""

from __future__ import annotations

import argparse
import math
import socket
import threading
import time
from datetime import datetime


def ts() -> str:
    return datetime.now().strftime("%H:%M:%S.%f")[:-3]


# ---------------------------------------------------------------------------
# Classic Shockwave Habbo Wire Encoding (Base64 & VL64)
# ---------------------------------------------------------------------------

def encode_b64(val: int, length: int = 2) -> bytes:
    out = bytearray(length)
    for i in range(length - 1, -1, -1):
        out[i] = 64 + (val & 0x3F)
        val >>= 6
    return bytes(out)


def decode_b64(buf: bytes) -> int:
    val = 0
    for b in buf:
        val = (val << 6) | (b - 64)
    return val


def encode_vl64(val: int) -> bytes:
    negative = val < 0
    abs_val = abs(val)
    out = bytearray()
    first = (abs_val & 0x03) | (0x04 if negative else 0x00)
    abs_val >>= 2
    out.append(first)
    while abs_val > 0:
        out.append(64 + (abs_val & 0x3F))
        abs_val >>= 6
    out[0] |= 64 + (len(out) << 3)
    return bytes(out)


def decode_vl64(buf: bytes, pos: int = 0) -> tuple[int, int]:
    if pos >= len(buf):
        return 0, pos
    b0 = buf[pos]
    total_bytes = (b0 >> 3) & 7
    negative = (b0 & 4) == 4
    val = b0 & 3
    shift = 2
    for i in range(1, total_bytes):
        if pos + i >= len(buf):
            break
        val |= (buf[pos + i] & 0x3F) << shift
        shift += 6
    return (-val if negative else val), pos + max(1, total_bytes)


def read_b64_string(buf: bytes, pos: int) -> tuple[str, int]:
    if pos + 2 > len(buf):
        return "", len(buf)
    slen = decode_b64(buf[pos : pos + 2])
    pos += 2
    s = buf[pos : pos + slen].decode("utf-8", errors="replace")
    return s, pos + slen


def build_packet(header_id: int, body: bytes = b"") -> bytes:
    """Server -> Client Shockwave frame: [2-byte B64 header][body][0x01]."""
    return encode_b64(header_id, 2) + body + b"\x01"


# ---------------------------------------------------------------------------
# Stage 1: Handshake, Login & User Profile Packets
# ---------------------------------------------------------------------------

DEFAULT_FIGURE = "hr-100-61.hd-180-1.ch-210-66.lg-270-82.sh-290-80"

# Standard model_a heightmap (10 rows x 12 cols, walkable 0 tiles, door at x=3, y=5)
ROOM_MODEL = "model_a"
ROOM_ID = 1
ROOM_NAME = "Local Sandbox Lounge"
ROOM_DESC = "Offline Habbo Origins Stage 2 test room — click to walk and type to chat!"
ROOM_HEIGHTMAP_ROWS = [
    "xxxxxxxxxxxx",
    "xxxx00000000",
    "xxxx00000000",
    "xxxx00000000",
    "xxxx00000000",
    "xxx000000000",
    "xxxx00000000",
    "xxxx00000000",
    "xxxx00000000",
    "xxxx00000000",
]


def is_walkable(x: int, y: int) -> bool:
    if 0 <= y < len(ROOM_HEIGHTMAP_ROWS) and 0 <= x < len(ROOM_HEIGHTMAP_ROWS[y]):
        return ROOM_HEIGHTMAP_ROWS[y][x] != "x"
    return False


def calc_direction(x1: int, y1: int, x2: int, y2: int) -> int:
    dx = max(-1, min(1, x2 - x1))
    dy = max(-1, min(1, y2 - y1))
    mapping = {
        (0, -1): 0,
        (1, -1): 1,
        (1, 0): 2,
        (1, 1): 3,
        (0, 1): 4,
        (-1, 1): 5,
        (-1, 0): 6,
        (-1, -1): 7,
    }
    return mapping.get((dx, dy), 2)


def pkt_hello() -> bytes:
    return build_packet(0)


def pkt_crypto_parameters(enabled: bool = False) -> bytes:
    return build_packet(277, encode_vl64(1 if enabled else 0))


def pkt_session_parameters() -> bytes:
    params = [
        (0, encode_vl64(0)),
        (1, encode_vl64(0)),
        (2, encode_vl64(0)),
        (3, encode_vl64(0)),
        (4, encode_vl64(0)),
        (5, b"dd-MM-yyyy\x02"),
        (6, encode_vl64(0)),
        (7, encode_vl64(1)),
        (8, b"\x02"),
        (9, encode_vl64(0)),
    ]
    body = bytearray(encode_vl64(len(params)))
    for k, v in params:
        body += encode_vl64(k) + v
    return build_packet(257, bytes(body))


def pkt_fuse_rights() -> bytes:
    rights = [
        "fuse_login",
        "fuse_trade",
        "fuse_buy_credits",
        "fuse_habbo_club",
        "fuse_enter_full_rooms",
        "fuse_enter_locked_rooms",
    ]
    return build_packet(2, b"".join(r.encode("utf-8") + b"\x02" for r in rights))


def pkt_login_ok() -> bytes:
    return build_packet(3)


def pkt_user_object(username: str) -> bytes:
    """ID 5: handleUserObj — exact Origins binary layout verified from scripts.bin."""
    body = bytearray()
    body += encode_vl64(1)                            # user_id
    body += username.encode("utf-8") + b"\x02"        # name
    body += DEFAULT_FIGURE.encode("utf-8") + b"\x02"  # figure
    body += b"M\x02"                                  # sex
    body += b"Local Traverse Town\x02"                # customData / motto
    body += encode_vl64(10)                           # ph_tickets
    body += b"\x02"                                   # ph_figure
    body += encode_vl64(10)                           # photo_film
    body += encode_vl64(0)                            # directMail
    body += encode_vl64(1)                            # onlineStatus
    for _ in range(12):                               # extra flags (offlineMessaging, tutorials, etc.)
        body += encode_vl64(0)
    return build_packet(5, bytes(body))


def pkt_credit_balance(credits: int = 10000) -> bytes:
    return build_packet(6, f"{credits}.0".encode("utf-8"))


def pkt_available_badges() -> bytes:
    return build_packet(229, encode_vl64(0) + encode_vl64(0) + encode_vl64(0))


def pkt_ping() -> bytes:
    return build_packet(50)


# ---------------------------------------------------------------------------
# Stage 2: Navigator & Room Packets
# ---------------------------------------------------------------------------

def pkt_navnodeinfo(category_id: int, username: str, hide_full: bool = False) -> bytes:
    """ID 220: NAVNODEINFO (category header + guest room list + subcategories)."""
    body = bytearray()
    body += encode_vl64(1 if hide_full else 0)
    body += encode_vl64(category_id)
    # node_type: 2 = guest rooms category (flat list)
    body += encode_vl64(2)
    body += b"Local Traverse Town\x02"
    body += encode_vl64(1)   # current users
    body += encode_vl64(25)  # max users
    body += encode_vl64(0)   # parent category id

    # Guest room count = 1
    body += encode_vl64(1)
    body += encode_vl64(ROOM_ID)
    body += ROOM_NAME.encode("utf-8") + b"\x02"
    body += username.encode("utf-8") + b"\x02"
    body += b"open\x02"
    body += encode_vl64(1)   # visitors now
    body += encode_vl64(25)  # max visitors
    body += ROOM_DESC.encode("utf-8") + b"\x02"
    return build_packet(220, bytes(body))


def pkt_userflatcats() -> bytes:
    """ID 221: USERFLATCATS."""
    body = encode_vl64(1) + encode_vl64(4) + b"Local Rooms\x02"
    return build_packet(221, body)


def pkt_flat_list_tab(header_id: int, username: str) -> bytes:
    """ID 16 (OWN_ROOMS) / 55 (SEARCH_RESULTS) — classic tab-delimited flat rows."""
    row = f"{ROOM_ID}\t{ROOM_NAME}\t{username}\topen\tx\t1\t25\tnull\t{ROOM_DESC}\r"
    return build_packet(header_id, row.encode("utf-8"))


def pkt_flatinfo(username: str) -> bytes:
    """ID 54: FLATINFO."""
    body = bytearray()
    body += encode_vl64(1)  # superusers / allow others
    body += encode_vl64(0)  # access type (0=open)
    body += encode_vl64(ROOM_ID)
    body += username.encode("utf-8") + b"\x02"
    body += ROOM_MODEL.encode("utf-8") + b"\x02"
    body += ROOM_NAME.encode("utf-8") + b"\x02"
    body += ROOM_DESC.encode("utf-8") + b"\x02"
    body += encode_vl64(1)  # show owner name
    body += encode_vl64(1)  # allow trading
    body += encode_vl64(0)  # alert
    body += encode_vl64(1)  # visitors now
    body += encode_vl64(25)  # max visitors
    return build_packet(54, bytes(body))


def pkt_recommended_rooms(username: str) -> bytes:
    """ID 351: RECOMMENDED_ROOMS."""
    body = bytearray(encode_vl64(1))
    body += encode_vl64(ROOM_ID)
    body += ROOM_NAME.encode("utf-8") + b"\x02"
    body += username.encode("utf-8") + b"\x02"
    body += b"open\x02"
    body += encode_vl64(1)
    body += encode_vl64(25)
    body += ROOM_DESC.encode("utf-8") + b"\x02"
    return build_packet(351, bytes(body))


def pkt_flat_letin() -> bytes:
    return build_packet(41)


def pkt_room_ready() -> bytes:
    return build_packet(69, f"{ROOM_MODEL} {ROOM_ID}".encode("utf-8"))


def pkt_you_are_controller() -> bytes:
    return build_packet(42)


def pkt_you_are_owner() -> bytes:
    return build_packet(47)


def pkt_interstitial() -> bytes:
    return build_packet(258, b"0")


def pkt_room_ad() -> bytes:
    return build_packet(208, b"0")


def pkt_heightmap() -> bytes:
    hmap = "\r".join(ROOM_HEIGHTMAP_ROWS) + "\r"
    return build_packet(31, hmap.encode("utf-8"))


def pkt_active_objects_empty() -> bytes:
    return build_packet(32, encode_vl64(0))


def pkt_wall_items_empty() -> bytes:
    return build_packet(45, b"")


def pkt_users(username: str, x: int, y: int) -> bytes:
    """ID 28: USERS — spawns the local player's Habbo avatar."""
    lines = [
        "i:0",
        f"a:1",
        f"n:{username}",
        f"f:{DEFAULT_FIGURE}",
        "s:M",
        f"l:{x} {y} 0.0",
        "c:Local Traverse Town",
    ]
    return build_packet(28, ("\r".join(lines) + "\r").encode("utf-8"))


def pkt_status(x: int, y: int, rot: int, action: str = "") -> bytes:
    """ID 34: STATUS — updates avatar position, facing, and walk/wave/dance."""
    line = f"0 {x},{y},0.0,{rot},{rot}/{action}/\r"
    return build_packet(34, line.encode("utf-8"))


def pkt_chat(header_id: int, text: str) -> bytes:
    """ID 24 (CHAT) or ID 26 (SHOUT)."""
    body = encode_vl64(0) + text.encode("utf-8") + b"\x02"
    return build_packet(header_id, body)


def pkt_close_room() -> bytes:
    return build_packet(18)


# ---------------------------------------------------------------------------
# Client Session & Connection Handler
# ---------------------------------------------------------------------------

KNOWN_OUTGOING = {
    2: "ROOM_DIRECTORY",
    4: "TRY_LOGIN",
    7: "GET_INFO",
    8: "GET_CREDITS",
    13: "SBUSYF",
    16: "SUSERF",
    17: "SRCHF",
    18: "GETFVRF",
    21: "GETFLATINFO",
    26: "CLUB_GET_INFO",
    52: "CHAT",
    53: "QUIT",
    55: "SHOUT",
    57: "TRYFLAT",
    59: "GOTOFLAT",
    60: "G_HMAP",
    61: "G_USRS",
    62: "G_OBJS",
    63: "G_ITEMS",
    64: "G_STAT",
    75: "MOVE",
    79: "LOOKTO",
    93: "DANCE",
    94: "WAVE",
    126: "GET_ROOM_AD",
    150: "NAVIGATE",
    151: "GETUSERFLATCATS",
    157: "GETAVAILABLEBADGES",
    181: "GET_SESSION_PARAMETERS",
    182: "GET_INTEREST",
    196: "PONG",
    202: "GENERATEKEY",
    204: "SSO",
    206: "INIT_CRYPTO",
    264: "GET_RECOMMENDED_ROOMS",
    1269: "ORIGINS_MOVE",
}


class GameSession:
    def __init__(self, conn: socket.socket, addr: tuple[str, int]) -> None:
        self.conn = conn
        self.addr = addr
        self.send_lock = threading.Lock()
        self.username = "LocalHabbo"
        self.x = 3
        self.y = 5
        self.rot = 2
        self.in_room = False
        self.walk_seq = 0

    def send(self, label: str, pkt: bytes) -> None:
        hdr = decode_b64(pkt[:2])
        with self.send_lock:
            print(f"[{ts()}] S->C #{hdr:<4d} ({label}) len={len(pkt)} raw={pkt[:90]!r}", flush=True)
            self.conn.sendall(pkt)

    def start_walk(self, tx: int, ty: int) -> None:
        if not is_walkable(tx, ty):
            print(f"[{ts()}] WALK ignored unwalkable target ({tx},{ty})", flush=True)
            return
        self.walk_seq += 1
        my_seq = self.walk_seq

        def _walk_worker() -> None:
            while self.in_room and self.walk_seq == my_seq and (self.x != tx or self.y != ty):
                nx = self.x + (1 if tx > self.x else (-1 if tx < self.x else 0))
                ny = self.y + (1 if ty > self.y else (-1 if ty < self.y else 0))
                if not is_walkable(nx, ny):
                    # Try axis-aligned fallback
                    if nx != self.x and is_walkable(nx, self.y):
                        ny = self.y
                    elif ny != self.y and is_walkable(self.x, ny):
                        nx = self.x
                    else:
                        break
                self.rot = calc_direction(self.x, self.y, nx, ny)
                try:
                    self.send("STATUS(mv)", pkt_status(self.x, self.y, self.rot, f"mv {nx},{ny},0.0"))
                except OSError:
                    return
                time.sleep(0.45)
                self.x, self.y = nx, ny
            if self.in_room and self.walk_seq == my_seq:
                try:
                    self.send("STATUS(idle)", pkt_status(self.x, self.y, self.rot, ""))
                except OSError:
                    return

        threading.Thread(target=_walk_worker, daemon=True).start()


def handle_game_client(conn: socket.socket, addr: tuple[str, int]) -> None:
    print(f"[{ts()}] GAME CONNECT {addr[0]}:{addr[1]}", flush=True)
    conn.settimeout(0.05)
    try:
        peek = conn.recv(1, socket.MSG_PEEK)
        if peek == b"":
            print(f"[{ts()}] GAME PROBE CLOSED {addr[0]}:{addr[1]} (pre-login reachability check)", flush=True)
            conn.close()
            return
    except socket.timeout:
        pass
    except OSError:
        conn.close()
        return

    conn.settimeout(1.0)
    sess = GameSession(conn, addr)
    last_ping = time.monotonic()
    buf = bytearray()

    try:
        sess.send("HELLO", pkt_hello())

        while True:
            now = time.monotonic()
            if now - last_ping >= 20.0:
                sess.send("PING", pkt_ping())
                last_ping = now

            try:
                chunk = conn.recv(4096)
            except socket.timeout:
                continue
            if not chunk:
                print(f"[{ts()}] GAME EOF {addr[0]}:{addr[1]}", flush=True)
                break

            buf.extend(chunk)

            while len(buf) >= 3:
                frame_len = decode_b64(bytes(buf[:3]))
                if frame_len < 2 or frame_len > 65536:
                    print(
                        f"[{ts()}] C->S RAW/UNFRAMED ({len(buf)}B): hex={bytes(buf[:64]).hex(' ')} ascii={bytes(buf[:64])!r}",
                        flush=True,
                    )
                    buf.clear()
                    break
                if len(buf) < 3 + frame_len:
                    break

                frame = bytes(buf[3 : 3 + frame_len])
                del buf[: 3 + frame_len]

                hdr = decode_b64(frame[:2])
                payload = frame[2:]
                name = KNOWN_OUTGOING.get(hdr, f"PKT_{hdr}")
                print(
                    f"[{ts()}] C->S #{hdr:<4d} ({name}) hdr_b64={frame[:2].decode('latin1')} len={len(payload)} payload={payload[:100]!r}",
                    flush=True,
                )

                # --- Stage 1: Handshake & Login ---
                if hdr == 206:  # INIT_CRYPTO
                    sess.send("CRYPTO_PARAMETERS(off)", pkt_crypto_parameters(False))
                    sess.send("SESSION_PARAMETERS", pkt_session_parameters())
                elif hdr == 181:  # GET_SESSION_PARAMETERS
                    sess.send("SESSION_PARAMETERS", pkt_session_parameters())
                elif hdr == 202:  # GENERATEKEY
                    pass
                elif hdr in (4, 204):  # TRY_LOGIN / SSO
                    parsed_user, _ = read_b64_string(payload, 0)
                    if parsed_user and all(32 <= ord(c) < 127 for c in parsed_user):
                        sess.username = parsed_user.split("@")[0] or parsed_user
                    print(f"[{ts()}] LOGIN ACCEPTED for user={sess.username!r}", flush=True)
                    sess.send("FUSE_RIGHTS", pkt_fuse_rights())
                    sess.send("LOGIN_OK", pkt_login_ok())
                    sess.send("USER_OBJECT", pkt_user_object(sess.username))
                    sess.send("CREDIT_BALANCE", pkt_credit_balance(10000))
                    sess.send("AVAILABLE_BADGES", pkt_available_badges())
                elif hdr == 7:  # GET_INFO
                    sess.send("USER_OBJECT", pkt_user_object(sess.username))
                elif hdr == 8:  # GET_CREDITS
                    sess.send("CREDIT_BALANCE", pkt_credit_balance(10000))
                elif hdr == 157:  # GETAVAILABLEBADGES
                    sess.send("AVAILABLE_BADGES", pkt_available_badges())
                elif hdr == 196:  # PONG
                    pass

                # --- Stage 2: Navigator ---
                elif hdr == 150:  # NAVIGATE
                    hide_full_v, p = decode_vl64(payload, 0)
                    cat_id, _ = decode_vl64(payload, p)
                    sess.send("NAVNODEINFO", pkt_navnodeinfo(cat_id, sess.username, bool(hide_full_v)))
                elif hdr == 151:  # GETUSERFLATCATS
                    sess.send("USERFLATCATS", pkt_userflatcats())
                elif hdr in (13, 16):  # SBUSYF / SUSERF
                    sess.send("OWN_ROOMS", pkt_flat_list_tab(16, sess.username))
                elif hdr == 17:  # SRCHF
                    sess.send("SEARCH_RESULTS", pkt_flat_list_tab(55, sess.username))
                elif hdr == 18:  # GETFVRF
                    sess.send("FAVORITE_ROOMS", pkt_flat_list_tab(61, sess.username))
                elif hdr == 21:  # GETFLATINFO
                    sess.send("FLATINFO", pkt_flatinfo(sess.username))
                elif hdr == 264:  # GET_RECOMMENDED_ROOMS
                    sess.send("RECOMMENDED_ROOMS", pkt_recommended_rooms(sess.username))

                # --- Stage 2: Room Entry ---
                elif hdr == 2:  # ROOM_DIRECTORY (classic Shockwave room enter)
                    sess.send("OPC_OK", build_packet(19))
                elif hdr == 57:  # TRYFLAT
                    sess.send("FLAT_LETIN", pkt_flat_letin())
                elif hdr == 59:  # GOTOFLAT
                    sess.in_room = True
                    sess.x, sess.y, sess.rot = 3, 5, 2
                    sess.send("ROOM_READY", pkt_room_ready())
                    sess.send("YOUARECONTROLLER", pkt_you_are_controller())
                    sess.send("YOUAREOWNER", pkt_you_are_owner())
                elif hdr == 182:  # GET_INTEREST
                    sess.send("INTERSTITIALDATA", pkt_interstitial())
                elif hdr == 126:  # GET_ROOM_AD
                    sess.send("ROOMAD", pkt_room_ad())
                elif hdr == 60:  # G_HMAP
                    sess.send("HEIGHTMAP", pkt_heightmap())
                elif hdr == 62:  # G_OBJS
                    sess.send("ACTIVE_OBJECTS", pkt_active_objects_empty())
                elif hdr == 63:  # G_ITEMS
                    sess.send("ITEMS", pkt_wall_items_empty())
                elif hdr == 61:  # G_USRS
                    sess.send("USERS", pkt_users(sess.username, sess.x, sess.y))
                elif hdr == 64:  # G_STAT
                    sess.send("STATUS", pkt_status(sess.x, sess.y, sess.rot))
                elif hdr == 53:  # QUIT (leave room)
                    sess.in_room = False
                    sess.walk_seq += 1
                    sess.send("CLOSE_ROOM", pkt_close_room())

                # --- Stage 2: Walking, Looking, Waving, Dancing & Chat ---
                elif hdr in (75, 1269):  # MOVE / ORIGINS_MOVE
                    if len(payload) >= 4:
                        tx = decode_b64(payload[0:2])
                        ty = decode_b64(payload[2:4])
                        print(f"[{ts()}] WALK request ({sess.x},{sess.y}) -> ({tx},{ty})", flush=True)
                        sess.start_walk(tx, ty)
                elif hdr == 79:  # LOOKTO
                    parts = payload.decode("utf-8", errors="ignore").split()
                    if len(parts) >= 2 and parts[0].lstrip("-").isdigit() and parts[1].lstrip("-").isdigit():
                        sess.rot = calc_direction(sess.x, sess.y, int(parts[0]), int(parts[1]))
                        sess.send("STATUS(look)", pkt_status(sess.x, sess.y, sess.rot))
                elif hdr == 94:  # WAVE
                    sess.send("STATUS(wave)", pkt_status(sess.x, sess.y, sess.rot, "wave"))
                elif hdr == 93:  # DANCE
                    sess.send("STATUS(dance)", pkt_status(sess.x, sess.y, sess.rot, "dance 1"))
                elif hdr == 52:  # CHAT
                    msg, _ = read_b64_string(payload, 0)
                    if msg:
                        sess.send("CHAT", pkt_chat(24, msg))
                elif hdr == 55:  # SHOUT
                    msg, _ = read_b64_string(payload, 0)
                    if msg:
                        sess.send("SHOUT", pkt_chat(26, msg))

    except OSError as exc:
        print(f"[{ts()}] GAME ERR {addr[0]}:{addr[1]}: {exc}", flush=True)
    finally:
        sess.in_room = False
        sess.walk_seq += 1
        try:
            conn.close()
        except OSError:
            pass
        print(f"[{ts()}] GAME CLOSED {addr[0]}:{addr[1]}", flush=True)


def handle_mus_client(conn: socket.socket, addr: tuple[str, int]) -> None:
    print(f"[{ts()}] MUS CONNECT {addr[0]}:{addr[1]}", flush=True)
    conn.settimeout(5.0)
    try:
        while True:
            try:
                data = conn.recv(4096)
            except socket.timeout:
                continue
            if not data:
                break
            print(f"[{ts()}] MUS C->S ({len(data)}B): {data[:80]!r}", flush=True)
    except OSError:
        pass
    finally:
        conn.close()
        print(f"[{ts()}] MUS CLOSED {addr[0]}:{addr[1]}", flush=True)


def serve_port(host: str, port: int, handler) -> None:
    srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind((host, port))
    srv.listen(16)
    print(f"[{ts()}] LISTENING on {host}:{port}", flush=True)
    while True:
        conn, addr = srv.accept()
        t = threading.Thread(target=handler, args=(conn, addr), daemon=True)
        t.start()


def main() -> int:
    parser = argparse.ArgumentParser(description="Stage 2 Local Habbo Origins Server")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--game-port", type=int, default=40003)
    parser.add_argument("--mus-port", type=int, default=40002)
    args = parser.parse_args()

    threading.Thread(target=serve_port, args=(args.host, args.mus_port, handle_mus_client), daemon=True).start()
    serve_port(args.host, args.game_port, handle_game_client)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
