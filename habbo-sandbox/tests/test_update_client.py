#!/usr/bin/env python3
"""Tests for the numbered client-version update workflow."""

from __future__ import annotations

import json
import pathlib
import tempfile
import unittest

from update_client import (
    compare_results,
    load_client,
    select_versions,
    validate_pipeline,
    version_source,
    write_json,
)


def make_client(root: pathlib.Path, exe_name: str = "habbo_client.exe") -> None:
    casts = root / "client-data" / "casts"
    casts.mkdir(parents=True)
    (root / "runtime.pack").write_bytes(b"pack")
    (root / exe_name).write_bytes(b"exe")
    (root / "client-data" / "cast-index.json").write_text("{}", encoding="utf-8")
    (root / "client-data" / "movie.json").write_text("{}", encoding="utf-8")
    (casts / "example.hcb").write_bytes(b"hcb")


def write_result_set(
    root: pathlib.Path,
    *,
    scripts: int,
    bundle_hash: str,
    registered: dict[str, list[dict[str, object]]],
    sends: list[str],
) -> None:
    root.mkdir(parents=True, exist_ok=True)
    write_json(root / "hlsi-summary.json", {
        "checksumValid": True, "declaredNodes": 1, "decodedNodes": 1,
        "codeBytes": 2, "codeCovered": 2, "handlers": 1, "scripts": scripts,
    })
    write_json(root / "hlsi-roundtrip.json", {
        "roundTrip": 1, "handlers": 1, "nodes": 1, "bytes": 2,
    })
    write_json(root / "cast-bundle-inventory.json", {
        "failureCount": 0, "failures": [],
        "indexCountMismatches": [], "indexHashMismatches": [],
        "indexLengthMismatches": [], "missingIndexedBundles": [],
        "unindexedBundles": ["casts/startup.hcb"],
        "movieReferencedButUnindexed": ["casts/startup.hcb"],
        "indexMemberTotalsMatch": True, "bundleCount": 1, "totalAssets": 1,
        "results": [{
            "file": "example.hcb", "sealedSha256": bundle_hash,
            "assetCount": 1, "payloadBytes": 1, "memberCounts": {},
        }],
    })
    write_json(root / "protocol.json", {
        "registered": registered, "sendNames": {"send": sends},
        "dynamicRegistrations": [], "dynamicSends": {"sendDynamic": []},
    })


class UpdateClientTests(unittest.TestCase):
    def test_nested_client_and_config(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            source = pathlib.Path(temporary) / "002"
            nested = source / "Habbo Client"
            make_client(nested)
            (source / "client.json").write_text(json.dumps({
                "executable": "habbo_client.exe", "key36Offset": "0x1234",
            }), encoding="utf-8")
            client = load_client("002", source)
            self.assertEqual(client.root, nested.resolve())
            self.assertEqual(client.exe.name, "habbo_client.exe")
            self.assertEqual(client.key36_offset, 0x1234)

    def test_automatic_version_selection(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            versions = root / "client-versions"
            studio = root / "Studio"
            for version in ("002", "003", "004"):
                (versions / version).mkdir(parents=True)
            self.assertEqual(select_versions([], versions, studio), ("003", "004"))
            self.assertEqual(select_versions(["003"], versions, studio), ("002", "003"))
            self.assertEqual(select_versions(["002", "004"], versions, studio), ("002", "004"))

    def test_first_new_version_uses_studio_baseline(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            versions = root / "client-versions"
            studio = root / "Studio"
            (versions / "002").mkdir(parents=True)
            studio.mkdir()
            self.assertEqual(select_versions([], versions, studio), ("001", "002"))
            self.assertEqual(version_source("001", versions, studio), studio)

    def test_comparison_reports_bundle_and_protocol_changes(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            old = root / "old"
            new = root / "new"
            write_result_set(
                old, scripts=10, bundle_hash="old",
                registered={"SAME": [{"id": 1}], "OLD": [{"id": 2}], "CHANGE": [{"id": 3}]},
                sends=["SAME", "OLD"],
            )
            write_result_set(
                new, scripts=11, bundle_hash="new",
                registered={"SAME": [{"id": 1}], "NEW": [{"id": 4}], "CHANGE": [{"id": 5}]},
                sends=["SAME", "NEW"],
            )
            result = compare_results(old, new, "001", "002")
            self.assertEqual(result["protocol"]["registeredAdded"], ["NEW"])
            self.assertEqual(result["protocol"]["registeredRemoved"], ["OLD"])
            self.assertEqual(result["protocol"]["registrationIdChanges"], [
                {"name": "CHANGE", "oldIds": [3], "newIds": [5]},
            ])
            self.assertEqual(result["casts"]["changedBundles"][0]["file"], "example.hcb")
            self.assertEqual(result["hlsi"]["metricChanges"], [
                {"metric": "scripts", "old": 10, "new": 11},
            ])

    def test_validation_passes_with_dynamic_send_warning(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            output = pathlib.Path(temporary)
            write_result_set(
                output, scripts=1, bundle_hash="same",
                registered={"SAME": [{"id": 1}]}, sends=["SAME"],
            )
            result = validate_pipeline(output)
            self.assertEqual(result["status"], "pass")
            self.assertEqual(result["issues"], [])
            self.assertIn("dynamic arguments remain: 1", result["warnings"][0])


if __name__ == "__main__":
    unittest.main()
