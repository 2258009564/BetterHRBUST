#!/usr/bin/env python3
"""Fast local tests for the artifact verifier (synthetic PNGs, not app screenshots)."""
from importlib.util import module_from_spec, spec_from_file_location
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase, main
import struct
import zlib

spec = spec_from_file_location("verify_native_png", Path(__file__).with_name("verify-native-png.py"))
verifier = module_from_spec(spec)
spec.loader.exec_module(verifier)


def chunk(kind, payload):
    return (
        struct.pack(">I", len(payload))
        + kind
        + payload
        + struct.pack(">I", zlib.crc32(kind + payload))
    )


def png(width=2, height=2, value=1):
    raw = (b"\0" + bytes([value, value, value]) * width) * height
    return (
        verifier.PNG_SIGNATURE
        + chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0))
        + chunk(b"IDAT", zlib.compress(raw))
        + chunk(b"IEND", b"")
    )


class ValidatorTest(TestCase):
    def verify(self, image, expected_size=(2, 2)):
        with TemporaryDirectory() as tmp:
            path = Path(tmp) / "test.png"
            path.write_bytes(image)
            return verifier.validate_png(path, expected_size)

    def test_valid(self):
        self.assertEqual(64, len(self.verify(png())))

    def test_distinct_payload(self):
        self.assertNotEqual(self.verify(png(value=1)), self.verify(png(value=2)))

    def test_missing_signature(self):
        with self.assertRaises(ValueError):
            self.verify(b"not a png")

    def test_truncation(self):
        with self.assertRaises(ValueError):
            self.verify(png()[:-5])

    def test_crc(self):
        bad = bytearray(png())
        bad[29] ^= 1
        with self.assertRaises(ValueError):
            self.verify(bytes(bad))

    def test_wrong_resolution(self):
        with self.assertRaises(ValueError):
            self.verify(png(), (3, 2))

    def test_invalid_compression(self):
        bad = png().replace(chunk(b"IDAT", zlib.compress((b"\0" + b"\1"*6)*2)), chunk(b"IDAT", b"bad"))
        with self.assertRaises((ValueError, zlib.error)):
            self.verify(bad)


if __name__ == "__main__":
    main()
