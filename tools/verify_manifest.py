"""Verify the exact manifest and icon payloads in a Windows PE image."""
import struct
import sys
from pathlib import Path

b = Path(sys.argv[1]).read_bytes()
expected = Path(__file__).with_name('RunnerForge.manifest').read_bytes()
icon = (Path(__file__).parents[1] / 'go' / 'cmd' / 'nsrcgii' / 'assets' / 'runnerforge.ico').read_bytes()
pe = struct.unpack_from('<I', b, 0x3c)[0]
assert b[pe:pe+4] == b'PE\0\0'
count, optsize = struct.unpack_from('<H', b, pe+6)[0], struct.unpack_from('<H', b, pe+20)[0]
opt = pe+24
assert struct.unpack_from('<H', b, opt)[0] == 0x20b
rva, length = struct.unpack_from('<II', b, opt+112+2*8)
sections = []
for i in range(count):
    off = opt+optsize+i*40
    size, addr, raw_size, raw_off = struct.unpack_from('<IIII', b, off+8)
    sections.append((addr, raw_size, raw_off))
def locate(addr, size):
    for start, raw_size, off in sections:
        if start <= addr and addr+size <= start+raw_size:
            return off+addr-start
    raise ValueError('Resource RVA outside file')
base = locate(rva, length)


def entries(offset):
    named, ids = struct.unpack_from('<HH', b, base + offset + 12)
    assert named == 0
    return dict(struct.unpack_from('<II', b, base + offset + 16 + i * 8)
                for i in range(ids))


def resource(kind, ident):
    type_directory = entries(0)[kind]
    assert type_directory & 0x80000000
    language_directory = entries(type_directory & 0x7fffffff)[ident]
    assert language_directory & 0x80000000
    leaf = entries(language_directory & 0x7fffffff)[1033]
    assert leaf < 0x80000000
    payload_rva, size, _, _ = struct.unpack_from('<IIII', b, base + leaf)
    start = locate(payload_rva, size)
    return b[start:start + size]


assert sorted(entries(0)) == [3, 14, 24]
assert resource(24, 1) == expected
reserved, kind, count = struct.unpack_from('<HHH', icon)
assert (reserved, kind, count) == (0, 1, 7)
group = bytearray(struct.pack('<HHH', 0, 1, count))
for i in range(count):
    width, height, colors, zero, planes, depth, size, offset = struct.unpack_from(
        '<BBBBHHII', icon, 6 + i * 16)
    assert resource(3, i + 1) == icon[offset:offset + size]
    group.extend(struct.pack('<BBBBHHIH', width, height, colors, zero,
                             planes, depth, size, i + 1))
assert resource(14, 1) == group
print('PASS: exact manifest and 7 application icon images in PE resources')
