"""Build the x64 Windows manifest and application icon COFF resource.

The checked-in .syso lets `go build` embed both resources without an SDK or
an external resource compiler. Regenerate it after changing the manifest or ICO.
"""

from collections import defaultdict
from pathlib import Path
import struct


root = Path(__file__).resolve().parents[1]
manifest = (root / "tools" / "RunnerForge.manifest").read_bytes()
icon = (root / "go" / "cmd" / "nsrcgii" / "assets" / "runnerforge.ico").read_bytes()
output = root / "go" / "cmd" / "nsrcgii" / "manifest_windows_amd64.syso"

reserved, icon_type, count = struct.unpack_from("<HHH", icon)
if reserved != 0 or icon_type != 1 or not 1 <= count <= 32:
    raise ValueError("invalid application ICO directory")

resources = {(24, 1): (manifest, 65001)}  # RT_MANIFEST / ID 1 / UTF-8
group = bytearray(struct.pack("<HHH", 0, 1, count))
for index in range(count):
    entry_offset = 6 + 16 * index
    if len(icon) < entry_offset + 16:
        raise ValueError("truncated application ICO directory")
    width, height, colors, zero, planes, depth, size, offset = struct.unpack_from(
        "<BBBBHHII", icon, entry_offset
    )
    if zero != 0 or size == 0 or offset < 6 + 16 * count or offset + size > len(icon):
        raise ValueError("invalid application ICO image")
    image_id = index + 1
    resources[(3, image_id)] = (icon[offset : offset + size], 0)  # RT_ICON
    group.extend(struct.pack("<BBBBHHIH", width, height, colors, 0, planes, depth, size, image_id))
resources[(14, 1)] = (bytes(group), 0)  # RT_GROUP_ICON / ID 1

section = bytearray()
relocations = []


def directory(ids):
    """Allocate an IMAGE_RESOURCE_DIRECTORY and return its entry offsets."""
    start = len(section)
    section.extend(struct.pack("<IIHHHH", 0, 0, 0, 0, 0, len(ids)))
    section.extend(b"\0" * (8 * len(ids)))
    return start, {ident: start + 16 + 8 * index for index, ident in enumerate(ids)}


by_type = defaultdict(list)
for kind, ident in resources:
    by_type[kind].append(ident)
_, root_entries = directory(sorted(by_type))
leaves = {}
for kind in sorted(by_type):
    type_offset, type_entries = directory(sorted(by_type[kind]))
    struct.pack_into("<II", section, root_entries[kind], kind, type_offset | 0x80000000)
    for ident in sorted(by_type[kind]):
        language_offset, language_entries = directory([1033])
        struct.pack_into("<II", section, type_entries[ident], ident, language_offset | 0x80000000)
        data_offset = len(section)
        section.extend(b"\0" * 16)
        struct.pack_into("<II", section, language_entries[1033], 1033, data_offset)
        leaves[kind, ident] = data_offset

for key, data_offset in leaves.items():
    payload, codepage = resources[key]
    while len(section) % 4:
        section.append(0)
    payload_offset = len(section)
    section.extend(payload)
    struct.pack_into("<IIII", section, data_offset, payload_offset, len(payload), codepage, 0)
    relocations.append((data_offset, 0, 3))  # IMAGE_REL_AMD64_ADDR32NB to `root`

# COFF header, one .rsrc section, relocations, one local section-relative symbol.
raw_offset = 20 + 40
reloc_offset = raw_offset + len(section)
sym_offset = reloc_offset + len(relocations) * 10
header = struct.pack("<HHIIIHH", 0x8664, 1, 0, sym_offset, 1, 0, 0)
section_header = struct.pack(
    "<8sIIIIIIHHI", b".rsrc\0\0\0", 0, 0, len(section), raw_offset,
    reloc_offset, 0, len(relocations), 0, 0x40300040,
)
symbol = struct.pack("<8sIhHBB", b"root\0\0\0\0", 0, 1, 0, 3, 0)
output.write_bytes(
    header + section_header + section
    + b"".join(struct.pack("<IIH", *item) for item in relocations)
    + symbol + struct.pack("<I", 4)
)
print(f"Wrote {output.name}: manifest and {count} icon sizes")
