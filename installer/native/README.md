# RunnerForge native offline installer (0.2.51)

This alternative is used when the Inno Setup compiler is unavailable. It
builds a separate Windows x64 GUI setup executable around the existing
0.2.51 standalone release. It does not modify the application executable or
game/rules data. No admin privileges or network connection are required.

1. Extract the exact 0.2.51 standalone ZIP.
2. With Go 1.23+ and Python 3, run:
   `python build.py --payload-dir /path/to/RunnerForge-0.2.51 --output /path/to/RunnerForge-Setup-0.2.51.exe`
3. The build compiles the native uninstaller, verifies every embedded file by
   SHA-256, tests payload decoding and file installation/rollback, compiles
   setup, and vets both Windows binaries. The app/installer icon resources
   come from the RunnerForge project. You can pass
   `--expected-app-sha256` to require the exact standalone executable.
4. Run the produced setup executable on Windows 10/11 x64. Select Yes to
   install into the current user's Local AppData Programs folder.
5. Verify both Start-menu and desktop shortcuts, the Installed apps
   registration, correct version and launch; verify uninstall preserves a
   saved character and custom race pack. Run these tests in a disposable
   Windows account or VM.

Setup only reads/writes its fixed installed files, shortcuts and per-user
uninstall key. It rolls back replaced files if an install operation fails.
The uninstaller deletes only known packaged files (and preserves changed
non-executable files), removes both shortcuts and unregisters the program.
Uninstall intentionally does not recursively delete the installation folder.
Its temporary worker copy is left in the user's temp directory for Windows
temporary-file cleanup. If a previous installation is registered in another
directory, uninstall it before running setup. A same-folder upgrade from
Inno Setup can leave the old Inno uninstaller files behind; do not use those
files to uninstall the new version.

Native Windows runtime acceptance has not been performed in the Linux
build environment. This is an unsigned test installer, not a published release.
