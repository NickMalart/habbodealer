#!/usr/bin/env python3
"""Byte-for-byte round-trip validation for the read-only HLSI AST decoder."""

from __future__ import annotations

import argparse
import json
import pathlib
from typing import Any

from audit_hlsi import ASTDecoder, HLSI, SCRIPT_BIN, parse_hlsi


def encode_varint(value: int) -> bytes:
    if value < 0:
        raise ValueError("unsigned varint cannot be negative")
    output = bytearray()
    while True:
        byte = value & 0x7F
        value >>= 7
        output.append(byte | (0x80 if value else 0))
        if not value:
            return bytes(output)


def encode_zigzag(value: int) -> bytes:
    return encode_varint(value * 2 if value >= 0 else -value * 2 - 1)


def required(node: dict[str, Any], key: str) -> Any:
    if key not in node:
        raise ValueError(f"missing {key!r} in {node!r}")
    return node[key]


def index_of(node: Any) -> int:
    if isinstance(node, dict):
        value = required(node, "index")
        if isinstance(value, int):
            return value
    if isinstance(node, int):
        return node
    raise ValueError(f"not an index: {node!r}")


class ASTEncoder:
    def expression_list(self, values: list[Any]) -> bytes:
        return encode_varint(len(values)) + b"".join(self.expression(value) for value in values)

    def variable(self, node: dict[str, Any]) -> bytes:
        index = index_of(node)
        return encode_varint((index << 1) | (1 if node.get("kind") == "local" else 0))

    def expression(self, node: dict[str, Any]) -> bytes:
        tag = required(node, "tag")
        output = bytearray([tag])
        if tag >= 0x80:
            if required(node, "value") != tag - 0x80:
                raise ValueError("small integer does not match its tag")
            return bytes(output)
        if 0x20 <= tag <= 0x30:
            output += self.expression(required(node, "left"))
            output += self.expression(required(node, "right"))
            return bytes(output)
        if tag == 1:
            return bytes(output) + encode_zigzag(required(node, "value"))
        if tag in (2, 3, 4, 5, 6):
            return bytes(output) + encode_varint(index_of(node))
        if tag == 0x07:
            return bytes(output) + self.expression_list(required(node, "values"))
        if tag == 0x08:
            pairs = required(node, "values")
            output += encode_varint(len(pairs))
            for left, right in pairs:
                output += self.expression(left) + self.expression(right)
            return bytes(output)
        if tag == 0x09:
            return bytes(output) + self.expression(required(node, "value"))
        if tag == 0x0A:
            output += encode_varint(index_of(required(node, "name")))
            return bytes(output) + self.expression_list(required(node, "values"))
        if tag == 0x0B:
            output += encode_varint(index_of(required(node, "name")))
            output += self.expression(required(node, "value"))
            return bytes(output) + self.expression_list(required(node, "values"))
        if tag in (0x0C, 0x10, 0x17, 0x18):
            output += encode_varint(index_of(required(node, "name")))
            return bytes(output) + self.expression(required(node, "value"))
        if tag == 0x0D:
            output += self.expression(required(node, "first"))
            return bytes(output) + self.expression_list(required(node, "rest"))
        if tag == 0x0E:
            return bytes(output) + b"".join(self.expression(value) for value in required(node, "values"))
        if tag == 0x0F:
            return bytes(output) + encode_varint(index_of(node))
        if tag in (0x11, 0x12, 0x19):
            output += encode_varint(index_of(required(node, "name")))
            output += self.expression(required(node, "first"))
            if tag != 0x11:
                output += self.expression(required(node, "second"))
            return bytes(output)
        if tag in (0x13, 0x14):
            output += encode_varint(index_of(required(node, "name")))
            values = required(node, "values")
            output += self.expression(values[0])
            if tag == 0x14:
                output += self.expression(values[1])
            output += self.expression(values[-1])
            return bytes(output)
        if tag in (0x15, 0x16):
            output += encode_varint(index_of(required(node, "name")))
            if tag == 0x16:
                output += self.expression(required(node, "value"))
            return bytes(output)
        if tag in (0x1A, 0x1B):
            return bytes(output) + self.expression(required(node, "value"))
        raise ValueError(f"cannot encode expression tag 0x{tag:x}: {node!r}")

    def statement_list(self, statements: list[Any]) -> bytes:
        return encode_varint(len(statements)) + b"".join(self.statement(value) for value in statements)

    def statement(self, node: dict[str, Any]) -> bytes:
        tag = required(node, "tag")
        output = bytearray([tag])
        if tag == 0x01:
            return bytes(output) + b"".join(self.expression(value) for value in required(node, "values"))
        if tag == 0x02:
            return bytes(output) + self.expression(required(node, "value"))
        if tag in (0x03, 0x04, 0x05):
            output += self.expression(required(node, "value"))
            output += self.statement_list(required(node, "body"))
            if tag == 0x04:
                output += self.statement_list(required(node, "otherwise"))
            return bytes(output)
        if tag in (0x06, 0x07):
            output += self.variable(required(node, "target"))
            output += b"".join(self.expression(value) for value in required(node, "values"))
            return bytes(output) + self.statement_list(required(node, "body"))
        if tag == 0x08:
            output += self.variable(required(node, "target"))
            output += self.expression(required(node, "value"))
            return bytes(output) + self.statement_list(required(node, "body"))
        if tag == 0x09:
            return bytes(output) + self.statement_list(required(node, "body"))
        if tag in (0x0A, 0x0B):
            output += self.expression(required(node, "value"))
            records = required(node, "records")
            output += encode_varint(len(records))
            for record in records:
                output += self.expression_list(required(record, "expressions"))
                output += self.statement_list(required(record, "body"))
            if tag == 0x0B:
                output += self.statement_list(required(node, "otherwise"))
            return bytes(output)
        if tag == 0x0C:
            flags = required(node, "flags")
            output.append(flags)
            output += self.expression_list(required(node, "values"))
            if flags & 4:
                output += self.expression(required(node, "value"))
            return bytes(output)
        if tag == 0x0D:
            return bytes(output) + self.expression_list(required(node, "values"))
        if 0x0E <= tag <= 0x12:
            return bytes(output)
        if tag == 0x13:
            names = required(node, "names")
            output += encode_varint(len(names))
            for name in names:
                output += encode_varint(index_of(name))
            return bytes(output)
        raise ValueError(f"cannot encode statement tag 0x{tag:x}: {node!r}")


def roundtrip_image(image: HLSI) -> dict[str, int]:
    encoder = ASTEncoder()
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
    handlers = 0
    byte_count = 0
    for script in image.scripts:
        for handler in script.handlers:
            tree = decoder.decode_handler(handler)
            start = code_section.data_start + handler.code_offset
            expected = image.data[start:start + handler.code_length]
            actual = encoder.statement_list(tree or [])
            if actual != expected:
                limit = min(len(actual), len(expected))
                offset = next((i for i in range(limit) if actual[i] != expected[i]), limit)
                raise ValueError(
                    f"round-trip mismatch in {image.strings[script.cast_index]}/"
                    f"{image.strings[script.name_index]}/{handler.name} at +0x{offset:x}: "
                    f"expected {expected[offset:offset + 16].hex()}, got {actual[offset:offset + 16].hex()}"
                )
            handlers += 1
            byte_count += len(actual)
            handler.statements = []
    if decoder.decoded_nodes != image.node_count:
        raise ValueError("node count changed during round-trip")
    return {"handlers": handlers, "nodes": decoder.decoded_nodes, "bytes": byte_count}


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=pathlib.Path, default=SCRIPT_BIN)
    args = parser.parse_args()
    image = parse_hlsi(args.input.read_bytes(), decode=False)
    result = roundtrip_image(image)
    result["roundTrip"] = 1
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
