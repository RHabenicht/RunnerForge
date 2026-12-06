package srcapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPDFExportIncludesCharacterWithoutBrowser(t *testing.T) {
	ch := NewCharacter()
	ch.Name = "José — RunnerForge"
	ch.Notes = "Notes from the player: ¥500"
	ch.Skills = append(ch.Skills, Rated{Name: "Pistols", Rating: 4})
	ch.Gear = append(ch.Gear, Possession{Name: "Ares Predator", Quantity: 1, Notes: "Test item"})
	path := filepath.Join(t.TempDir(), "space # é", "character.pdf")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("stale"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ch.SavePDF(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 5000 || !strings.HasPrefix(string(data), "%PDF-") || !strings.Contains(string(data[len(data)-50:]), "%%EOF") {
		t.Fatalf("invalid or incomplete PDF (%d bytes): %v", len(data), err)
	}
}
