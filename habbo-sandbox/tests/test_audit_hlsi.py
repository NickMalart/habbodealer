#!/usr/bin/env python3
"""Regression tests for the bounded HLSI reader and AST round trip."""

from __future__ import annotations

import struct
import unittest

from audit_hlsi import FormatError, Reader, SCRIPT_BIN, checksum_image, parse_hlsi
from hlsi_roundtrip import encode_varint, roundtrip_image


def section(payload: bytes) -> bytes:
    return struct.pack("<I", len(payload)) + payload


def make_image(code: bytes = b"\x00", *, nodes: int = 0, code_length: int | None = None) -> bytes:
    strings = [b"script", b"movie", b"cast", b"handler"]
    strings_payload = encode_varint(len(strings)) + b"".join(
        encode_varint(len(value)) + value for value in strings
    )
    numbers_payload = encode_varint(1) + struct.pack("<d", 1.0)
    handler_length = len(code) if code_length is None else code_length
    scripts_payload = b"".join([
        encode_varint(1),
        encode_varint(0), encode_varint(1), encode_varint(2),
        encode_varint(0), encode_varint(0), encode_varint(0),
        encode_varint(0), encode_varint(0), encode_varint(1),
        encode_varint(3), encode_varint(0), encode_varint(0), encode_varint(handler_length),
    ])
    body = b"".join([
        section(strings_payload), section(numbers_payload), section(scripts_payload), section(code),
    ])
    header = bytearray(0x38)
    header[:4] = b"HLSI"
    struct.pack_into("<HH", header, 4, 1, 0)
    struct.pack_into("<I", header, 8, len(header) + len(body))
    struct.pack_into("<I", header, 0x10, nodes)
    image = bytes(header) + body
    checksum = checksum_image(image)
    mutable = bytearray(image)
    struct.pack_into("<I", mutable, 0x0C, checksum)
    return bytes(mutable)


class HLSLITests(unittest.TestCase):
    def test_varint_boundaries(self) -> None:
        values = [0, 1, 127, 128, 255, 16383, 16384, 2**32 - 1, 2**64 - 1]
        for value in values:
            with self.subTest(value=value):
                encoded = encode_varint(value)
                reader = Reader(encoded)
                self.assertEqual(reader.read_varint(), value)
                self.assertEqual(reader.remaining(), 0)
        with self.assertRaises(FormatError):
            Reader(b"\x80").read_varint()
        with self.assertRaises(FormatError):
            Reader(b"\x80" * 9 + b"\x02").read_varint()

    def test_minimal_image_and_roundtrip(self) -> None:
        image = parse_hlsi(make_image(b"\x01\x0e", nodes=1))
        self.assertEqual(image.decoded_nodes, 1)
        self.assertEqual(image.statement_counts[0x0E], 1)
        self.assertEqual(roundtrip_image(image)["bytes"], 2)

    def test_empty_handler(self) -> None:
        image = parse_hlsi(make_image())
        self.assertEqual(image.decoded_nodes, 0)
        self.assertEqual(roundtrip_image(image)["bytes"], 1)

    def test_bad_checksum(self) -> None:
        image = bytearray(make_image())
        image[-1] ^= 1
        with self.assertRaisesRegex(FormatError, "checksum mismatch"):
            parse_hlsi(bytes(image), decode=False)

    def test_truncated_expression(self) -> None:
        with self.assertRaisesRegex(FormatError, "truncated read"):
            parse_hlsi(make_image(b"\x01\x02", nodes=2))

    def test_unknown_statement_and_expression_tags(self) -> None:
        with self.assertRaisesRegex(FormatError, "unknown statement tag"):
            parse_hlsi(make_image(b"\x01\x00", nodes=1))
        with self.assertRaisesRegex(FormatError, "unknown expression tag"):
            parse_hlsi(make_image(b"\x01\x02\x00", nodes=2))

    def test_handler_length_boundaries(self) -> None:
        with self.assertRaisesRegex(FormatError, "handler body runs past CODE"):
            parse_hlsi(make_image(b"\x00", code_length=2), decode=False)
        with self.assertRaisesRegex(FormatError, "CODE has bytes no handler body covers"):
            parse_hlsi(make_image(b"\x00", code_length=0), decode=False)

    def test_real_image_structure_and_ast(self) -> None:
        image = parse_hlsi(SCRIPT_BIN.read_bytes())
        summary = image.summary()
        self.assertTrue(summary["checksumValid"])
        self.assertEqual(summary["strings"], 50272)
        self.assertEqual(summary["numbers"], 3641)
        self.assertEqual(summary["scripts"], 1293)
        self.assertEqual(summary["handlers"], 22879)
        self.assertEqual(summary["declaredNodes"], 1704740)
        self.assertEqual(summary["decodedNodes"], 1704740)
        self.assertEqual(summary["codeBytes"], summary["codeCovered"])
        self.assertEqual([s.name for s in image.sections], ["STRINGS", "NUMBERS", "SCRIPTS", "CODE"])
        self.assertEqual(image.numbers[:3], [0.0, 1.0, 9999999999.0])

    def test_real_image_roundtrip(self) -> None:
        image = parse_hlsi(SCRIPT_BIN.read_bytes(), decode=False)
        self.assertEqual(
            roundtrip_image(image),
            {"handlers": 22879, "nodes": 1704740, "bytes": 3566924},
        )


if __name__ == "__main__":
    unittest.main()
