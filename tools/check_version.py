"""Check that the application, installer, and published downloads use VERSION."""

from pathlib import Path
import re

root = Path(__file__).resolve().parents[1]
version = (root / "VERSION").read_text(encoding="ascii").strip()
assert re.fullmatch(r"0\.2\.[0-9]+", version), version

checks = {
    "installer/RunnerForge.iss": [
        f"AppVersion={version}",
        f"AppVerName=RunnerForge {version} development",
        f"OutputBaseFilename=RunnerForge-Setup-{version}",
    ],
    "installer/test-install.ps1": ["RunnerForge-Setup-$version.exe"],
    "tools/RunnerForge.manifest": [f'version="{version}.0"'],
    "go/cmd/nsrcgii/main_windows.go": [
        f'RunnerForge {version} — Shadowrun Third Edition'
    ],
    "README.md": [
        f"Version {version} is a development build",
        f"releases/download/runnerforge-{version}/RunnerForge-{version}-installer.zip",
        f"releases/download/runnerforge-{version}/RunnerForge-{version}-standalone.zip",
        f"releases/download/runnerforge-{version}/RunnerForge-{version}-source.zip",
        f"RunnerForge-Setup-{version}.exe",
    ],
}
for filename, fragments in checks.items():
    content = (root / filename).read_text(encoding="utf-8")
    for fragment in fragments:
        assert fragment in content, f"{filename} does not match VERSION: {fragment}"
print(f"PASS: RunnerForge {version} versioned application and downloads")
