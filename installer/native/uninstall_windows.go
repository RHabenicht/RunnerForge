//go:build windows && uninstaller

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

const uninstallTitle = "Uninstall RunnerForge " + version

func removeFile(path string) error {
	exists, e := requireRegularOrAbsent(path)
	if e != nil {
		return e
	}
	if !exists {
		return nil
	}
	return os.Remove(path)
}
func removeInstalled(p paths) error {
	if e := ownsRegistration(p); e != nil {
		return e
	}
	// Do not follow reparse points or remove any directory recursively.
	for _, dir := range []string{p.root, filepath.Join(p.root, "race-packs")} {
		f, e := os.Lstat(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if !f.IsDir() || f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("not a plain installation directory: %s", dir)
		}
	}
	// Remove the executable first; an in-use application must be closed.
	if e := removeFile(filepath.Join(p.root, "RunnerForge.exe")); e != nil {
		return fmt.Errorf("close RunnerForge before uninstalling: %w", e)
	}
	for _, name := range programFiles[1:] {
		path := filepath.Join(p.root, filepath.FromSlash(name))
		exists, e := requireRegularOrAbsent(path)
		if e != nil {
			return e
		}
		if !exists {
			continue
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		// Leave modified files and any user-created character/race data.
		if digest(data) == programHashes[name] {
			if e = removeFile(path); e != nil {
				return e
			}
		}
	}
	for _, link := range []string{p.start, p.desk} {
		if e := removeFile(link); e != nil {
			return e
		}
	}
	if e := deleteReg(); e != nil {
		return e
	}
	if e := removeFile(filepath.Join(p.root, uninstallName)); e != nil {
		return e
	}
	// os.Remove on a nonempty directory fails; user data is never removed.
	_ = os.Remove(filepath.Dir(p.start))
	_ = os.Remove(filepath.Join(p.root, "race-packs"))
	_ = os.Remove(p.root)
	return nil
}
func main() {
	p, e := installationPaths()
	if e != nil {
		notify(uninstallTitle, e.Error(), mbIconError)
		os.Exit(1)
	}
	exe, e := os.Executable()
	if e != nil {
		fail(e)
	}
	silent := false
	for _, a := range os.Args[1:] {
		if a == "--silent" {
			silent = true
		}
	}
	if len(os.Args) >= 3 && os.Args[1] == "--worker" {
		pid, e := strconv.ParseUint(os.Args[2], 10, 32)
		if e != nil {
			fail(e)
		}
		// Wait until the original installed uninstaller has exited before
		// deleting it. The worker runs from a temporary copy.
		if h, e := syscall.OpenProcess(0x00100000, false, uint32(pid)); e == nil {
			result, e := syscall.WaitForSingleObject(h, 15000)
			syscall.CloseHandle(h)
			if e != nil || result != 0 {
				fail(fmt.Errorf("uninstall launcher still running"))
			}
		}
		if !samePath(filepath.Join(p.root, uninstallName), exe) {
			if e = removeInstalled(p); e != nil {
				fail(e)
			}
			if !silent {
				notify(uninstallTitle, "RunnerForge was uninstalled. Existing character saves and modified files were preserved.", mbOK|mbIconInfo)
			}
			return
		}
		fail(fmt.Errorf("invalid uninstall worker location"))
	}
	if !samePath(exe, filepath.Join(p.root, uninstallName)) {
		fail(fmt.Errorf("start the installed uninstaller from Windows Installed apps"))
	}
	if e = ownsRegistration(p); e != nil {
		fail(e)
	}
	if !silent && notify(uninstallTitle, "Remove RunnerForge "+version+"?\n\nSaved characters and user-created files will be kept. Close RunnerForge before continuing.", mbYesNo|mbIconQuestion|mbDefaultNo) != idYes {
		return
	}
	dir, e := os.MkdirTemp("", "RunnerForge-Uninstall-")
	if e != nil {
		fail(e)
	}
	b, e := os.ReadFile(exe)
	if e != nil {
		fail(e)
	}
	worker := filepath.Join(dir, uninstallName)
	if e = os.WriteFile(worker, b, 0700); e != nil {
		fail(e)
	}
	args := []string{"--worker", strconv.Itoa(os.Getpid())}
	if silent {
		args = append(args, "--silent")
	}
	cmd := exec.Command(worker, args...)
	if e = cmd.Start(); e != nil {
		fail(e)
	}
	// Do not wait here: the worker needs the installed executable to exit.
	_ = cmd.Process.Release()
}
