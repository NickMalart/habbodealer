#!/usr/bin/env python3
"""Read-only semantic inventory for the decoded HLSI AST."""

from __future__ import annotations

import collections
import json
import pathlib
import sys
from typing import Any, Iterator

from audit_hlsi import ASTDecoder, HLSI, Script, Handler, parse_hlsi, SCRIPT_BIN


def walk(value: Any) -> Iterator[dict[str, Any]]:
    if isinstance(value, dict):
        yield value
        for child in value.values():
            yield from walk(child)
    elif isinstance(value, (list, tuple)):
        for child in value:
            yield from walk(child)


def text(value: Any) -> str | None:
    if isinstance(value, dict):
        candidate = value.get("value")
        return candidate if isinstance(candidate, str) else None
    return value if isinstance(value, str) else None


def handler_trees(image: HLSI) -> Iterator[tuple[Script, Handler, Any, ASTDecoder]]:
    code_section = next(section for section in image.sections if section.name == "CODE")
    decoder = ASTDecoder(
        image.data,
        code_section.data_start,
        image.strings,
        image.numbers,
        image.number_bits,
        image.node_count,
        build=True,
    )
    for script in image.scripts:
        for handler in script.handlers:
            tree = decoder.decode_handler(handler)
            yield script, handler, tree, decoder
            handler.statements = []
    if decoder.decoded_nodes != image.node_count:
        raise ValueError("AST node count changed during iteration")


def main() -> int:
    image = parse_hlsi(SCRIPT_BIN.read_bytes(), decode=False)
    calls: collections.Counter[str] = collections.Counter()
    examples: dict[str, list[dict[str, Any]]] = collections.defaultdict(list)
    uppercase: collections.Counter[tuple[str, str]] = collections.Counter()
    for script, handler, tree, _decoder in handler_trees(image):
        location = f"{image.strings[script.cast_index]}/{image.strings[script.name_index]}/{handler.name}"
        for node in walk(tree):
            if node.get("kind") != "call":
                continue
            name = text(node.get("name")) or "<dynamic>"
            calls[name] += 1
            args = node.get("values")
            strings = sorted({text(child) for child in walk(args) if text(child)})
            if len(examples[name]) < 3:
                examples[name].append({"location": location, "strings": strings})
            for value in strings:
                if len(value) >= 2 and value.upper() == value and any(c.isalpha() for c in value):
                    uppercase[(name, value)] += 1
    print("CALL NAMES", len(calls), "TOTAL", sum(calls.values()))
    for name, count in calls.most_common():
        if any(term in name.lower() for term in ("send", "register", "message", "command", "connect")):
            print(f"\n{name} ({count})")
            for example in examples[name]:
                print(json.dumps(example, ensure_ascii=False))
    print("\nUPPERCASE ARGUMENTS BY CALL")
    for (name, value), count in sorted(uppercase.items()):
        if any(term in name.lower() for term in ("send", "register", "message", "command", "connect")):
            print(count, name, value)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
