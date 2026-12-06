"""Rebuild the checked-in x64 COFF manifest resource with clang, no Windows SDK needed."""
from pathlib import Path
import subprocess
import tempfile

root = Path(__file__).resolve().parents[1]
manifest = root / 'tools' / 'RunnerForge.manifest'
output = root / 'go' / 'cmd' / 'nsrcgii' / 'manifest_windows_amd64.syso'
# PE resource tree: RT_MANIFEST (24) / resource ID 1 / language 1033.
# IMAGE_REL_AMD64_ADDR32NB relocation gives the payload's RVA at link time.
with tempfile.TemporaryDirectory() as td:
    asm = Path(td) / 'manifest.s'
    asm.write_text('''
.section .rsrc,"dr"
root:
.long 0,0
.short 0,0,0,1
.long 24,0x80000000+(type_dir-root)
type_dir:
.long 0,0
.short 0,0,0,1
.long 1,0x80000000+(lang_dir-root)
lang_dir:
.long 0,0
.short 0,0,0,1
.long 1033,data_entry-root
data_entry:
.rva root+88
.long manifest_end-manifest_data,65001,0
manifest_data:
.incbin "''' + manifest.as_posix() + '''"
manifest_end:
.p2align 2
''')
    subprocess.run(['clang','-target','x86_64-pc-windows-msvc','-c',str(asm),'-o',str(output)],check=True)
