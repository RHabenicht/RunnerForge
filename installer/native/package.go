package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const version = "0.2.51"
const setupTitle = "RunnerForge " + version + " Setup"
const uninstallName = "RunnerForge-Uninstall.exe"

// Exact payload paths. Never extract arbitrary archive paths or remove an
// entire installation tree: a player may have saved characters there.
var programFiles = []string{
	"RunnerForge.exe", "LICENSE", "README.md", "DEVELOPMENT_STATUS.txt",
	"RULES_AUDIT_0.2.51.md", "race-packs/NightLife-Rebuilt-Races.dat",
	"race-packs/README.md",
}

func installedFiles() []string {
	return append(append([]string{}, programFiles...), uninstallName)
}

func digest(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Verify the complete fixed payload before making any system changes.
func decodePayload(data []byte, expected map[string]string) (map[string][]byte, error) {
	rd, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	result := map[string][]byte{}
	for _, f := range rd.File {
		want, ok := expected[f.Name]
		if !ok || result[f.Name] != nil || !f.Mode().IsRegular() {
			return nil, fmt.Errorf("unexpected or duplicate setup file %q", f.Name)
		}
		if f.UncompressedSize64 > 48*1024*1024 {
			return nil, fmt.Errorf("unexpected size: %s", f.Name)
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(r, 48*1024*1024+1))
		r.Close()
		if err != nil {
			return nil, err
		}
		if len(b) > 48*1024*1024 || digest(b) != want {
			return nil, fmt.Errorf("setup file checksum does not match: %s", f.Name)
		}
		result[f.Name] = b
	}
	if len(result) != len(expected) {
		return nil, fmt.Errorf("incomplete setup payload")
	}
	return result, nil
}

// Do not traverse symbolic links, junctions or other non-directory paths.
func plainDir(path string) error {
	fi, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return os.MkdirAll(path, 0755)
	}
	if e != nil {
		return e
	}
	if !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("not a plain directory: %s", path)
	}
	return nil
}
func requireRegularOrAbsent(path string) (bool, error) {
	fi, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if !fi.Mode().IsRegular() {
		return false, fmt.Errorf("not a regular file: %s", path)
	}
	return true, nil
}

type fileChange struct {
	destination, backup string
	installed           bool
}
type transaction struct {
	stage string
	files []fileChange
	done  bool
}

func (t *transaction) put(path string, data []byte) error {
	existing, e := requireRegularOrAbsent(path)
	if e != nil {
		return e
	}
	item := fileChange{destination: path}
	next := filepath.Join(t.stage, fmt.Sprintf("new-%d", len(t.files)))
	if e = os.WriteFile(next, data, 0644); e != nil {
		return e
	}
	if existing {
		item.backup = filepath.Join(t.stage, fmt.Sprintf("old-%d", len(t.files)))
		if e = os.Rename(path, item.backup); e != nil {
			return fmt.Errorf("cannot replace %s (close RunnerForge first): %w", path, e)
		}
	}
	t.files = append(t.files, item)
	if e = os.Rename(next, path); e != nil {
		return e
	}
	t.files[len(t.files)-1].installed = true
	return nil
}
func (t *transaction) finish() error {
	t.done = true
	return os.RemoveAll(t.stage)
}
func (t *transaction) rollback() error {
	if t.done {
		return nil
	}
	var first error
	for i := len(t.files) - 1; i >= 0; i-- {
		a := t.files[i]
		if a.installed {
			if e := os.Remove(a.destination); e != nil && !os.IsNotExist(e) && first == nil {
				first = e
			}
		}
		if a.backup != "" {
			if e := os.Rename(a.backup, a.destination); e != nil && first == nil {
				first = e
			}
		}
	}
	// Keep the backup directory if restoring a pre-existing file failed.
	if first == nil {
		first = os.RemoveAll(t.stage)
	}
	return first
}

func startTransaction(target string) (*transaction, error) {
	if err := plainDir(filepath.Dir(target)); err != nil {
		return nil, err
	}
	if err := plainDir(target); err != nil {
		return nil, err
	}
	if err := plainDir(filepath.Join(target, "race-packs")); err != nil {
		return nil, err
	}
	stage, err := os.MkdirTemp(target, ".runnerforge-setup-")
	if err != nil {
		return nil, err
	}
	return &transaction{stage: stage}, nil
}
func stagePayload(t *transaction, target string, payload map[string][]byte) error {
	for _, name := range installedFiles() {
		b, ok := payload[name]
		if !ok {
			return fmt.Errorf("missing %s", name)
		}
		if err := t.put(filepath.Join(target, filepath.FromSlash(name)), b); err != nil {
			return err
		}
	}
	return nil
}
