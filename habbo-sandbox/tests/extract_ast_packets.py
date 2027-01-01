#!/usr/bin/env python3
"""Extract statically visible packet names from decoded HLSI send calls."""

from __future__ import annotations

import argparse
import collections
import json
import pathlib
import re
from typing import Any

from audit_hlsi import SCRIPT_BIN, parse_hlsi
from inspect_ast import handler_trees, text, walk


def first_argument(node: dict[str, Any]) -> Any:
    values = node.get("values")
    if isinstance(values, list) and values:
        return values[0]
    return None


def argument_text(value: Any) -> str | None:
    return text(value)


def baseline_names(path: pathlib.Path) -> set[str]:
    text_ = path.read_text(encoding="utf-8")
    part = text_.split("\n## Part 2:", 1)[0]
    return set(re.findall(r"^\| `([A-Z][A-Z0-9_]+)` \|", part, re.MULTILINE))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=pathlib.Path, default=SCRIPT_BIN)
    parser.add_argument("--baseline", type=pathlib.Path)
    parser.add_argument("--output", type=pathlib.Path)
    args = parser.parse_args()
    image = parse_hlsi(args.input.read_bytes(), decode=False)
    by_method: dict[str, set[str]] = collections.defaultdict(set)
    locations: dict[tuple[str, str], list[str]] = collections.defaultdict(list)
    dynamic: dict[str, list[str]] = collections.defaultdict(list)
    totals: collections.Counter[str] = collections.Counter()
    for script, handler, tree, _decoder in handler_trees(image):
        location = f"{image.strings[script.cast_index]}/{image.strings[script.name_index]}/{handler.name}"
        for node in walk(tree):
            kind = node.get("kind")
            name = text(node.get("name"))
            if kind not in {"call", "named_chain"} or not name:
                continue
            if not name.lower().startswith("send"):
                continue
            totals[name] += 1
            value = argument_text(first_argument(node))
            if value is None:
                if len(dynamic[name]) < 5:
                    dynamic[name].append(location)
                continue
            by_method[name].add(value)
            key = (name, value)
            if len(locations[key]) < 3:
                locations[key].append(location)
    result: dict[str, Any] = {
        "sendCallCounts": dict(sorted(totals.items())),
        "uniqueArgumentsByMethod": {name: len(values) for name, values in sorted(by_method.items())},
        "dynamicCalls": dynamic,
        "arguments": {
            name: [
                {"value": value, "locations": locations[(name, value)]}
                for value in sorted(values)
            ]
            for name, values in sorted(by_method.items())
        },
    }
    if args.baseline:
        baseline = baseline_names(args.baseline)
        exact_send = by_method.get("send", set())
        all_send = set().union(*by_method.values()) if by_method else set()
        result["baseline"] = {
            "count": len(baseline),
            "exactSendCount": len(exact_send),
            "exactSendNew": sorted(exact_send - baseline),
            "exactSendMissing": sorted(baseline - exact_send),
            "allSendMethodsCount": len(all_send),
            "allSendMethodsNew": sorted(all_send - baseline),
            "allSendMethodsMissing": sorted(baseline - all_send),
        }
    rendered = json.dumps(result, indent=2, ensure_ascii=False, sort_keys=True)
    if args.output:
        args.output.write_text(rendered + "\n", encoding="utf-8")
    print(rendered)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
