"""Verify embedded RT_MANIFEST/1/1033 payload and resource RVA in a PE image."""
import struct
import sys
from pathlib import Path

b = Path(sys.argv[1]).read_bytes()
expected = Path(__file__).with_name('RunnerForge.manifest').read_bytes()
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
offset = 0
for ident, directory in [(24,True),(1,True),(1033,False)]:
    named, ids = struct.unpack_from('<HH',b,base+offset+12)
    assert named == 0 and ids == 1
    actual, target = struct.unpack_from('<II',b,base+offset+16)
    assert actual==ident and bool(target&0x80000000)==directory
    offset=target&0x7fffffff
payload_rva, size, _, _ = struct.unpack_from('<IIII',b,base+offset)
start=locate(payload_rva,size)
assert b[start:start+size]==expected
print('PASS: exact manifest payload and PE resource tree')
