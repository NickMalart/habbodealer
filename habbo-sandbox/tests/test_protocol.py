#!/usr/bin/env python3
"""Regression tests for AST-derived command registration and send inventory."""

from __future__ import annotations

import contextlib
import io
import json
import pathlib
import sys
import tempfile
import unittest
from unittest import mock

from extract_ast_packets import baseline_names
from extract_protocol import main


ROOT = pathlib.Path(__file__).resolve().parents[1]
BASELINE = ROOT / "SCRIPTS_AND_PACKETS.md"


class ProtocolTests(unittest.TestCase):
    def test_baseline_parser(self) -> None:
        self.assertEqual(len(baseline_names(BASELINE)), 662)

    def test_ast_protocol_inventory(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            output = pathlib.Path(temporary) / "protocol.json"
            argv = [
                "extract_protocol.py", "--baseline", str(BASELINE), "--output", str(output),
            ]
            with mock.patch.object(sys, "argv", argv), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(main(), 0)
            result = json.loads(output.read_text(encoding="utf-8"))
        self.assertEqual(result["registeredCount"], 686)
        self.assertEqual(sum(len(entries) for entries in result["registered"].values()), 737)
        self.assertEqual(result["exactSendCount"], 600)
        self.assertEqual(result["allSendCount"], 794)
        self.assertEqual(result["dynamicRegistrations"], [])
        self.assertEqual(result["commandMapForms"], {
            "registerCommands-inline-pairs": 3,
            "registerCommands-local-map": 77,
            "unregisterCommands-inline-pairs": 2,
            "unregisterCommands-local-map": 77,
        })
        baseline = result["baseline"]
        self.assertEqual(baseline["count"], 662)
        self.assertEqual(len(baseline["registeredNew"]), 36)
        self.assertEqual(len(baseline["registeredMissing"]), 12)
        self.assertEqual(len(baseline["exactSendNew"]), 27)
        self.assertEqual(baseline["unionMissing"], [])
        self.assertEqual(baseline["registeredBaselineCount"], 650)
        self.assertTrue(baseline["baselineCoveredWithoutWrappers"])
        self.assertEqual(len(baseline["directSendOnlyBaseline"]), 12)
        for name in baseline["registeredMissing"]:
            self.assertIn(name, result["sendNames"]["send"])
        self.assertIn("SHARED_PROGRESS_PREFERENCES_GET_V2", result["registered"])
        self.assertTrue(result["dynamicSends"])


if __name__ == "__main__":
    unittest.main()
