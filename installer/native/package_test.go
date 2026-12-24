package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func testPayload(t *testing.T, files map[string][]byte) ([]byte, map[string]string) {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	h := map[string]string{}
	for n, v := range files {
		w, e := z.Create(n)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(v); e != nil {
			t.Fatal(e)
		}
		h[n] = digest(v)
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes(), h
}
func TestPayloadChecksums(t *testing.T) {
	b, h := testPayload(t, map[string][]byte{"RunnerForge.exe": []byte("expected program")})
	if _, e := decodePayload(b, h); e != nil {
		t.Fatal(e)
	}
	h["RunnerForge.exe"] = digest([]byte("wrong program"))
	if _, e := decodePayload(b, h); e == nil {
		t.Fatal("invalid checksum accepted")
	}
}
func TestRejectUnexpectedPath(t *testing.T) {
	b, h := testPayload(t, map[string][]byte{"../outside.exe": []byte("bad")})
	delete(h, "../outside.exe")
	h["RunnerForge.exe"] = digest([]byte("bad"))
	if _, e := decodePayload(b, h); e == nil {
		t.Fatal("unsafe path accepted")
	}
}
func TestInstallReplaceRollbackPreservesSaves(t *testing.T) {
	root := filepath.Join(t.TempDir(), "RunnerForge")
	if e := os.MkdirAll(root, 0755); e != nil {
		t.Fatal(e)
	}
	exe := filepath.Join(root, "RunnerForge.exe")
	save := filepath.Join(root, "My Character.sr3")
	os.WriteFile(exe, []byte("old"), 0644)
	os.WriteFile(save, []byte("saved"), 0644)
	p := map[string][]byte{}
	for _, n := range installedFiles() {
		p[n] = []byte("new " + n)
	}
	tx, e := startTransaction(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = stagePayload(tx, root, p); e != nil {
		t.Fatal(e)
	}
	if e = tx.rollback(); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(exe)
	if e != nil || string(b) != "old" {
		t.Fatalf("old program not restored: %q %v", b, e)
	}
	b, e = os.ReadFile(save)
	if e != nil || string(b) != "saved" {
		t.Fatalf("save altered: %q %v", b, e)
	}
	if _, e = os.Stat(filepath.Join(root, uninstallName)); !os.IsNotExist(e) {
		t.Fatal("uninstaller left behind")
	}
	tx, e = startTransaction(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = stagePayload(tx, root, p); e != nil {
		t.Fatal(e)
	}
	if e = tx.finish(); e != nil {
		t.Fatal(e)
	}
	b, e = os.ReadFile(exe)
	if e != nil || string(b) != "new RunnerForge.exe" {
		t.Fatal("new program not installed")
	}
	b, e = os.ReadFile(save)
	if e != nil || string(b) != "saved" {
		t.Fatal("save altered")
	}
}
