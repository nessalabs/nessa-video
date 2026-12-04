"""Write one glTF 2.0 binary file from its JSON description and aligned mesh data."""

import json
import struct


def write_glb(path, document, blocks):
    header = json.dumps(document, separators=(",", ":")).encode("utf-8")
    header += b" " * (-len(header) % 4)
    payload_size = sum(len(block) for block in blocks)
    # File header (12 bytes), two chunk headers (8 bytes each), and their payloads.
    size = 12 + 8 + len(header) + 8 + payload_size
    with path.open("wb") as stream:
        stream.write(struct.pack("<4sII", b"glTF", 2, size))
        stream.write(struct.pack("<I4s", len(header), b"JSON"))
        stream.write(header)
        stream.write(struct.pack("<I4s", payload_size, b"BIN\0"))
        for block in blocks:
            stream.write(block)
    return size
