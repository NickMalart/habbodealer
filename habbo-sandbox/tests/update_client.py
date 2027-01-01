#!/usr/bin/env python3
"""Audit two numbered Habbo client versions and report runtime/protocol changes."""

from __future__ import annotations

import argparse
import hashlib
import json
import pathlib
import re
import shutil
import subprocess
import sys
from dataclasses import dataclass
from typing import Any

from decrypt_runtime_pack import KEY36_HMAC_KEY_OFF


ROOT = pathlib.Path(__file__).resolve().parents[1]
TESTS_DIR = ROOT / "tests"
VERSIONS_ROOT = ROOT / "client-versions"
STUDIO_ROOT = ROOT / "clients" / "Studio"
RESULTS_ROOT = ROOT / "results" / "client-updates"
VERSION_PATTERN = re.compile(r"[0-9]{3}")


class UpdateError(RuntimeError):
    """A client input or update orchestration error."""


class StepError(UpdateError):
    def __init__(self, step: str, log_path: pathlib.Path, detail: str):
        self.step = step
        self.log_path = log_path
        self.detail = detail
        super().__init__(f"{step} failed; see {log_path}: {detail}")


@dataclass(frozen=True)
class ClientInput:
    version: str
    source: pathlib.Path
    root: pathlib.Path
    exe: pathlib.Path
    pack: pathlib.Path
    cast_dir: pathlib.Path
    index: pathlib.Path
    movie: pathlib.Path
    key36_offset: int


def read_json(path: pathlib.Path) -> dict[str, Any]:
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise UpdateError(f"expected a JSON object in {path}")
    return value


def write_json(path: pathlib.Path, value: Any) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, indent=2, ensure_ascii=False, sort_keys=True) + "\n", encoding="utf-8")


def sha256(path: pathlib.Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def has_client_layout(path: pathlib.Path) -> bool:
    return (path / "runtime.pack").is_file() and (path / "client-data").is_dir()


def find_client_root(source: pathlib.Path) -> pathlib.Path:
    """Accept either client contents directly or one nested client folder."""
    if has_client_layout(source):
        return source
    candidates = sorted(
        child for child in source.iterdir()
        if child.is_dir() and has_client_layout(child)
    )
    if len(candidates) == 1:
        return candidates[0]
    raise UpdateError(
        f"{source} must contain runtime.pack and client-data directly, or inside one nested client folder"
    )


def config_offset(value: Any) -> int:
    if isinstance(value, bool):
        raise UpdateError("client.json key36Offset must be an integer or hex string")
    try:
        offset = int(value, 0) if isinstance(value, str) else int(value)
    except (TypeError, ValueError) as exc:
        raise UpdateError("client.json key36Offset must be an integer or hex string") from exc
    if offset < 0:
        raise UpdateError("client.json key36Offset cannot be negative")
    return offset


def load_client(version: str, source: pathlib.Path) -> ClientInput:
    if not VERSION_PATTERN.fullmatch(version):
        raise UpdateError(f"invalid version {version!r}; use exactly three digits, for example 002")
    source = source.resolve()
    if not source.is_dir():
        raise UpdateError(f"client folder does not exist: {source}")
    root = find_client_root(source)
    config_path = source / "client.json"
    if not config_path.is_file() and root != source:
        config_path = root / "client.json"
    config = read_json(config_path) if config_path.is_file() else {}

    configured_exe = config.get("executable")
    exe_names = [configured_exe] if configured_exe else ["habbo_client_dev.exe", "habbo_client.exe"]
    exe: pathlib.Path | None = None
    for name in exe_names:
        if not isinstance(name, str) or not name:
            raise UpdateError("client.json executable must be a relative file name")
        candidate = (root / name).resolve()
        if not candidate.is_relative_to(root):
            raise UpdateError("client.json executable must stay inside the client folder")
        if candidate.is_file():
            exe = candidate
            break
    if exe is None:
        raise UpdateError(f"no client EXE found in {root}; tried {exe_names}")

    pack = root / "runtime.pack"
    cast_dir = root / "client-data" / "casts"
    index = root / "client-data" / "cast-index.json"
    movie = root / "client-data" / "movie.json"
    for required in (pack, index, movie):
        if not required.is_file():
            raise UpdateError(f"required client file is missing: {required}")
    if not cast_dir.is_dir() or not any(cast_dir.glob("*.hcb")):
        raise UpdateError(f"no HCB cast packages found in {cast_dir}")
    offset = config_offset(config.get("key36Offset", KEY36_HMAC_KEY_OFF))
    return ClientInput(version, source, root, exe, pack, cast_dir, index, movie, offset)


def numbered_versions(versions_root: pathlib.Path) -> list[str]:
    if not versions_root.is_dir():
        return []
    return sorted(
        path.name for path in versions_root.iterdir()
        if path.is_dir() and VERSION_PATTERN.fullmatch(path.name)
    )


def version_source(version: str, versions_root: pathlib.Path, studio: pathlib.Path) -> pathlib.Path:
    candidate = versions_root / version
    if candidate.exists():
        return candidate
    if version == "001":
        return studio
    raise UpdateError(f"version folder does not exist: {candidate}")


def select_versions(
    requested: list[str], versions_root: pathlib.Path, studio: pathlib.Path
) -> tuple[str, str]:
    """Select explicit old/new versions, or the latest folder and its predecessor."""
    if len(requested) == 2:
        old, new = requested
    elif len(requested) == 1:
        new = requested[0]
        earlier = [value for value in numbered_versions(versions_root) if value < new]
        old = earlier[-1] if earlier else "001"
    elif not requested:
        versions = numbered_versions(versions_root)
        if not versions:
            raise UpdateError(f"no numbered client folders found in {versions_root}")
        new = versions[-1]
        earlier = [value for value in versions if value < new]
        old = earlier[-1] if earlier else "001"
    else:
        raise UpdateError("usage: update_client.py [NEW_VERSION] or [OLD_VERSION NEW_VERSION]")
    if not VERSION_PATTERN.fullmatch(old) or not VERSION_PATTERN.fullmatch(new):
        raise UpdateError("versions must use exactly three digits, for example 002 and 003")
    if old == new:
        raise UpdateError("old and new versions must be different")
    if old > new:
        raise UpdateError("old version must be lower than new version")
    return old, new


def run_step(step: str, command: list[Any], log_path: pathlib.Path) -> str:
    argv = [str(value) for value in command]
    completed = subprocess.run(
        argv,
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        check=False,
    )
    log = "$ " + subprocess.list2cmdline(argv) + "\n\n" + completed.stdout + completed.stderr
    log_path.parent.mkdir(parents=True, exist_ok=True)
    log_path.write_text(log, encoding="utf-8")
    if completed.returncode:
        detail = (completed.stderr or completed.stdout).strip()[-1500:]
        raise StepError(step, log_path, detail or f"exit code {completed.returncode}")
    return completed.stdout


def validate_pipeline(output: pathlib.Path) -> dict[str, Any]:
    hlsi = read_json(output / "hlsi-summary.json")
    roundtrip = read_json(output / "hlsi-roundtrip.json")
    casts = read_json(output / "cast-bundle-inventory.json")
    protocol = read_json(output / "protocol.json")
    issues: list[str] = []
    warnings: list[str] = []

    if not hlsi.get("checksumValid"):
        issues.append("HLSI checksum is invalid")
    if hlsi.get("declaredNodes") != hlsi.get("decodedNodes"):
        issues.append("HLSI declared/decoded node counts differ")
    if hlsi.get("codeBytes") != hlsi.get("codeCovered"):
        issues.append("HLSI CODE bytes are not fully covered by handlers")
    if roundtrip.get("roundTrip") != 1:
        issues.append("HLSI byte-for-byte round trip did not pass")
    if roundtrip.get("handlers") != hlsi.get("handlers") or roundtrip.get("nodes") != hlsi.get("decodedNodes"):
        issues.append("HLSI round-trip counts differ from the audit")

    if casts.get("failureCount"):
        issues.append(f"cast decoding failures: {casts.get('failures')}")
    for key in ("indexCountMismatches", "indexHashMismatches", "indexLengthMismatches", "missingIndexedBundles"):
        if casts.get(key):
            issues.append(f"cast validation {key}: {casts[key]}")
    if not casts.get("indexMemberTotalsMatch"):
        issues.append("cast member totals do not match cast-index.json")
    for key in ("unindexedBundles", "movieReferencedButUnindexed"):
        unexpected = [value for value in casts.get(key, []) if value != "casts/startup.hcb"]
        if unexpected:
            warnings.append(f"cast validation {key}: {unexpected}")
    if protocol.get("dynamicRegistrations"):
        warnings.append(f"dynamic command registrations remain: {len(protocol['dynamicRegistrations'])}")
    if protocol.get("dynamicSends"):
        warnings.append(f"send-like methods with dynamic arguments remain: {len(protocol['dynamicSends'])}")
    return {"status": "fail" if issues else "pass", "issues": issues, "warnings": warnings}


def run_pipeline(client: ClientInput, output: pathlib.Path) -> dict[str, Any]:
    output.mkdir(parents=True, exist_ok=True)
    logs = output / "logs"
    unpacked = output / "unpacked-runtime"
    scripts = unpacked / "scripts.bin"
    python = sys.executable
    offset = hex(client.key36_offset)
    steps: list[tuple[str, list[Any]]] = [
        ("decrypt", [python, TESTS_DIR / "decrypt_runtime_pack.py", "--exe", client.exe,
                     "--pack", client.pack, "--output-dir", unpacked, "--key36-offset", offset]),
        ("hlsi-audit", [python, TESTS_DIR / "audit_hlsi.py", "--input", scripts,
                        "--output", output / "hlsi-summary.json"]),
        ("hlsi-roundtrip", [python, TESTS_DIR / "hlsi_roundtrip.py", "--input", scripts]),
        ("cast-inventory", [python, TESTS_DIR / "unpack_cast_bundles.py", "--exe", client.exe,
                            "--key36-offset", offset, "--cast-dir", client.cast_dir,
                            "--index", client.index, "--movie", client.movie,
                            "--output", output / "cast-bundle-inventory.json"]),
        ("protocol-inventory", [python, TESTS_DIR / "extract_protocol.py", "--input", scripts,
                                "--output", output / "protocol.json"]),
    ]
    try:
        for step, command in steps:
            print(f"[{client.version}] {step}...", flush=True)
            stdout = run_step(step, command, logs / f"{step}.log")
            if step == "hlsi-roundtrip":
                try:
                    result = json.loads(stdout)
                except json.JSONDecodeError as exc:
                    raise StepError(step, logs / f"{step}.log", "output was not valid JSON") from exc
                write_json(output / "hlsi-roundtrip.json", result)
    except StepError as exc:
        write_json(output / "run.json", {
            "version": client.version, "status": "fail", "step": exc.step,
            "error": exc.detail, "log": str(exc.log_path),
        })
        raise

    validation = validate_pipeline(output)
    manifest = {
        "version": client.version,
        "source": str(client.source),
        "root": str(client.root),
        "executable": client.exe.name,
        "executableSha256": sha256(client.exe),
        "packSha256": sha256(client.pack),
        "key36Offset": hex(client.key36_offset),
        "validation": validation,
    }
    write_json(output / "manifest.json", manifest)
    write_json(output / "run.json", {"version": client.version, **validation})
    print(f"[{client.version}] validation {validation['status'].upper()}", flush=True)
    return validation


HLSI_METRICS = (
    "bytes", "version", "flags", "checksum", "sourceHash", "declaredNodes",
    "decodedNodes", "strings", "numbers", "scripts", "casts", "handlers",
    "codeBytes", "codeCovered",
)
CAST_METRICS = (
    "bundleCount", "failureCount", "indexedCount", "totalSealedBytes",
    "totalPayloadBytes", "totalAssets", "memberTotals", "assetKinds",
)


def metric_changes(old: dict[str, Any], new: dict[str, Any], fields: tuple[str, ...]) -> list[dict[str, Any]]:
    return [
        {"metric": field, "old": old.get(field), "new": new.get(field)}
        for field in fields if old.get(field) != new.get(field)
    ]


def all_send_names(protocol: dict[str, Any]) -> set[str]:
    values = protocol.get("sendNames", {})
    return {name for names in values.values() for name in names}


def registration_ids(protocol: dict[str, Any], name: str) -> list[int | None]:
    entries = protocol.get("registered", {}).get(name, [])
    values = {entry.get("id") for entry in entries}
    return sorted(values, key=lambda value: (value is not None, value if value is not None else -1))


def compare_results(
    old_dir: pathlib.Path,
    new_dir: pathlib.Path,
    old_version: str,
    new_version: str,
) -> dict[str, Any]:
    old_hlsi = read_json(old_dir / "hlsi-summary.json")
    new_hlsi = read_json(new_dir / "hlsi-summary.json")
    old_casts = read_json(old_dir / "cast-bundle-inventory.json")
    new_casts = read_json(new_dir / "cast-bundle-inventory.json")
    old_protocol = read_json(old_dir / "protocol.json")
    new_protocol = read_json(new_dir / "protocol.json")

    old_bundles = {result["file"]: result for result in old_casts.get("results", [])}
    new_bundles = {result["file"]: result for result in new_casts.get("results", [])}
    changed_bundles = []
    for name in sorted(old_bundles.keys() & new_bundles.keys()):
        old = old_bundles[name]
        new = new_bundles[name]
        if old.get("sealedSha256") != new.get("sealedSha256"):
            changed_bundles.append({
                "file": name,
                "old": {key: old.get(key) for key in (
                    "sealedSha256", "assetCount", "payloadBytes", "memberCounts",
                )},
                "new": {key: new.get(key) for key in (
                    "sealedSha256", "assetCount", "payloadBytes", "memberCounts",
                )},
            })

    old_registered = set(old_protocol.get("registered", {}))
    new_registered = set(new_protocol.get("registered", {}))
    old_exact = set(old_protocol.get("sendNames", {}).get("send", []))
    new_exact = set(new_protocol.get("sendNames", {}).get("send", []))
    old_all_send = all_send_names(old_protocol)
    new_all_send = all_send_names(new_protocol)
    id_changes = []
    for name in sorted(old_registered & new_registered):
        old_ids = registration_ids(old_protocol, name)
        new_ids = registration_ids(new_protocol, name)
        if old_ids != new_ids:
            id_changes.append({"name": name, "oldIds": old_ids, "newIds": new_ids})
    old_dynamic = set(old_protocol.get("dynamicSends", {}))
    new_dynamic = set(new_protocol.get("dynamicSends", {}))
    return {
        "oldVersion": old_version,
        "newVersion": new_version,
        "hlsi": {"metricChanges": metric_changes(old_hlsi, new_hlsi, HLSI_METRICS)},
        "casts": {
            "metricChanges": metric_changes(old_casts, new_casts, CAST_METRICS),
            "addedBundles": sorted(new_bundles.keys() - old_bundles.keys()),
            "removedBundles": sorted(old_bundles.keys() - new_bundles.keys()),
            "changedBundles": changed_bundles,
        },
        "protocol": {
            "counts": {
                "old": {
                    "registered": len(old_registered), "exactSend": len(old_exact),
                    "allSend": len(old_all_send), "dynamicSendMethods": len(old_dynamic),
                },
                "new": {
                    "registered": len(new_registered), "exactSend": len(new_exact),
                    "allSend": len(new_all_send), "dynamicSendMethods": len(new_dynamic),
                },
            },
            "registeredAdded": sorted(new_registered - old_registered),
            "registeredRemoved": sorted(old_registered - new_registered),
            "exactSendAdded": sorted(new_exact - old_exact),
            "exactSendRemoved": sorted(old_exact - new_exact),
            "allSendAdded": sorted(new_all_send - old_all_send),
            "allSendRemoved": sorted(old_all_send - new_all_send),
            "registrationIdChanges": id_changes,
            "dynamicSendMethodsAdded": sorted(new_dynamic - old_dynamic),
            "dynamicSendMethodsRemoved": sorted(old_dynamic - new_dynamic),
        },
    }


def display_value(value: Any) -> str:
    if isinstance(value, (dict, list)):
        return json.dumps(value, ensure_ascii=False, sort_keys=True)
    return "null" if value is None else str(value)


def add_metric_table(lines: list[str], title: str, changes: list[dict[str, Any]]) -> None:
    lines.extend([f"## {title}", ""])
    if not changes:
        lines.extend(["No tracked changes.", ""])
        return
    lines.extend(["| Metric | Old | New |", "| --- | --- | --- |"])
    for change in changes:
        lines.append(
            f"| {change['metric']} | {display_value(change['old'])} | {display_value(change['new'])} |"
        )
    lines.append("")


def add_names(lines: list[str], title: str, names: list[str]) -> None:
    lines.append(f"### {title} ({len(names)})")
    lines.append("")
    if not names:
        lines.append("None.")
    else:
        shown = names[:30]
        lines.append(", ".join(f"`{name}`" for name in shown))
        if len(names) > len(shown):
            lines.append(f"...and {len(names) - len(shown)} more in `comparison.json`.")
    lines.append("")


def render_markdown(
    comparison: dict[str, Any],
    old_validation: dict[str, Any],
    new_validation: dict[str, Any],
    status: str,
) -> str:
    old = comparison["oldVersion"]
    new = comparison["newVersion"]
    lines = [
        f"# Client update: {old} -> {new}", "",
        f"**Status: {status.upper()}**", "",
        "## Validation", "",
        f"- Old ({old}): **{old_validation['status'].upper()}**",
        f"- New ({new}): **{new_validation['status'].upper()}**", "",
    ]
    for label, validation in (("Old", old_validation), ("New", new_validation)):
        for issue in validation["issues"]:
            lines.append(f"- {label} issue: {issue}")
        for warning in validation["warnings"]:
            lines.append(f"- {label} warning: {warning}")
    lines.append("")
    add_metric_table(lines, "HLSI changes", comparison["hlsi"]["metricChanges"])
    add_metric_table(lines, "Cast package changes", comparison["casts"]["metricChanges"])
    casts = comparison["casts"]
    lines.extend([
        f"Added bundles: {len(casts['addedBundles'])}; removed: {len(casts['removedBundles'])}; "
        f"changed: {len(casts['changedBundles'])}.", "",
    ])
    protocol = comparison["protocol"]
    lines.extend([
        "## Protocol changes", "",
        "| Metric | Old | New |", "| --- | ---: | ---: |",
    ])
    for metric in ("registered", "exactSend", "allSend", "dynamicSendMethods"):
        lines.append(f"| {metric} | {protocol['counts']['old'][metric]} | {protocol['counts']['new'][metric]} |")
    lines.append("")
    add_names(lines, "Added registered names", protocol["registeredAdded"])
    add_names(lines, "Removed registered names", protocol["registeredRemoved"])
    add_names(lines, "Added exact send names", protocol["exactSendAdded"])
    add_names(lines, "Removed exact send names", protocol["exactSendRemoved"])
    changes = protocol["registrationIdChanges"]
    lines.extend([f"### Registration ID changes ({len(changes)})", ""])
    if changes:
        lines.extend(["| Name | Old IDs | New IDs |", "| --- | --- | --- |"])
        for change in changes[:50]:
            lines.append(f"| {change['name']} | {change['oldIds']} | {change['newIds']} |")
        if len(changes) > 50:
            lines.append(f"...and {len(changes) - 50} more in `comparison.json`.")
    else:
        lines.append("None.")
    lines.extend([
        "",
        "> `allSend` includes send-like wrappers and is not a clean packet count. "
        "Registration IDs can be connection/context-dependent; review changes before updating G-Earth or extensions.",
        "",
        "Full details: `comparison.json`. Step output: `old/logs/` and `new/logs/`.",
        "",
    ])
    return "\n".join(lines)


def run_update(old: ClientInput, new: ClientInput, results_root: pathlib.Path) -> dict[str, Any]:
    results_root.mkdir(parents=True, exist_ok=True)
    report_dir = results_root / f"{old.version}-to-{new.version}"
    if report_dir.is_symlink():
        raise UpdateError(f"refusing to replace symlinked report directory: {report_dir}")
    if report_dir.exists():
        if not report_dir.is_dir() or report_dir.resolve().parent != results_root.resolve():
            raise UpdateError(f"unsafe report directory: {report_dir}")
        shutil.rmtree(report_dir)
    report_dir.mkdir(parents=True)
    old_dir = report_dir / "old"
    new_dir = report_dir / "new"
    try:
        old_validation = run_pipeline(old, old_dir)
        new_validation = run_pipeline(new, new_dir)
    except StepError as exc:
        result = {
            "status": "fail", "oldVersion": old.version, "newVersion": new.version,
            "step": exc.step, "error": exc.detail, "log": str(exc.log_path),
            "reportDir": str(report_dir),
        }
        write_json(report_dir / "run.json", result)
        report_dir.joinpath("UPDATE-REPORT.md").write_text(
            f"# Client update: {old.version} -> {new.version}\n\n"
            f"**Status: FAIL**\n\nStep `{exc.step}` failed:\n\n```text\n{exc.detail}\n```\n\n"
            f"See `{exc.log_path}`.\n\n"
            "If decryption failed on a new client, its keyring offset or pack format may have changed. "
            "See `client-versions/README.md` for the optional `client.json` offset override.\n",
            encoding="utf-8",
        )
        print(f"Update failed; report: {report_dir / 'UPDATE-REPORT.md'}", flush=True)
        return result

    comparison = compare_results(old_dir, new_dir, old.version, new.version)
    write_json(report_dir / "comparison.json", comparison)
    status = "pass" if old_validation["status"] == new_validation["status"] == "pass" else "fail"
    result = {
        "status": status,
        "oldVersion": old.version,
        "newVersion": new.version,
        "oldValidation": old_validation,
        "newValidation": new_validation,
        "reportDir": str(report_dir),
    }
    write_json(report_dir / "run.json", result)
    report_dir.joinpath("UPDATE-REPORT.md").write_text(
        render_markdown(comparison, old_validation, new_validation, status), encoding="utf-8"
    )
    print(f"Update {status.upper()}; report: {report_dir / 'UPDATE-REPORT.md'}", flush=True)
    return result


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description=__doc__,
        epilog="With no VERSION, the highest numbered folder is compared with its predecessor. "
               "Version 001 defaults to clients/Studio when client-versions/001 is absent.",
    )
    parser.add_argument("versions", nargs="*", metavar="VERSION", help="NEW_VERSION or OLD_VERSION NEW_VERSION")
    parser.add_argument("--versions-root", type=pathlib.Path, default=VERSIONS_ROOT)
    parser.add_argument("--studio", type=pathlib.Path, default=STUDIO_ROOT)
    parser.add_argument("--results-root", type=pathlib.Path, default=RESULTS_ROOT)
    args = parser.parse_args(argv)
    try:
        old_version, new_version = select_versions(args.versions, args.versions_root, args.studio)
        old = load_client(old_version, version_source(old_version, args.versions_root, args.studio))
        new = load_client(new_version, version_source(new_version, args.versions_root, args.studio))
        result = run_update(old, new, args.results_root)
    except (UpdateError, OSError, json.JSONDecodeError) as exc:
        print(f"Update input error: {exc}", file=sys.stderr)
        return 2
    return 0 if result["status"] == "pass" else 1


if __name__ == "__main__":
    raise SystemExit(main())
