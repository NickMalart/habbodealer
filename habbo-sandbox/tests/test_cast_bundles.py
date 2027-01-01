#!/usr/bin/env python3
"""Integration tests for HABBOCB2 decoding and safe asset extraction."""

from __future__ import annotations

import contextlib
import io
import json
import pathlib
import shutil
import sys
import tempfile
import unittest
from unittest import mock

from unpack_cast_bundles import (
    CAST_DIR,
    INDEX_PATH,
    MOVIE_PATH,
    BundleError,
    decode_bundle,
    derive_key36,
    main,
    safe_asset_path,
)


class CastBundleTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.key36 = derive_key36()
        cls.index = json.loads(INDEX_PATH.read_text(encoding="utf-8"))

    def test_startup_is_metadata_only(self) -> None:
        result = decode_bundle(CAST_DIR / "startup.hcb", self.key36, include_assets=True)
        self.assertEqual(result["header"]["assets"], [])
        self.assertEqual(result["header"]["bundle"]["initialCasts"]["bin"]["members"], [])
        self.assertEqual(result["payloadBytes"], 0)
        self.assertEqual(result["assetCount"], 0)
        self.assertTrue(all(value == 0 for value in result["memberCounts"].values()))

    def test_all_bundles_match_index(self) -> None:
        indexed = {entry["bundle"]: entry for entry in self.index["casts"].values()}
        totals = {"bitmaps": 0, "fields": 0, "scripts": 0}
        paths = sorted(CAST_DIR.glob("*.hcb"))
        self.assertEqual(len(paths), 204)
        for path in paths:
            with self.subTest(bundle=path.name):
                result = decode_bundle(path, self.key36)
                metadata = indexed.get(f"casts/{path.name}")
                if metadata is None:
                    self.assertEqual(path.name, "startup.hcb")
                    continue
                self.assertEqual(result["sealedSha256"], metadata["hash"])
                self.assertEqual(result["sealedBytes"], metadata["byteLength"])
                self.assertEqual(result["memberCounts"]["bitmaps"], metadata["bitmapCount"])
                self.assertEqual(result["memberCounts"]["fields"], metadata["fieldCount"])
                self.assertEqual(result["memberCounts"]["scripts"], metadata["scriptCount"])
                totals["bitmaps"] += result["memberCounts"]["bitmaps"]
                totals["fields"] += result["memberCounts"]["fields"]
                totals["scripts"] += result["memberCounts"]["scripts"]
        self.assertEqual(totals, {"bitmaps": 32380, "fields": 2022, "scripts": 1293})

    def test_sample_extraction(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            casts = root / "casts"
            casts.mkdir()
            for name in ("startup.hcb", "empty.hcb", "habbo.hcb"):
                shutil.copy2(CAST_DIR / name, casts / name)
            output = root / "inventory.json"
            extracted = root / "extracted"
            argv = [
                "unpack_cast_bundles.py", "--cast-dir", str(casts),
                "--output", str(output), "--extract-dir", str(extracted),
            ]
            with mock.patch.object(sys, "argv", argv), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(main(), 0)
            summary = json.loads(output.read_text(encoding="utf-8"))
            self.assertEqual(summary["failureCount"], 0)
            files = [path for path in extracted.rglob("*") if path.is_file()]
            self.assertEqual(len(files), 63)
            self.assertEqual(sum(path.stat().st_size for path in files), 162129)
            self.assertEqual(
                (extracted / "habbo" / "bitmap" / "1" / "png").read_bytes()[:8],
                b"\x89PNG\r\n\x1a\n",
            )

    def test_asset_path_cannot_escape(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            with self.assertRaises(BundleError):
                safe_asset_path(pathlib.Path(temporary), "../outside.png")


if __name__ == "__main__":
    unittest.main()
