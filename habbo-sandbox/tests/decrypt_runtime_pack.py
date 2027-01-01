#!/usr/bin/env python3
"""Decrypt and decompress Habbo Origins runtime.pack entries (read-only on clients/Studio/)."""

from __future__ import annotations

import argparse
import hashlib
import hmac
import pathlib
import struct
import sys

try:
    from compression import zstd
except ImportError:
    try:
        import zstandard as zstd  # type: ignore[no-redef]
    except ImportError:
        import pyzstd as zstd  # type: ignore[no-redef]

from cryptography.hazmat.primitives.ciphers import Cipher, algorithms


ROOT = pathlib.Path(__file__).resolve().parents[1]
EXE_PATH = ROOT / "clients" / "Studio" / "habbo_client_dev.exe"
PACK_PATH = ROOT / "clients" / "Studio" / "runtime.pack"
UNPACKED_DIR = ROOT / "tests" / "unpacked-runtime"

# Keyring blob file offsets in habbo_client_dev.exe (.rdata, VA delta = 0x3000)
# FUN_141b6b450:
#   FUN_141b6b120(..., PTR_DAT_14278c9c0 [0x02690F40], PTR_DAT_14278c9d0 [0x02690F80], 0x26, "habbo-asset-keyring:0")
#   FUN_141b6b120(..., PTR_DAT_14278c9e0 [0x02690F20], PTR_DAT_14278c9f0 [0x02690F60], 0x20, "habbo-asset-keyring:36")
KEY36_HMAC_KEY_OFF = 0x02690F20  # 32 bytes
KEY0_HMAC_KEY_OFF = 0x02690F40   # 32 bytes
KEY36_MASKED_OFF = 0x02690F60    # 32 bytes
KEY0_MASKED_OFF = 0x02690F80     # 38 bytes (0x26)


def kdf_xor_141b6b120(hmac_key: bytes, data: bytes, label: bytes) -> bytes:
    """Exact implementation of FUN_141b6b120: counter-mode HMAC-SHA256 + XOR."""
    out = bytearray(len(data))
    for i in range(0, len(data), 32):
        ctr = (i // 32) & 0xFF
        pad = hmac.new(hmac_key, label + bytes([ctr]), hashlib.sha256).digest()
        chunk = data[i : i + 32]
        for j, b in enumerate(chunk):
            out[i + j] = b ^ pad[j]
    return bytes(out)


def chacha20_xor_at_offset(key32: bytes, nonce12: bytes, file_offset: int, data: bytes) -> bytes:
    """Exact implementation of FUN_141b6ae10: RFC 8439 ChaCha20 seeked to file_offset."""
    block_ctr = file_offset >> 6
    intra_off = file_offset & 0x3F
    # cryptography's ChaCha20 expects 16-byte nonce = 4-byte LE block counter + 12-byte nonce
    iv16 = struct.pack("<I", block_ctr) + nonce12
    dec = Cipher(algorithms.ChaCha20(key32, iv16), mode=None).decryptor()
    if intra_off:
        dec.update(b"\x00" * intra_off)
    return dec.update(data)


def zstd_decompress(buf: bytes) -> bytes:
    if hasattr(zstd, "decompress"):
        return zstd.decompress(buf)
    return zstd.ZstdDecompressor().decompress(buf)


def fmt_hex_ascii(buf: bytes, limit: int = 64) -> str:
    b = buf[:limit]
    asc = "".join(chr(c) if 32 <= c < 127 else "." for c in b)
    return f"hex ({len(b)}B): {b.hex()}\nascii: {asc}"


def parse_hpak_toc(pack_bytes: bytes) -> tuple[int, bytes, list[tuple[str, int, int, int, int]]]:
    magic, version, flags, count, field10 = struct.unpack_from("<4sIIII", pack_bytes, 0)
    if magic != b"HPAK" or version != 2:
        raise ValueError(f"Unexpected HPAK header: magic={magic!r}, version={version}")
    key_id = field10 & 0xFF
    nonce12 = pack_bytes[20:32]

    pos = 32
    entries: list[tuple[str, int, int, int, int]] = []
    for _ in range(count):
        (name_len,) = struct.unpack_from("<H", pack_bytes, pos)
        pos += 2
        name = pack_bytes[pos : pos + name_len].decode("ascii")
        pos += name_len
        offset, stored_size, uncomp_size, codec_flags = struct.unpack_from("<QQQQ", pack_bytes, pos)
        pos += 32
        entries.append((name, offset, stored_size, uncomp_size, codec_flags))
    return key_id, nonce12, entries


def derive_keys(
    exe_path: pathlib.Path,
    key36_offset: int = KEY36_HMAC_KEY_OFF,
) -> tuple[bytes, bytes]:
    """Derive keyring 0 and 36 without modifying the client executable."""
    if key36_offset < 0:
        raise ValueError("key36 offset cannot be negative")
    with exe_path.open("rb") as handle:
        handle.seek(key36_offset)
        blob = handle.read(0x86)
    if len(blob) != 0x86:
        raise ValueError(f"could not read the complete keyring at 0x{key36_offset:x}")
    key0 = kdf_xor_141b6b120(blob[0x20:0x40], blob[0x60:0x86], b"habbo-asset-keyring:0")
    key36 = kdf_xor_141b6b120(blob[0x00:0x20], blob[0x40:0x60], b"habbo-asset-keyring:36")
    return key0, key36


def decrypt_pack(
    exe_path: pathlib.Path,
    pack_path: pathlib.Path,
    output_dir: pathlib.Path,
    key36_offset: int = KEY36_HMAC_KEY_OFF,
) -> list[dict[str, int | str]]:
    """Decrypt every HPAK entry directly from pack_path into output_dir."""
    _key0, key36 = derive_keys(exe_path, key36_offset)
    pack_bytes = pack_path.read_bytes()
    key_id, nonce12, entries = parse_hpak_toc(pack_bytes)
    if key_id != 0x24:
        raise ValueError(f"unsupported HPAK key ID {key_id} (expected 36)")
    output_dir.mkdir(parents=True, exist_ok=True)
    results: list[dict[str, int | str]] = []
    for name, offset, stored_size, uncomp_size, _codec_flags in entries:
        if not name or name in {".", ".."} or "/" in name or "\\" in name:
            raise ValueError(f"unsafe HPAK entry name: {name!r}")
        raw_bytes = pack_bytes[offset:offset + stored_size]
        if len(raw_bytes) != stored_size:
            raise ValueError(f"{name}: entry runs past the pack end")
        try:
            decrypted = chacha20_xor_at_offset(key36, nonce12, offset, raw_bytes)
            decomp = zstd_decompress(decrypted)
        except Exception as exc:
            raise ValueError(
                f"{name}: decryption/decompression failed; the keyring offset or pack format may have changed: {exc}"
            ) from exc
        if len(decomp) != uncomp_size:
            raise ValueError(f"{name}: decompressed {len(decomp)} != expected {uncomp_size}")
        out_path = output_dir / f"{name}.bin"
        out_path.write_bytes(decomp)
        results.append({
            "name": name,
            "offset": offset,
            "storedSize": stored_size,
            "uncompressedSize": len(decomp),
            "sha256": hashlib.sha256(decomp).hexdigest(),
            "output": out_path.name,
        })
    return results


def auto_int(value: str) -> int:
    return int(value, 0)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exe", type=pathlib.Path, default=EXE_PATH)
    parser.add_argument("--pack", type=pathlib.Path, default=PACK_PATH)
    parser.add_argument("--output-dir", type=pathlib.Path, default=UNPACKED_DIR)
    parser.add_argument("--key36-offset", type=auto_int, default=KEY36_HMAC_KEY_OFF)
    args = parser.parse_args(argv)
    try:
        results = decrypt_pack(args.exe, args.pack, args.output_dir, args.key36_offset)
    except Exception as exc:
        print(f"runtime.pack decryption failed: {exc}", file=sys.stderr)
        return 1
    for result in results:
        print(
            f"[OK] {result['name']:<18} off=0x{result['offset']:06X}  "
            f"stored={result['storedSize']:>10,}  uncomp={result['uncompressedSize']:>10,}  "
            f"-> {result['output']}"
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
