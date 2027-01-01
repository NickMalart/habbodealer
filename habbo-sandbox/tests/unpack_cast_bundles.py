#!/usr/bin/env python3
"""Read-only HABBOCB2 cast-package decoder and asset inventory.

The outer runtime.pack decoder recovers key36.  Cast packages use that key with
their own nonce: HCH2+zstd metadata at offset 32, then raw asset bytes encrypted
with ChaCha20 at the absolute payload offset.
"""

from __future__ import annotations

import argparse
import collections
import hashlib
import json
import pathlib
import struct
from typing import Any

from decrypt_runtime_pack import (
    EXE_PATH,
    KEY36_HMAC_KEY_OFF,
    chacha20_xor_at_offset,
    derive_keys,
    zstd_decompress,
)


ROOT = pathlib.Path(__file__).resolve().parents[1]
CAST_DIR = ROOT / "clients" / "Studio" / "client-data" / "casts"
INDEX_PATH = ROOT / "clients" / "Studio" / "client-data" / "cast-index.json"
MOVIE_PATH = ROOT / "clients" / "Studio" / "client-data" / "movie.json"


class BundleError(ValueError):
    pass


def derive_key36(
    exe_path: pathlib.Path = EXE_PATH,
    key36_offset: int = KEY36_HMAC_KEY_OFF,
) -> bytes:
    _key0, key36 = derive_keys(exe_path, key36_offset)
    return key36


def decode_bundle(path: pathlib.Path, key36: bytes, *, include_assets: bool = False) -> dict[str, Any]:
    sealed = path.read_bytes()
    if len(sealed) < 32 or sealed[:8] != b"HABBOCB2":
        raise BundleError(f"{path.name}: expected a 32-byte HABBOCB2 envelope")
    if sealed[8] != 0x24 or sealed[9] != 1 or sealed[10:12] != b"\0\0":
        raise BundleError(f"{path.name}: unsupported key/version/flags {sealed[8:12].hex()}")
    nonce = sealed[12:24]
    encrypted_header_length, plain_header_length = struct.unpack_from(">II", sealed, 24)
    payload_offset = 32 + encrypted_header_length
    if payload_offset > len(sealed):
        raise BundleError(f"{path.name}: header runs past end of file")
    encrypted_header = sealed[32:payload_offset]
    plain_header = chacha20_xor_at_offset(key36, nonce, 32, encrypted_header)
    if plain_header[:4] != b"HCH2" or plain_header[4:8] != b"\x28\xb5\x2f\xfd":
        raise BundleError(f"{path.name}: invalid HCH2/zstd header marker")
    header_bytes = zstd_decompress(plain_header[4:])
    if len(header_bytes) != plain_header_length:
        raise BundleError(
            f"{path.name}: header length {len(header_bytes)} != declared {plain_header_length}"
        )
    header = json.loads(header_bytes)
    if header.get("format") != "habbo-cast-package" or header.get("version") != 2:
        raise BundleError(f"{path.name}: unsupported package format")
    payload = chacha20_xor_at_offset(key36, nonce, payload_offset, sealed[payload_offset:])
    assets = header.get("assets")
    if not isinstance(assets, list):
        raise BundleError(f"{path.name}: assets is not an array")
    cursor = 0
    decoded_assets: list[dict[str, Any]] = []
    for asset in assets:
        if not isinstance(asset, dict) or not isinstance(asset.get("id"), str):
            raise BundleError(f"{path.name}: invalid asset record")
        offset, length = asset.get("offset"), asset.get("length")
        if not isinstance(offset, int) or not isinstance(length, int) or offset != cursor or length < 0:
            raise BundleError(f"{path.name}: non-contiguous asset range at {asset!r}")
        end = offset + length
        if end > len(payload):
            raise BundleError(f"{path.name}: asset {asset['id']} runs past payload")
        raw = payload[offset:end]
        record: dict[str, Any] = {
            "id": asset["id"], "offset": offset, "length": length,
            "sha256": hashlib.sha256(raw).hexdigest(),
        }
        if raw.startswith(b"\x89PNG\r\n\x1a\n"):
            record["kind"] = "png"
        elif raw.startswith(b"GIF8"):
            record["kind"] = "gif"
        elif raw.startswith(b"RIFF"):
            record["kind"] = "riff"
        else:
            record["kind"] = "raw"
        if include_assets:
            record["data"] = raw
        decoded_assets.append(record)
        cursor = end
    if cursor != len(payload):
        raise BundleError(f"{path.name}: {len(payload) - cursor} unindexed payload bytes")
    members = header.get("bundle", {}).get("members", {})
    member_counts = {name: len(members.get(name, [])) for name in (
        "palettes", "bitmaps", "fields", "scripts", "sounds", "shapes",
    )}
    return {
        "file": path.name,
        "sealedBytes": len(sealed),
        "sealedSha256": hashlib.sha256(sealed).hexdigest(),
        "encryptedHeaderBytes": encrypted_header_length,
        "plainHeaderBytes": plain_header_length,
        "payloadOffset": payload_offset,
        "payloadBytes": len(payload),
        "payloadSha256": hashlib.sha256(payload).hexdigest(),
        "header": header,
        "memberCounts": member_counts,
        "assetCount": len(decoded_assets),
        "assets": decoded_assets,
    }


def public_result(result: dict[str, Any], *, include_assets: bool) -> dict[str, Any]:
    header = result.pop("header")
    assets = result.pop("assets")
    for asset in assets:
        asset.pop("data", None)
    result["castKey"] = header.get("bundle", {}).get("cast", {}).get("key")
    result["initialCastNames"] = sorted(header.get("bundle", {}).get("initialCasts", {}))
    result["assets"] = assets if include_assets or len(assets) <= 6 else assets[:3] + assets[-3:]
    result["assetRecordsOmitted"] = 0 if include_assets or len(assets) <= 6 else len(assets) - 6
    return result


def safe_asset_path(root: pathlib.Path, asset_id: str) -> pathlib.Path:
    relative = pathlib.PurePosixPath(asset_id)
    if relative.is_absolute() or not relative.parts or any(part in {"", ".", ".."} for part in relative.parts):
        raise BundleError(f"unsafe asset id: {asset_id!r}")
    candidate = root.joinpath(*relative.parts)
    if not candidate.resolve().is_relative_to(root.resolve()):
        raise BundleError(f"asset escapes extraction root: {asset_id!r}")
    return candidate


def auto_int(value: str) -> int:
    return int(value, 0)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cast-dir", type=pathlib.Path, default=CAST_DIR)
    parser.add_argument("--index", type=pathlib.Path, default=INDEX_PATH)
    parser.add_argument("--movie", type=pathlib.Path, default=MOVIE_PATH)
    parser.add_argument("--exe", type=pathlib.Path, default=EXE_PATH)
    parser.add_argument("--key36-offset", type=auto_int, default=KEY36_HMAC_KEY_OFF)
    parser.add_argument("--output", type=pathlib.Path, required=True)
    parser.add_argument("--extract-dir", type=pathlib.Path)
    parser.add_argument("--include-assets", action="store_true", help="include every asset record in JSON")
    args = parser.parse_args(argv)
    key36 = derive_key36(args.exe, args.key36_offset)
    index = json.loads(args.index.read_text(encoding="utf-8"))
    movie = json.loads(args.movie.read_text(encoding="utf-8"))
    indexed = {entry["bundle"]: (name, entry) for name, entry in index["casts"].items()}
    movie_references = {
        cast.get("definition", {}).get("bundle")
        for cast in movie.get("casts", [])
        if cast.get("definition", {}).get("bundle")
    }
    results: list[dict[str, Any]] = []
    failures: list[dict[str, str]] = []
    member_totals: collections.Counter[str] = collections.Counter()
    asset_kinds: collections.Counter[str] = collections.Counter()
    for path in sorted(args.cast_dir.glob("*.hcb")):
        bundle_name = f"casts/{path.name}"
        try:
            decoded = decode_bundle(path, key36, include_assets=args.extract_dir is not None)
            member_totals.update(decoded["memberCounts"])
            asset_kinds.update(asset["kind"] for asset in decoded["assets"])
            index_entry = indexed.get(bundle_name)
            index_name, index_metadata = index_entry if index_entry else (None, None)
            if index_metadata:
                comparisons = {
                    "bitmapCount": decoded["memberCounts"]["bitmaps"],
                    "fieldCount": decoded["memberCounts"]["fields"],
                    "scriptCount": decoded["memberCounts"]["scripts"],
                }
                decoded["indexName"] = index_name
                decoded["indexCountsMatch"] = all(
                    index_metadata[key] == value for key, value in comparisons.items()
                )
                decoded["indexHashMatch"] = index_metadata["hash"] == decoded["sealedSha256"]
                decoded["indexLengthMatch"] = index_metadata["byteLength"] == decoded["sealedBytes"]
            else:
                decoded["indexName"] = None
                decoded["indexCountsMatch"] = None
                decoded["indexHashMatch"] = None
                decoded["indexLengthMatch"] = None
            decoded["movieReferenced"] = bundle_name in movie_references
            if args.extract_dir:
                for asset in decoded["assets"]:
                    raw = asset.pop("data")
                    destination = safe_asset_path(args.extract_dir, asset["id"])
                    destination.parent.mkdir(parents=True, exist_ok=True)
                    destination.write_bytes(raw)
                    if hashlib.sha256(raw).hexdigest() != asset["sha256"]:
                        raise BundleError(f"extracted hash mismatch: {asset['id']}")
            results.append(public_result(decoded, include_assets=args.include_assets))
        except Exception as exc:
            failures.append({"file": path.name, "error": str(exc)})
            print(f"FAIL {path.name}: {exc}")
    indexed_bundles = set(indexed)
    actual_bundles = {f"casts/{path.name}" for path in args.cast_dir.glob("*.hcb")}
    index_member_totals: collections.Counter[str] = collections.Counter()
    for _name, metadata in indexed.values():
        index_member_totals["bitmaps"] += metadata["bitmapCount"]
        index_member_totals["fields"] += metadata["fieldCount"]
        index_member_totals["scripts"] += metadata["scriptCount"]
    summary = {
        "bundleCount": len(results),
        "failureCount": len(failures),
        "failures": failures,
        "indexedCount": len(indexed),
        "unindexedBundles": sorted(actual_bundles - indexed_bundles),
        "missingIndexedBundles": sorted(indexed_bundles - actual_bundles),
        "movieReferencedButUnindexed": sorted(
            bundle for bundle in movie_references & actual_bundles if bundle not in indexed_bundles
        ),
        "indexCountMismatches": [r["file"] for r in results if r.get("indexCountsMatch") is False],
        "indexHashMismatches": [r["file"] for r in results if r.get("indexHashMatch") is False],
        "indexLengthMismatches": [r["file"] for r in results if r.get("indexLengthMatch") is False],
        "totalSealedBytes": sum(r["sealedBytes"] for r in results),
        "totalPayloadBytes": sum(r["payloadBytes"] for r in results),
        "totalAssets": sum(r["assetCount"] for r in results),
        "memberTotals": dict(member_totals),
        "indexMemberTotals": dict(index_member_totals),
        "indexMemberTotalsMatch": all(
            member_totals[name] == index_member_totals[name]
            for name in ("bitmaps", "fields", "scripts")
        ),
        "assetKinds": dict(asset_kinds),
        "results": results,
    }
    args.output.write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(json.dumps({key: value for key, value in summary.items() if key != "results"}, indent=2, sort_keys=True))
    return 1 if failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
