#!/usr/bin/env python3
"""Desktop folder picker for the Habbo client update pipeline."""

from __future__ import annotations

import os
import pathlib
import queue
import sys
import threading
import tkinter as tk
from tkinter import filedialog, messagebox, ttk

from update_client import (
    RESULTS_ROOT,
    STUDIO_ROOT,
    ClientInput,
    UpdateError,
    load_client,
    read_json,
    run_update,
    write_json,
)


STATE_PATH = RESULTS_ROOT / "ui-state.json"


def previous_client(
    state_path: pathlib.Path = STATE_PATH,
    studio: pathlib.Path = STUDIO_ROOT,
) -> tuple[str, pathlib.Path]:
    """Return the last successful UI client, or Studio for the first run."""
    if not state_path.is_file():
        return "001", studio.resolve()
    state = read_json(state_path)
    version = state.get("lastVersion")
    source = state.get("lastSource")
    if isinstance(version, bool) or not isinstance(version, int) or not 1 <= version <= 999:
        raise UpdateError(f"invalid lastVersion in {state_path}")
    if not isinstance(source, str) or not source:
        raise UpdateError(f"invalid lastSource in {state_path}")
    return f"{version:03d}", pathlib.Path(source)


def following_version(version: str) -> str:
    number = int(version) + 1
    if number > 999:
        raise UpdateError("the three-digit UI version sequence is exhausted")
    return f"{number:03d}"


def record_success(
    state_path: pathlib.Path,
    client: ClientInput,
    result: dict[str, object],
) -> None:
    """Advance the UI baseline only after a completely passing comparison."""
    if result.get("status") != "pass":
        raise UpdateError("cannot record a failed update as the new baseline")
    write_json(state_path, {
        "lastVersion": int(client.version),
        "lastSource": str(client.source),
        "lastReport": str(result.get("reportDir", "")),
    })


def execute_selection(
    previous: ClientInput,
    candidate_source: pathlib.Path,
    new_version: str,
    results_root: pathlib.Path,
) -> tuple[dict[str, object], ClientInput]:
    """Reload both selections and reject comparing a client with itself."""
    old = load_client(previous.version, previous.source)
    new = load_client(new_version, candidate_source)
    if old.root == new.root:
        raise UpdateError("the new client resolves to the same folder as the previous client")
    return run_update(old, new, results_root), new


class UpdateWindow:
    def __init__(
        self,
        root: tk.Tk,
        previous: ClientInput,
        new_version: str,
        *,
        state_path: pathlib.Path = STATE_PATH,
        results_root: pathlib.Path = RESULTS_ROOT,
    ):
        self.root = root
        self.previous = previous
        self.new_version = new_version
        self.state_path = state_path
        self.results_root = results_root
        self.candidate: ClientInput | None = None
        self.running = False
        self.exit_code = 0
        self.open_report_path: pathlib.Path | None = None
        self.events: queue.Queue[tuple[str, object]] = queue.Queue()

        root.title("Habbo Client Update")
        root.geometry("850x360")
        root.minsize(700, 320)
        frame = ttk.Frame(root, padding=18)
        frame.pack(fill="both", expand=True)
        frame.columnconfigure(1, weight=1)

        ttk.Label(frame, text="Compare a new Habbo client", font=("Segoe UI", 14, "bold")).grid(
            row=0, column=0, columnspan=3, sticky="w", pady=(0, 18)
        )
        ttk.Label(frame, text="Previous client:").grid(row=1, column=0, sticky="nw", pady=5)
        self.previous_var = tk.StringVar()
        ttk.Label(frame, textvariable=self.previous_var, wraplength=650).grid(
            row=1, column=1, columnspan=2, sticky="nw", pady=5
        )
        ttk.Label(frame, text="New client folder:").grid(row=2, column=0, sticky="w", pady=5)
        self.selection_var = tk.StringVar(value="Click Browse and select the folder containing runtime.pack")
        ttk.Entry(frame, textvariable=self.selection_var, state="readonly").grid(
            row=3, column=0, columnspan=2, sticky="ew", padx=(0, 8), pady=5
        )
        self.browse_button = ttk.Button(frame, text="Browse...", command=self.browse)
        self.browse_button.grid(row=3, column=2, sticky="ew", pady=5)

        buttons = ttk.Frame(frame)
        buttons.grid(row=4, column=0, columnspan=3, sticky="ew", pady=(18, 8))
        self.run_button = ttk.Button(buttons, text="Run update", command=self.start_update, state="disabled")
        self.run_button.pack(side="left")
        self.open_button = ttk.Button(buttons, text="Open report", command=self.open_report, state="disabled")
        self.open_button.pack(side="left", padx=8)
        self.close_button = ttk.Button(buttons, text="Close", command=self.close)
        self.close_button.pack(side="right")

        self.progress = ttk.Progressbar(frame, mode="indeterminate")
        self.progress.grid(row=5, column=0, columnspan=3, sticky="ew", pady=8)
        self.status_var = tk.StringVar()
        ttk.Label(frame, textvariable=self.status_var, wraplength=790).grid(
            row=6, column=0, columnspan=3, sticky="nw", pady=8
        )
        root.protocol("WM_DELETE_WINDOW", self.close)
        self.refresh_labels()
        self.status_var.set("Select the new client folder to begin. No numbered folder is needed.")

    def refresh_labels(self) -> None:
        self.previous_var.set(f"{self.previous.version} — {self.previous.source}")
        self.run_button.config(text=f"Run update ({self.previous.version} → {self.new_version})")

    def browse(self) -> None:
        selected = filedialog.askdirectory(
            parent=self.root,
            title="Select the new Habbo client folder",
            initialdir=str(self.previous.source),
        )
        if not selected:
            return
        try:
            candidate = load_client(self.new_version, pathlib.Path(selected))
            if candidate.root == self.previous.root:
                raise UpdateError("select a different folder from the previous client")
        except Exception as exc:
            messagebox.showerror("Invalid client folder", str(exc), parent=self.root)
            return
        self.candidate = candidate
        self.selection_var.set(str(candidate.source))
        self.run_button.state(["!disabled"])
        self.status_var.set(f"Ready to compare {self.previous.version} → {self.new_version}.")

    def start_update(self) -> None:
        if self.candidate is None or self.running:
            return
        candidate = self.candidate
        self.running = True
        self.browse_button.state(["disabled"])
        self.run_button.state(["disabled"])
        self.close_button.state(["disabled"])
        self.open_button.state(["disabled"])
        self.progress.start(12)
        self.status_var.set("Running decryption and validation... Please keep this window open.")
        threading.Thread(target=self._worker, args=(candidate,), daemon=True).start()
        self.root.after(100, self._poll_events)

    def _worker(self, candidate: ClientInput) -> None:
        try:
            result, new = execute_selection(
                self.previous, candidate.source, self.new_version, self.results_root
            )
            self.events.put(("done", (result, new)))
        except Exception as exc:
            self.events.put(("error", exc))

    def _poll_events(self) -> None:
        try:
            while True:
                kind, payload = self.events.get_nowait()
                if kind == "done" and isinstance(payload, tuple):
                    result, new = payload
                    self._finish_done(result, new)
                elif kind == "error" and isinstance(payload, Exception):
                    self._finish_error(payload)
        except queue.Empty:
            pass
        if self.running:
            self.root.after(100, self._poll_events)

    def _reset_running(self) -> None:
        self.running = False
        self.progress.stop()
        self.browse_button.state(["!disabled"])
        self.close_button.state(["!disabled"])
        if self.candidate is not None:
            self.run_button.state(["!disabled"])

    def _finish_done(self, result: dict[str, object], new: ClientInput) -> None:
        self._reset_running()
        report_dir = pathlib.Path(str(result.get("reportDir", "")))
        self.open_report_path = report_dir / "UPDATE-REPORT.md"
        if self.open_report_path.is_file():
            self.open_button.state(["!disabled"])
        if result.get("status") != "pass":
            self.exit_code = 1
            self.status_var.set(f"Update FAIL. Report: {self.open_report_path}")
            messagebox.showwarning(
                "Update failed", f"Validation failed. Open the report for details:\n{self.open_report_path}",
                parent=self.root,
            )
            return
        try:
            record_success(self.state_path, new, result)
            next_version = following_version(new.version)
        except Exception as exc:
            self._finish_error(exc)
            return
        self.exit_code = 0
        self.previous = new
        self.new_version = next_version
        self.candidate = None
        self.selection_var.set("Click Browse to select another new client")
        self.run_button.state(["disabled"])
        self.refresh_labels()
        self.status_var.set(
            f"PASS. Baseline saved as {new.version}. Next comparison will be {new.version} → {next_version}. "
            f"Report: {self.open_report_path}"
        )
        messagebox.showinfo(
            "Update complete",
            f"PASS — the new baseline was saved.\n\nReport:\n{self.open_report_path}",
            parent=self.root,
        )

    def _finish_error(self, exc: Exception) -> None:
        self._reset_running()
        self.exit_code = 2
        self.status_var.set(f"Error: {exc}")
        messagebox.showerror("Update error", str(exc), parent=self.root)

    def open_report(self) -> None:
        if self.open_report_path is None:
            return
        try:
            os.startfile(str(self.open_report_path))  # type: ignore[attr-defined]
        except OSError as exc:
            messagebox.showerror("Could not open report", str(exc), parent=self.root)

    def close(self) -> None:
        if self.running:
            messagebox.showinfo("Update running", "Please wait for the update to finish.", parent=self.root)
            return
        self.root.destroy()


def main() -> int:
    try:
        version, source = previous_client()
        previous = load_client(version, source)
        new_version = following_version(version)
    except Exception as exc:
        print(f"Update UI input error: {exc}", file=sys.stderr)
        try:
            root = tk.Tk()
            root.withdraw()
            messagebox.showerror("Update UI input error", str(exc))
            root.destroy()
        except tk.TclError:
            pass
        return 2
    try:
        root = tk.Tk()
    except tk.TclError as exc:
        print(f"Could not open the update UI: {exc}", file=sys.stderr)
        return 2
    app = UpdateWindow(root, previous, new_version)
    root.mainloop()
    return app.exit_code


if __name__ == "__main__":
    raise SystemExit(main())
