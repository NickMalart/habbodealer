#!/usr/bin/env python3
"""Read-only HLSI v1 structural and AST decoder for Habbo Origins.

Format notes come from the native reader at FUN_141b30b70 and its helpers.
This module deliberately does not modify the decrypted image.
"""

from __future__ import annotations

import argparse
import collections
import json
import math
import pathlib
import struct
from dataclasses import dataclass, field
from typing import Any


SCRIPT_BIN = pathlib.Path(__file__).resolve().parent / "unpacked-runtime" / "scripts.bin"


class FormatError(ValueError):
    """An invalid or unsupported HLSI structure, with its file offset."""

    def __init__(self, message: str, offset: int | None = None):
        self.offset = offset
        super().__init__(f"{message} at 0x{offset:x}" if offset is not None else message)


class Reader:
    def __init__(self, data: bytes, pos: int = 0, end: int | None = None):
        self.data = data
        self.pos = pos
        self.end = len(data) if end is None else end
        if not 0 <= pos <= self.end <= len(data):
            raise FormatError("invalid reader bounds", pos)

    def remaining(self) -> int:
        return self.end - self.pos

    def read_bytes(self, size: int) -> bytes:
        if size < 0 or size > self.remaining():
            raise FormatError("truncated read", self.pos)
        start = self.pos
        self.pos += size
        return self.data[start:self.pos]

    def read_u8(self) -> int:
        return self.read_bytes(1)[0]

    def read_u32(self) -> int:
        return struct.unpack("<I", self.read_bytes(4))[0]

    def read_varint(self, *, bits: int = 64) -> int:
        """Read the native unsigned LEB128 representation."""
        start = self.pos
        value = 0
        for index in range(10):
            byte = self.read_u8()
            payload = byte & 0x7F
            if index == 9 and payload > 1:
                raise FormatError("varint overflows 64 bits", start)
            value |= payload << (7 * index)
            if not byte & 0x80:
                if bits < 64 and value >= 1 << bits:
                    raise FormatError(f"value does not fit in {bits} bits", start)
                return value
        raise FormatError("varint longer than 10 bytes", start)

    def subreader(self, size: int) -> "Reader":
        start = self.pos
        self.read_bytes(size)
        return Reader(self.data, start, start + size)


@dataclass
class Section:
    name: str
    start: int
    size: int
    data_start: int

    @property
    def end(self) -> int:
        return self.data_start + self.size


@dataclass
class Handler:
    name_index: int
    name: str
    local_count: int
    parameter_count: int
    code_offset: int
    code_length: int
    statements: list[dict[str, Any]] = field(default_factory=list)


@dataclass
class Script:
    index: int
    name_index: int
    type_index: int
    cast_index: int
    flags: tuple[int, int, int]
    property_indices: list[int]
    global_indices: list[int]
    handlers: list[Handler]


@dataclass
class HLSI:
    data: bytes
    version: int
    flags: int
    checksum: int
    computed_checksum: int
    node_count: int
    source_hash: bytes
    sections: list[Section]
    strings: list[str]
    numbers: list[float]
    number_bits: list[int]
    scripts: list[Script]
    code: bytes
    debug: bytes
    decoded_nodes: int = 0
    tag_counts: collections.Counter[int] = field(default_factory=collections.Counter)
    statement_counts: collections.Counter[int] = field(default_factory=collections.Counter)

    def summary(self) -> dict[str, Any]:
        handlers = [handler for script in self.scripts for handler in script.handlers]
        return {
            "bytes": len(self.data),
            "version": self.version,
            "flags": self.flags,
            "checksum": f"0x{self.checksum:08x}",
            "computedChecksum": f"0x{self.computed_checksum:08x}",
            "checksumValid": self.checksum == self.computed_checksum,
            "declaredNodes": self.node_count,
            "decodedNodes": self.decoded_nodes,
            "sourceHash": self.source_hash.hex(),
            "sections": [
                {"name": s.name, "start": s.start, "size": s.size, "end": s.end}
                for s in self.sections
            ],
            "strings": len(self.strings),
            "numbers": len(self.numbers),
            "numbersFinite": all(math.isfinite(value) for value in self.numbers),
            "scripts": len(self.scripts),
            "casts": len({script.cast_index for script in self.scripts}),
            "handlers": len(handlers),
            "codeBytes": len(self.code),
            "codeCovered": sum(handler.code_length for handler in handlers),
            "statementTags": dict(sorted(self.statement_counts.items())),
            "expressionTags": dict(sorted(self.tag_counts.items())),
        }


def checksum_image(data: bytes) -> int:
    """Native FNV-1a over little-endian words from 0x10 through EOF."""
    value = 0x811C9DC5
    pos = 0x10
    while pos + 4 <= len(data):
        word = struct.unpack_from("<I", data, pos)[0]
        value = ((value ^ word) * 0x1000193) & 0xFFFFFFFF
        pos += 4
    if pos < len(data):
        word = int.from_bytes(data[pos:] + b"\0" * (4 - (len(data) - pos)), "little")
        value = ((value ^ word) * 0x1000193) & 0xFFFFFFFF
    return value


def read_sections(data: bytes, flags: int) -> list[Section]:
    names = ["STRINGS", "NUMBERS", "SCRIPTS", "CODE"]
    if flags & 1:
        names.append("DEBUG")
    sections: list[Section] = []
    pos = 0x38
    for name in names:
        if pos + 4 > len(data):
            raise FormatError("truncated section length", pos)
        size = struct.unpack_from("<I", data, pos)[0]
        start = pos
        pos += 4
        if size > len(data) - pos:
            raise FormatError("section runs past the image end", start)
        sections.append(Section(name, start, size, pos))
        pos += size
    if pos != len(data):
        raise FormatError("bytes after the last section", pos)
    return sections


def parse_strings(data: bytes, section: Section) -> list[str]:
    reader = Reader(data, section.data_start, section.end)
    count = reader.read_varint(bits=32)
    strings: list[str] = []
    for _ in range(count):
        size = reader.read_varint(bits=32)
        start = reader.pos
        raw = reader.read_bytes(size)
        try:
            strings.append(raw.decode("utf-8"))
        except UnicodeDecodeError as exc:
            raise FormatError("string is not valid UTF-8", start) from exc
    if reader.pos != section.end:
        raise FormatError("STRINGS has bytes after its entries", reader.pos)
    return strings


def parse_numbers(data: bytes, section: Section) -> tuple[list[float], list[int]]:
    reader = Reader(data, section.data_start, section.end)
    count = reader.read_varint(bits=32)
    if reader.remaining() != count * 8:
        raise FormatError("NUMBERS size does not match its count", reader.pos)
    bits = [struct.unpack("<Q", reader.read_bytes(8))[0] for _ in range(count)]
    values = [struct.unpack("<d", struct.pack("<Q", value))[0] for value in bits]
    return values, bits


def symbol(strings: list[str], index: int, offset: int) -> str:
    if index >= len(strings):
        raise FormatError("string index out of range", offset)
    return strings[index]


def parse_scripts(
    data: bytes, section: Section, strings: list[str], code_size: int
) -> tuple[list[Script], int]:
    reader = Reader(data, section.data_start, section.end)
    count = reader.read_varint(bits=32)
    scripts: list[Script] = []
    code_cursor = 0
    for script_index in range(count):
        name_index = reader.read_varint(bits=32)
        type_index = reader.read_varint(bits=32)
        cast_index = reader.read_varint(bits=32)
        symbol(strings, name_index, reader.pos)
        symbol(strings, type_index, reader.pos)
        symbol(strings, cast_index, reader.pos)
        flags = tuple(reader.read_varint(bits=32) for _ in range(3))
        properties = [reader.read_varint(bits=32) for _ in range(reader.read_varint(bits=32))]
        globals_ = [reader.read_varint(bits=32) for _ in range(reader.read_varint(bits=32))]
        for index in properties + globals_:
            symbol(strings, index, reader.pos)
        handlers: list[Handler] = []
        for _ in range(reader.read_varint(bits=32)):
            name_index = reader.read_varint(bits=32)
            name = symbol(strings, name_index, reader.pos)
            local_count = reader.read_varint(bits=32)
            parameter_count = reader.read_varint(bits=32)
            code_length = reader.read_varint(bits=32)
            if code_length > code_size - code_cursor:
                raise FormatError("handler body runs past CODE", reader.pos)
            handlers.append(
                Handler(name_index, name, local_count, parameter_count, code_cursor, code_length)
            )
            code_cursor += code_length
        scripts.append(
            Script(
                script_index,
                name_index,
                type_index,
                cast_index,
                flags,  # type: ignore[arg-type]
                properties,
                globals_,
                handlers,
            )
        )
    if reader.pos != section.end:
        raise FormatError("SCRIPTS has bytes after its records", reader.pos)
    if code_cursor != code_size:
        raise FormatError("CODE has bytes no handler body covers", code_cursor)
    return scripts, code_cursor


BINARY_OPERATORS = [
    "+", "-", "*", "/", "mod", "&", "&&", "=", "<>", "<", "<=", ">", ">=",
    "and", "or", "contains", "starts",
]
PUT_SHAPES = ["", "into", "after", "before"]


class ASTDecoder:
    """Decode CODE using the native statement/expression tag grammar."""

    def __init__(
        self,
        data: bytes,
        code_start: int,
        strings: list[str],
        numbers: list[float],
        number_bits: list[int],
        expected_nodes: int,
        *,
        build: bool = False,
    ):
        self.data = data
        self.code_start = code_start
        self.strings = strings
        self.numbers = numbers
        self.number_bits = number_bits
        self.expected_nodes = expected_nodes
        self.build = build
        self.decoded_nodes = 0
        self.tag_counts: collections.Counter[int] = collections.Counter()
        self.statement_counts: collections.Counter[int] = collections.Counter()

    def count_node(self, tag: int, *, statement: bool = False) -> None:
        if self.decoded_nodes >= self.expected_nodes:
            raise FormatError("node count does not match the header", self.code_start)
        self.decoded_nodes += 1
        if statement:
            self.statement_counts[tag] += 1
        else:
            self.tag_counts[tag] += 1

    def string_index(self, reader: Reader) -> int:
        index = reader.read_varint(bits=32)
        symbol(self.strings, index, reader.pos)
        return index

    def number_index(self, reader: Reader) -> int:
        index = reader.read_varint(bits=32)
        if index >= len(self.numbers):
            raise FormatError("number index out of range", reader.pos)
        return index

    def string_node(self, reader: Reader, kind: str = "string") -> dict[str, Any] | None:
        index = self.string_index(reader)
        if not self.build:
            return None
        return {"kind": kind, "index": index, "value": self.strings[index]}

    def expression_list(self, reader: Reader, depth: int) -> list[Any] | None:
        count = reader.read_varint(bits=32)
        values = [] if self.build else None
        for _ in range(count):
            value = self.expression(reader, depth + 1)
            if values is not None:
                values.append(value)
        return values

    def variable_reference(self, reader: Reader) -> dict[str, Any] | None:
        tagged = reader.read_varint(bits=32)
        index = tagged >> 1
        local = bool(tagged & 1)
        if not local:
            symbol(self.strings, index, reader.pos)
        if not self.build:
            return None
        result: dict[str, Any] = {"kind": "local" if local else "global", "index": index}
        if not local:
            result["value"] = self.strings[index]
        return result

    def expression(self, reader: Reader, depth: int = 0) -> dict[str, Any] | None:
        offset = reader.pos
        result = self._expression(reader, depth)
        if self.build and isinstance(result, dict):
            result.setdefault("tag", self.data[offset])
        return result

    def _expression(self, reader: Reader, depth: int = 0) -> dict[str, Any] | None:
        if depth > 256:
            raise FormatError("nesting deeper than 256", reader.pos)
        tag_offset = reader.pos
        tag = reader.read_u8()
        self.count_node(tag)
        if tag >= 0x80:
            return {"kind": "integer", "value": tag - 0x80, "tag": tag} if self.build else None
        if 0x20 <= tag <= 0x30:
            left = self.expression(reader, depth + 1)
            right = self.expression(reader, depth + 1)
            if not self.build:
                return None
            return {
                "kind": "binary", "tag": tag, "op": BINARY_OPERATORS[tag - 0x20],
                "left": left, "right": right,
            }
        if 1 <= tag <= 6:
            return self.special_expression(reader, tag, tag_offset)
        if 7 <= tag <= 0x1B:
            return self.general_expression(reader, tag, depth, tag_offset)
        raise FormatError("unknown expression tag", tag_offset)

    def special_expression(
        self, reader: Reader, tag: int, tag_offset: int
    ) -> dict[str, Any] | None:
        if tag == 1:
            encoded = reader.read_varint()
            value = (encoded >> 1) ^ -(encoded & 1)
            return {"kind": "integer", "value": value, "tag": tag} if self.build else None
        if tag == 2:
            index = self.number_index(reader)
            if not self.build:
                return None
            return {
                "kind": "number", "tag": tag, "index": index,
                "value": self.numbers[index], "bits": self.number_bits[index],
            }
        if tag == 3:
            return self.string_node(reader, "string_literal")
        if tag == 4:
            return self.string_node(reader, "symbol")
        if tag == 5:
            index = reader.read_varint(bits=32)
            return {"kind": "local", "tag": tag, "index": index} if self.build else None
        if tag == 6:
            return self.string_node(reader, "global")
        raise FormatError("unknown expression tag", tag_offset)

    def general_expression(
        self, reader: Reader, tag: int, depth: int, tag_offset: int
    ) -> dict[str, Any] | None:
        """Read tags 0x07..0x1b; operand order follows FUN_141b26810."""
        if tag == 0x07:
            values = self.expression_list(reader, depth)
            return {"kind": "list", "tag": tag, "values": values} if self.build else None
        if tag == 0x08:
            count = reader.read_varint(bits=32)
            pairs = [] if self.build else None
            for _ in range(count):
                left = self.expression(reader, depth + 1)
                right = self.expression(reader, depth + 1)
                if pairs is not None:
                    pairs.append((left, right))
            return {"kind": "pairs", "tag": tag, "values": pairs} if self.build else None
        if tag == 0x09:
            value = self.expression(reader, depth + 1)
            return {"kind": "unary", "tag": tag, "value": value} if self.build else None
        if tag == 0x0A:
            name = self.string_node(reader, "name")
            values = self.expression_list(reader, depth)
            return {"kind": "call", "tag": tag, "name": name, "values": values} if self.build else None
        if tag == 0x0B:
            name = self.string_node(reader, "name")
            value = self.expression(reader, depth + 1)
            values = self.expression_list(reader, depth)
            return {"kind": "named_chain", "tag": tag, "name": name, "value": value, "values": values} if self.build else None
        if tag == 0x0C:
            name = self.string_node(reader, "name")
            value = self.expression(reader, depth + 1)
            return {"kind": "named_unary", "tag": tag, "name": name, "value": value} if self.build else None
        if tag == 0x0D:
            first = self.expression(reader, depth + 1)
            rest = self.expression_list(reader, depth)
            return {"kind": "chain", "tag": tag, "first": first, "rest": rest} if self.build else None
        if tag == 0x0E:
            values = [self.expression(reader, depth + 1) for _ in range(3)]
            return {"kind": "ternary", "tag": tag, "values": values} if self.build else None
        if tag == 0x0F:
            return self.string_node(reader, "name")
        if tag == 0x10:
            name = self.string_node(reader, "name")
            value = self.expression(reader, depth + 1)
            return {"kind": "named_unary", "tag": tag, "name": name, "value": value} if self.build else None
        if tag in (0x11, 0x12):
            name = self.string_node(reader, "name")
            first = self.expression(reader, depth + 1)
            second = self.expression(reader, depth + 1) if tag == 0x12 else None
            return {"kind": "named_binary", "tag": tag, "name": name, "first": first, "second": second} if self.build else None
        if tag in (0x13, 0x14):
            name = self.string_node(reader, "name")
            first = self.expression(reader, depth + 1)
            second = self.expression(reader, depth + 1) if tag == 0x14 else None
            third = self.expression(reader, depth + 1)
            return {"kind": "named_chain", "tag": tag, "name": name, "values": [first, second, third]} if self.build else None
        if tag in (0x15, 0x16):
            name = self.string_node(reader, "name")
            value = self.expression(reader, depth + 1) if tag == 0x16 else None
            return {"kind": "named_value", "tag": tag, "name": name, "value": value} if self.build else None
        if tag == 0x17:
            name = self.string_node(reader, "name")
            value = self.expression(reader, depth + 1)
            return {"kind": "named_unary", "tag": tag, "name": name, "value": value} if self.build else None
        if tag == 0x18:
            name = self.string_node(reader, "name")
            value = self.expression(reader, depth + 1)
            return {"kind": "named_unary", "tag": tag, "name": name, "value": value} if self.build else None
        if tag == 0x19:
            name = self.string_node(reader, "name")
            left = self.expression(reader, depth + 1)
            right = self.expression(reader, depth + 1)
            return {"kind": "named_binary", "tag": tag, "name": name, "first": left, "second": right} if self.build else None
        if tag in (0x1A, 0x1B):
            value = self.expression(reader, depth + 1)
            op = "-" if tag == 0x1A else "not"
            return {"kind": "unary", "tag": tag, "op": op, "value": value} if self.build else None
        raise FormatError("unknown expression tag", tag_offset)

    def statement_list(self, reader: Reader, depth: int = 0) -> list[Any] | None:
        count = reader.read_varint(bits=32)
        values = [] if self.build else None
        for _ in range(count):
            value = self.statement(reader, depth + 1)
            if values is not None:
                values.append(value)
        return values

    def statement(self, reader: Reader, depth: int = 0) -> dict[str, Any] | None:
        if depth > 256:
            raise FormatError("nesting deeper than 256", reader.pos)
        tag_offset = reader.pos
        tag = reader.read_u8()
        self.count_node(tag, statement=True)
        if tag == 0x01:
            values = [self.expression(reader, depth + 1) for _ in range(2)]
            return {"kind": "statement", "tag": tag, "values": values} if self.build else None
        if tag == 0x02:
            value = self.expression(reader, depth + 1)
            return {"kind": "statement", "tag": tag, "value": value} if self.build else None
        if tag in (0x03, 0x04, 0x05):
            value = self.expression(reader, depth + 1)
            body = self.statement_list(reader, depth + 1)
            otherwise = self.statement_list(reader, depth + 1) if tag == 0x04 else None
            return {"kind": "statement", "tag": tag, "value": value, "body": body, "otherwise": otherwise} if self.build else None
        if tag in (0x06, 0x07):
            target = self.variable_reference(reader)
            first = self.expression(reader, depth + 1)
            second = self.expression(reader, depth + 1)
            body = self.statement_list(reader, depth + 1)
            return {"kind": "statement", "tag": tag, "target": target, "values": [first, second], "body": body} if self.build else None
        if tag == 0x08:
            target = self.variable_reference(reader)
            value = self.expression(reader, depth + 1)
            body = self.statement_list(reader, depth + 1)
            return {"kind": "statement", "tag": tag, "target": target, "value": value, "body": body} if self.build else None
        if tag == 0x09:
            body = self.statement_list(reader, depth + 1)
            return {"kind": "statement", "tag": tag, "body": body} if self.build else None
        if tag in (0x0A, 0x0B):
            value = self.expression(reader, depth + 1)
            count = reader.read_varint(bits=32)
            records = [] if self.build else None
            for _ in range(count):
                expressions = self.expression_list(reader, depth + 2)
                body = self.statement_list(reader, depth + 2)
                if records is not None:
                    records.append({"expressions": expressions, "body": body})
            otherwise = self.statement_list(reader, depth + 1) if tag == 0x0B else None
            return {"kind": "statement", "tag": tag, "value": value, "records": records, "otherwise": otherwise} if self.build else None
        if tag == 0x0C:
            flags = reader.read_u8()
            if flags > 7:
                raise FormatError("put shape has unknown bits", reader.pos - 1)
            values = self.expression_list(reader, depth + 1)
            value = self.expression(reader, depth + 1) if flags & 4 else None
            return {"kind": "put", "tag": tag, "flags": flags, "shape": PUT_SHAPES[flags & 3], "values": values, "value": value} if self.build else None
        if tag == 0x0D:
            values = self.expression_list(reader, depth + 1)
            return {"kind": "statement", "tag": tag, "values": values} if self.build else None
        if 0x0E <= tag <= 0x12:
            return {"kind": "statement", "tag": tag} if self.build else None
        if tag == 0x13:
            count = reader.read_varint(bits=32)
            names = [self.string_index(reader) for _ in range(count)]
            return {"kind": "statement", "tag": tag, "names": names} if self.build else None
        raise FormatError("unknown statement tag", tag_offset)

    def decode_handler(self, handler: Handler) -> list[Any] | None:
        start = self.code_start + handler.code_offset
        reader = Reader(self.data, start, start + handler.code_length)
        statements = self.statement_list(reader)
        if reader.pos != reader.end:
            raise FormatError("handler body has bytes after its statements", reader.pos)
        if self.build:
            handler.statements = statements or []
        return statements

    def decode_all(self, scripts: list[Script]) -> None:
        for script in scripts:
            for handler in script.handlers:
                self.decode_handler(handler)
        if self.decoded_nodes != self.expected_nodes:
            raise FormatError(
                f"node count does not match the header (decoded {self.decoded_nodes}, expected {self.expected_nodes})",
                self.code_start,
            )


def parse_hlsi(data: bytes, *, decode: bool = True, build: bool = False) -> HLSI:
    if len(data) < 0x38:
        raise FormatError("truncated header", len(data))
    if data[:4] != b"HLSI":
        raise FormatError("bad magic", 0)
    version, flags = struct.unpack_from("<HH", data, 4)
    total_size, checksum, node_count, reserved = struct.unpack_from("<IIII", data, 8)
    if version != 1:
        raise FormatError("unsupported format version", 4)
    if flags > 1:
        raise FormatError("unknown flag bits", 6)
    if total_size != len(data):
        raise FormatError("length field does not match the image size", 8)
    if node_count > 0x400000:
        raise FormatError("node count above 4194304", 0x10)
    if reserved != 0:
        raise FormatError("reserved field is not zero", 0x14)
    computed_checksum = checksum_image(data)
    if checksum != computed_checksum:
        raise FormatError(
            f"checksum mismatch (stored 0x{checksum:08x}, computed 0x{computed_checksum:08x})",
            0x0C,
        )
    sections = read_sections(data, flags)
    by_name = {section.name: section for section in sections}
    strings = parse_strings(data, by_name["STRINGS"])
    numbers, number_bits = parse_numbers(data, by_name["NUMBERS"])
    code_section = by_name["CODE"]
    code = data[code_section.data_start:code_section.end]
    scripts, _ = parse_scripts(data, by_name["SCRIPTS"], strings, len(code))
    debug_section = by_name.get("DEBUG")
    debug = b"" if debug_section is None else data[debug_section.data_start:debug_section.end]
    result = HLSI(
        data=data,
        version=version,
        flags=flags,
        checksum=checksum,
        computed_checksum=computed_checksum,
        node_count=node_count,
        source_hash=data[0x18:0x38],
        sections=sections,
        strings=strings,
        numbers=numbers,
        number_bits=number_bits,
        scripts=scripts,
        code=code,
        debug=debug,
    )
    if decode:
        if flags & 1:
            raise FormatError("DEBUG section decoding is not implemented", 6)
        decoder = ASTDecoder(
            data,
            code_section.data_start,
            strings,
            numbers,
            number_bits,
            node_count,
            build=build,
        )
        decoder.decode_all(scripts)
        result.decoded_nodes = decoder.decoded_nodes
        result.tag_counts = decoder.tag_counts
        result.statement_counts = decoder.statement_counts
    return result


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=pathlib.Path, default=SCRIPT_BIN)
    parser.add_argument("--no-code", action="store_true", help="validate containers but skip AST decoding")
    parser.add_argument("--build", action="store_true", help="materialize AST objects (memory intensive)")
    parser.add_argument("--output", type=pathlib.Path, help="write the JSON summary here")
    args = parser.parse_args(argv)
    try:
        image = parse_hlsi(args.input.read_bytes(), decode=not args.no_code, build=args.build)
        summary = image.summary()
        text = json.dumps(summary, indent=2, sort_keys=True)
        if args.output:
            args.output.write_text(text + "\n", encoding="utf-8")
        print(text)
        return 0
    except (FormatError, OSError) as exc:
        print(f"HLSI audit failed: {exc}")
        return 1


if __name__ == "__main__":
    raise SystemExit(main())

