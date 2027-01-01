#!/usr/bin/env python3
"""Recover outgoing command registrations and send sites from HLSI ASTs."""

from __future__ import annotations

import argparse
import collections
import json
import pathlib
from typing import Any

from audit_hlsi import SCRIPT_BIN, parse_hlsi
from extract_ast_packets import baseline_names, first_argument
from inspect_ast import handler_trees, text, walk


def local_index(value: Any) -> int | None:
    if isinstance(value, dict) and value.get("kind") == "local":
        index = value.get("index")
        return index if isinstance(index, int) else None
    return None


def integer_value(value: Any) -> int | None:
    if isinstance(value, dict) and value.get("kind") == "integer":
        index = value.get("value")
        return index if isinstance(index, int) else None
    return None


def call_name(node: dict[str, Any]) -> str | None:
    return text(node.get("name"))


def pair_entries(value: Any) -> list[tuple[Any, Any]]:
    if not isinstance(value, dict) or value.get("kind") != "pairs":
        return []
    values = value.get("values")
    if not isinstance(values, list):
        return []
    return [(pair[0], pair[1]) for pair in values if isinstance(pair, (list, tuple)) and len(pair) >= 2]


def assignment_parts(node: dict[str, Any]) -> tuple[Any, Any] | None:
    if node.get("kind") != "statement" or node.get("tag") != 1:
        return None
    values = node.get("values")
    if isinstance(values, list) and len(values) >= 2:
        return values[0], values[1]
    return None


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=pathlib.Path, default=SCRIPT_BIN)
    parser.add_argument("--baseline", type=pathlib.Path)
    parser.add_argument("--output", type=pathlib.Path, required=True)
    args = parser.parse_args()
    image = parse_hlsi(args.input.read_bytes(), decode=False)
    registered: dict[str, list[dict[str, Any]]] = collections.defaultdict(list)
    sends: dict[str, set[str]] = collections.defaultdict(set)
    dynamic_registrations: list[dict[str, Any]] = []
    dynamic_sends: dict[str, list[str]] = collections.defaultdict(list)
    resolved_sends: dict[str, int] = collections.Counter()
    unassociated_keys: dict[str, list[str]] = collections.defaultdict(list)
    command_map_forms: collections.Counter[str] = collections.Counter()
    for script, handler, tree, _decoder in handler_trees(image):
        location = f"{image.strings[script.cast_index]}/{image.strings[script.name_index]}#{script.index}/{handler.name}"
        nodes = list(walk(tree))
        command_maps: set[int] = set()
        unregister_maps: set[int] = set()
        inline_maps: list[dict[str, Any]] = []
        for node in nodes:
            name = call_name(node)
            if name not in {"registerCommands", "unregisterCommands"}:
                continue
            values = node.get("values")
            if not isinstance(values, list) or len(values) < 3:
                command_map_forms[f"{name}-missing-third-argument"] += 1
                continue
            map_value = values[2]
            map_index = local_index(map_value)
            if map_index is not None:
                command_map_forms[f"{name}-local-map"] += 1
                if name == "registerCommands":
                    command_maps.add(map_index)
                else:
                    unregister_maps.add(map_index)
            elif isinstance(map_value, dict) and map_value.get("kind") == "pairs":
                command_map_forms[f"{name}-inline-pairs"] += 1
                if name == "registerCommands":
                    inline_maps.append(map_value)
            else:
                command_map_forms[f"{name}-dynamic-map"] += 1
                if name == "registerCommands":
                    dynamic_registrations.append({"location": location, "call": name})
        constants: dict[int, set[str]] = collections.defaultdict(set)
        unknown_locals: set[int] = set()
        for node in nodes:
            parts = assignment_parts(node)
            if parts is None:
                continue
            target, value = parts
            index = local_index(target)
            if index is None:
                continue
            constant = text(value)
            if constant is None:
                unknown_locals.add(index)
            else:
                constants[index].add(constant)
        def record_registration(key_node: Any, value_node: Any, map_description: Any, source: str) -> None:
            key = text(key_node)
            if key is None:
                return
            value = integer_value(value_node)
            registered[key].append({
                "id": value,
                "location": location,
                "map": map_description,
                "source": source,
                "dynamicId": value is None,
            })

        for map_value in inline_maps:
            for key_node, value_node in pair_entries(map_value):
                record_registration(key_node, value_node, "inline", "inline-pairs")
        for node in nodes:
            parts = assignment_parts(node)
            if parts is not None:
                target, value = parts
                index = local_index(target)
                if index in command_maps and isinstance(value, dict) and value.get("kind") == "pairs":
                    for key_node, value_node in pair_entries(value):
                        record_registration(key_node, value_node, index, "assigned-pairs")
            name = call_name(node)
            if name == "setaProp" and node.get("kind") == "named_chain":
                values = node.get("values")
                if not isinstance(values, list) or len(values) < 2:
                    continue
                receiver = local_index(node.get("value"))
                if receiver not in command_maps:
                    key = text(values[0])
                    if key is not None and len(unassociated_keys[key]) < 3:
                        unassociated_keys[key].append(location)
                    continue
                record_registration(values[0], values[1], receiver, "setaProp")
        for node in nodes:
            name = call_name(node)
            if not name or not name.lower().startswith("send") or node.get("kind") not in {"call", "named_chain"}:
                continue
            argument = first_argument(node)
            value = text(argument)
            if value is not None:
                sends[name].add(value)
                continue
            index = local_index(argument)
            possibilities = set() if index in unknown_locals else constants.get(index, set())
            if possibilities:
                resolved_sends[name] += 1
                for possibility in possibilities:
                    sends[name].add(possibility)
            elif len(dynamic_sends[name]) < 5:
                dynamic_sends[name].append(location)
    registered_names = set(registered)
    exact_send = sends.get("send", set())
    all_send = set().union(*sends.values()) if sends else set()
    result: dict[str, Any] = {
        "commandMapForms": dict(command_map_forms),
        "registeredCount": len(registered_names),
        "registered": registered,
        "dynamicRegistrations": dynamic_registrations,
        "dynamicSends": dynamic_sends,
        "resolvedSendCalls": dict(resolved_sends),
        "unassociatedStringKeyCount": len(unassociated_keys),
        "unassociatedStringKeys": unassociated_keys,
        "sendCounts": {name: len(values) for name, values in sorted(sends.items())},
        "sendNames": {name: sorted(values) for name, values in sorted(sends.items())},
        "exactSendCount": len(exact_send),
        "allSendCount": len(all_send),
        "registeredNotExactSend": sorted(registered_names - exact_send),
        "exactSendNotRegistered": sorted(exact_send - registered_names),
        "registeredNotAnySend": sorted(registered_names - all_send),
        "anySendNotRegistered": sorted(all_send - registered_names),
    }
    if args.baseline:
        baseline = baseline_names(args.baseline)
        union = registered_names | all_send
        result["baseline"] = {
            "count": len(baseline),
            "registeredNew": sorted(registered_names - baseline),
            "registeredMissing": sorted(baseline - registered_names),
            "registeredBaselineCount": len(baseline & registered_names),
            "directSendOnlyBaseline": sorted((baseline - registered_names) & exact_send),
            "baselineCoveredWithoutWrappers": (baseline - registered_names) <= exact_send,
            "exactSendNew": sorted(exact_send - baseline),
            "exactSendMissing": sorted(baseline - exact_send),
            "unionCount": len(union),
            "unionNew": sorted(union - baseline),
            "unionMissing": sorted(baseline - union),
        }
    args.output.write_text(
        json.dumps(result, indent=2, ensure_ascii=False, sort_keys=True) + "\n",
        encoding="utf-8",
    )
    print(json.dumps({
        "registeredCount": len(registered_names),
        "exactSendCount": len(exact_send),
        "allSendCount": len(all_send),
        "commandMapForms": dict(command_map_forms),
        "unassociatedStringKeyCount": len(unassociated_keys),
        "baseline": result.get("baseline"),
    }, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
