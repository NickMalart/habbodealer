#!/usr/bin/env python3
"""Tests for UI client selection history and execution guards."""

from __future__ import annotations

import pathlib
import tempfile
import unittest
from dataclasses import replace
from unittest import mock

from update_client import ClientInput, UpdateError
from update_client_ui import (
    execute_selection,
    following_version,
    previous_client,
    record_success,
)


def client(version: str, root: pathlib.Path) -> ClientInput:
    return ClientInput(
        version=version,
        source=root,
        root=root,
        exe=root / "habbo_client.exe",
        pack=root / "runtime.pack",
        cast_dir=root / "client-data" / "casts",
        index=root / "client-data" / "cast-index.json",
        movie=root / "client-data" / "movie.json",
        key36_offset=0x1000,
    )


class UpdateClientUITests(unittest.TestCase):
    def test_first_run_defaults_to_studio(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            studio = root / "Studio"
            version, source = previous_client(root / "missing-state.json", studio)
            self.assertEqual(version, "001")
            self.assertEqual(source, studio.resolve())
            self.assertEqual(following_version(version), "002")

    def test_success_advances_previous_client_and_version(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            state = root / "state.json"
            selected = client("002", root / "new-client")
            record_success(state, selected, {"status": "pass", "reportDir": "report"})
            version, source = previous_client(state, root / "Studio")
            self.assertEqual(version, "002")
            self.assertEqual(source, selected.source)
            self.assertEqual(following_version(version), "003")

    def test_failed_run_does_not_advance_baseline(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            state = pathlib.Path(temporary) / "state.json"
            with self.assertRaises(UpdateError):
                record_success(state, client("002", state.parent), {"status": "fail"})
            self.assertFalse(state.exists())

    def test_execution_rejects_same_resolved_client(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            old = client("001", root / "client")
            new = replace(old, version="002")
            with mock.patch("update_client_ui.load_client", side_effect=[old, new]), \
                    mock.patch("update_client_ui.run_update") as run:
                with self.assertRaisesRegex(UpdateError, "same folder"):
                    execute_selection(old, new.source, "002", root / "results")
                run.assert_not_called()

    def test_execution_returns_report_and_new_client(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            old = client("001", root / "old")
            new = client("002", root / "new")
            expected = {"status": "pass", "reportDir": "report"}
            with mock.patch("update_client_ui.load_client", side_effect=[old, new]), \
                    mock.patch("update_client_ui.run_update", return_value=expected) as run:
                result, selected = execute_selection(old, new.source, "002", root / "results")
            self.assertEqual(result, expected)
            self.assertEqual(selected, new)
            run.assert_called_once()


if __name__ == "__main__":
    unittest.main()
